package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/tomitobio/huawei-cloud-backup/internal/api"
	"github.com/tomitobio/huawei-cloud-backup/internal/hwcloud"
)

// CloudImage is an IMS system image created from an exported backup, and the
// ECS created from it.
type CloudImage struct {
	ID          int64
	ExportRunID int64
	TargetID    int64
	Region      string
	Bucket      string
	Object      string
	Name        string
	ImageID     string
	JobID       string
	Status      string // creating | active | failed
	Error       string
	Percent     float64
	ECSID       string
	ECSName     string
	CreatedAt   time.Time
}

// regionFromTarget derives the region from a storage target.
func regionFromTarget(t Target) string {
	if t.S3Region != "" {
		return t.S3Region
	}
	u, err := url.Parse(t.URL)
	if err != nil {
		return ""
	}
	h := strings.ToLower(u.Host)
	if i := strings.IndexByte(h, ':'); i >= 0 {
		h = h[:i]
	}
	if rest, ok := strings.CutPrefix(h, "obs."); ok {
		if i := strings.IndexByte(rest, '.'); i > 0 {
			return rest[:i]
		}
	}
	return ""
}

// exportBucketObject splits the export destination and the file name into the
// OBS bucket and object key used by IMS (bucket:object).
func exportBucketObject(baseURL, name string) (bucket, object string, err error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", "", err
	}
	parts := strings.SplitN(strings.Trim(u.Path, "/"), "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return "", "", errors.New("the export destination has no bucket")
	}
	bucket = parts[0]
	object = name
	if len(parts) == 2 && strings.Trim(parts[1], "/") != "" {
		object = strings.Trim(parts[1], "/") + "/" + name
	}
	return bucket, object, nil
}

func (s *Store) CreateCloudImage(ctx context.Context, exportRunID, targetID int64, region, bucket, object, name, jobID string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `INSERT INTO cloud_images(export_run_id, target_id, region, bucket, object, name, job_id)
		VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		exportRunID, targetID, region, bucket, object, name, jobID).Scan(&id)
	return id, err
}

// CloudImageForRun returns the newest cloud image of an export run, or nil.
func (s *Store) CloudImageForRun(ctx context.Context, exportRunID int64) (*CloudImage, error) {
	row := s.db.QueryRow(ctx, `SELECT id, export_run_id, target_id, region, bucket, object, name, image_id, job_id, status, error, percent, ecs_id, ecs_name, created_at
		FROM cloud_images WHERE export_run_id=$1 ORDER BY id DESC LIMIT 1`, exportRunID)
	var c CloudImage
	err := row.Scan(&c.ID, &c.ExportRunID, &c.TargetID, &c.Region, &c.Bucket, &c.Object, &c.Name, &c.ImageID, &c.JobID,
		&c.Status, &c.Error, &c.Percent, &c.ECSID, &c.ECSName, &c.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) PendingCloudImages(ctx context.Context) ([]CloudImage, error) {
	rows, err := s.db.Query(ctx, `SELECT id, export_run_id, target_id, region, bucket, object, name, image_id, job_id, status, error, percent, ecs_id, ecs_name, created_at
		FROM cloud_images WHERE status='creating' AND job_id<>'' ORDER BY id LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CloudImage
	for rows.Next() {
		var c CloudImage
		if err := rows.Scan(&c.ID, &c.ExportRunID, &c.TargetID, &c.Region, &c.Bucket, &c.Object, &c.Name, &c.ImageID, &c.JobID,
			&c.Status, &c.Error, &c.Percent, &c.ECSID, &c.ECSName, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) UpdateCloudImage(ctx context.Context, id int64, status, imageID, errMsg string, percent float64) error {
	_, err := s.db.Exec(ctx, `UPDATE cloud_images SET status=$2,
		image_id=CASE WHEN $3<>'' THEN $3 ELSE image_id END,
		error=$4, percent=$5, updated_at=now() WHERE id=$1`, id, status, imageID, errMsg, percent)
	return err
}

func (s *Store) SetCloudImageECS(ctx context.Context, id int64, ecsID, ecsName string) error {
	_, err := s.db.Exec(ctx, `UPDATE cloud_images SET ecs_id=$2, ecs_name=$3, updated_at=now() WHERE id=$1`, id, ecsID, ecsName)
	return err
}

// CloudImageLoop polls running IMS jobs until the server stops.
func (s *Server) CloudImageLoop(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	s.pollCloudImages(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.pollCloudImages(ctx)
		}
	}
}

func (s *Server) pollCloudImages(ctx context.Context) {
	pending, err := s.store.PendingCloudImages(ctx)
	if err != nil {
		s.log.Warn("cloud images: list pending", "err", err)
		return
	}
	for _, c := range pending {
		t, err := s.store.GetTarget(ctx, c.TargetID)
		if err != nil {
			continue
		}
		client, err := hwcloud.NewIMSClient(c.Region, t.S3AccessKey, t.S3SecretKey)
		if err != nil {
			continue
		}
		job, err := client.GetJob(c.JobID)
		if err != nil {
			s.log.Warn("cloud images: job", "image", c.ID, "err", err)
			continue
		}
		switch job.Status {
		case "SUCCESS":
			_ = s.store.UpdateCloudImage(ctx, c.ID, "active", job.ImageID, "", 100)
			s.log.Info("cloud image active", "image", job.ImageID, "name", c.Name)
		case "FAIL":
			_ = s.store.UpdateCloudImage(ctx, c.ID, "failed", "", job.Error, job.Percent)
		default:
			_ = s.store.UpdateCloudImage(ctx, c.ID, "creating", "", "", job.Percent)
		}
	}
}

// handleCreateIMSImage creates an IMS system disk image from an exported
// qcow2 object in OBS.
func (s *Server) handleCreateIMSImage(w http.ResponseWriter, r *http.Request, _ string) {
	id, err := pathID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	back := fmt.Sprintf("/runs/%d", id)
	run, err := s.store.GetRun(r.Context(), id)
	if err != nil || run.Kind != api.KindImageExport || run.Status != api.StatusSuccess {
		redirectErr(w, r, back, errors.New("create the OBS image export first"))
		return
	}
	o := exportOptions(run)
	if o == nil || run.TargetID == nil {
		redirectErr(w, r, back, errors.New("the export has no destination"))
		return
	}
	if old, _ := s.store.CloudImageForRun(r.Context(), id); old != nil && old.Status != "failed" {
		redirectErr(w, r, back, errors.New("an IMS image already exists for this export"))
		return
	}
	t, err := s.store.GetTarget(r.Context(), *run.TargetID)
	if err != nil {
		redirectErr(w, r, back, errors.New("storage target not found"))
		return
	}
	region := regionFromTarget(t)
	if region == "" {
		redirectErr(w, r, back, errors.New("cannot determine the Huawei Cloud region of the storage target"))
		return
	}
	bucket, object, err := exportBucketObject(o.URL, o.Name)
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	name := strings.TrimSpace(r.FormValue("image_name"))
	if name == "" {
		name = strings.TrimSuffix(o.Name, ".qcow2")
	}
	osVersion := strings.TrimSpace(r.FormValue("os_version"))
	if osVersion == "" {
		osVersion = "Ubuntu 24.04 server 64bit"
	}
	minDisk := atoiDefault(r.FormValue("min_disk"))
	if minDisk <= 0 {
		minDisk = 40
	}
	firmware := r.FormValue("firmware")
	client, err := hwcloud.NewIMSClient(region, t.S3AccessKey, t.S3SecretKey)
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	jobID, err := client.CreateImageFromOBS(hwcloud.IMSCreateOptions{
		Region: region, Name: name, Description: "Restored from Huawei Cloud Backup",
		Bucket: bucket, Object: object, OSVersion: osVersion, MinDiskGB: minDisk, Firmware: firmware,
	})
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	if _, err := s.store.CreateCloudImage(r.Context(), id, t.ID, region, bucket, object, name, jobID); err != nil {
		redirectErr(w, r, back, err)
		return
	}
	s.audit(r, "cloud.image.create", "IMS image %q from run #%d (job %s)", name, id, jobID)
	redirectMsg(w, r, back, "IMS image creation started.")
}

// ecsUserData builds the cloud-init configuration applied on the first boot
// of a restored ECS: keep the restored system's hostname and remove the
// previous machine's backup-agent identity.
func ecsUserData(keepHostname, disableAgent bool) string {
	if !keepHostname && !disableAgent {
		return ""
	}
	var b strings.Builder
	b.WriteString("#cloud-config\n")
	if keepHostname {
		b.WriteString("preserve_hostname: true\n")
	}
	if disableAgent {
		b.WriteString("runcmd:\n")
		b.WriteString("  - sh -c 'systemctl disable --now backupzit-agent 2>/dev/null || true'\n")
		b.WriteString("  - sh -c 'rm -f /etc/backupzit/agent.json'\n")
	}
	return b.String()
}

// handleCreateECS creates an ECS from an active cloud image.
func (s *Server) handleCreateECS(w http.ResponseWriter, r *http.Request, _ string) {
	id, err := pathID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	back := fmt.Sprintf("/runs/%d", id)
	ci, err := s.store.CloudImageForRun(r.Context(), id)
	if err != nil || ci == nil || ci.Status != "active" || ci.ImageID == "" {
		redirectErr(w, r, back, errors.New("the IMS image is not active yet"))
		return
	}
	t, err := s.store.GetTarget(r.Context(), ci.TargetID)
	if err != nil {
		redirectErr(w, r, back, errors.New("storage target not found"))
		return
	}
	name := strings.TrimSpace(r.FormValue("ecs_name"))
	flavor := strings.TrimSpace(r.FormValue("flavor"))
	vpc := strings.TrimSpace(r.FormValue("vpc_id"))
	subnet := strings.TrimSpace(r.FormValue("subnet_id"))
	sg := strings.TrimSpace(r.FormValue("security_group_id"))
	az := strings.TrimSpace(r.FormValue("az"))
	adminPass := r.FormValue("admin_pass")
	keyName := strings.TrimSpace(r.FormValue("key_name"))
	diskGB := atoiDefault(r.FormValue("root_disk_gb"))
	eip := atoiDefault(r.FormValue("eip_mbps"))
	if name == "" || flavor == "" || vpc == "" || subnet == "" {
		redirectErr(w, r, back, errors.New("name, flavor, VPC and subnet are required"))
		return
	}
	client, err := hwcloud.NewECSClient(ci.Region, t.S3AccessKey, t.S3SecretKey)
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	// Cloud-init on first boot: keep the restored system's hostname and remove
	// the previous machine's agent identity so the copy does not poll as the
	// original agent.
	userData := ecsUserData(r.FormValue("keep_hostname") == "on", r.FormValue("disable_agent") == "on")
	inst, err := client.CreateInstance(r.Context(), hwcloud.CreateInstanceOptions{
		Name: name, FlavorID: flavor, ImageID: ci.ImageID, Region: hwcloud.Region(ci.Region), AZ: az,
		VPCID: vpc, SubnetID: subnet, SecurityGroupID: sg, AdminPass: adminPass, KeyName: keyName,
		RootDiskGB: diskGB, SystemDiskType: r.FormValue("system_disk_type"), EIPBandwidthMbps: eip,
		UserData: userData,
	})
	if err != nil {
		redirectErr(w, r, back, err)
		return
	}
	if err := s.store.SetCloudImageECS(r.Context(), ci.ID, inst.ID, name); err != nil {
		redirectErr(w, r, back, err)
		return
	}
	s.audit(r, "cloud.ecs.create", "ECS %q from image %s", name, ci.ImageID)
	redirectMsg(w, r, back, "ECS creation started.")
}
