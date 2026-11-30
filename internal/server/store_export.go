package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/tomitobio/huawei-cloud-backup/internal/api"
)

// exportImagesFolder is where exported images are stored below the target
// bucket, next to the repository prefix (e.g. obs_bckp).
const exportImagesFolder = "images"

func exportOptions(run Run) *api.ExportOptions {
	if len(run.Export) == 0 {
		return nil
	}
	var o api.ExportOptions
	if json.Unmarshal(run.Export, &o) != nil {
		return nil
	}
	return &o
}

// exportBaseURL derives the OBS folder for exported images from a storage
// target: s3://host/bucket[/prefix] -> s3://host/bucket/images.
func exportBaseURL(targetURL string) (string, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "s3" {
		return "", errors.New("image export needs an S3-compatible target such as Huawei OBS")
	}
	parts := strings.SplitN(strings.Trim(u.Path, "/"), "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return "", errors.New("the storage target has no bucket")
	}
	return fmt.Sprintf("%s://%s/%s/%s", u.Scheme, u.Host, parts[0], exportImagesFolder), nil
}

// exportTargetFor returns the image folder shown on the run page ("" when the
// run cannot be exported).
func (s *Store) exportTargetFor(ctx context.Context, run Run) string {
	if run.Kind != api.KindSystemBackup || run.SnapshotID == "" || run.Expired || run.TargetID == nil {
		return ""
	}
	t, err := s.GetTarget(ctx, *run.TargetID)
	if err != nil {
		return ""
	}
	base, err := exportBaseURL(t.URL)
	if err != nil {
		return ""
	}
	return base
}

func defaultExportName(host, snapshot string) string {
	host = strings.ToLower(host)
	var b strings.Builder
	for _, r := range host {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	name := strings.Trim(b.String(), "-_")
	if name == "" {
		name = "system"
	}
	short := snapshot
	if len(short) > 12 {
		short = short[:12]
	}
	return fmt.Sprintf("%s-%s.qcow2", name, short)
}

// QueueImageExport creates an image-export run from a Linux system backup.
// The rebuild runs on agentID (a Linux agent with enough free space for the
// image) and uploads to <target bucket>/images.
func (s *Store) QueueImageExport(ctx context.Context, backupRunID, agentID int64, o api.ExportOptions) (int64, error) {
	b, err := s.GetRun(ctx, backupRunID)
	if err != nil {
		return 0, err
	}
	if b.Kind != api.KindSystemBackup || b.SnapshotID == "" {
		return 0, errors.New("image export is supported for Linux system backups")
	}
	if b.Expired {
		return 0, errors.New("this backup was removed by the retention policy")
	}
	if b.TargetID == nil {
		return 0, errors.New("the backup has no storage target")
	}
	t, err := s.GetTarget(ctx, *b.TargetID)
	if err != nil {
		return 0, errors.New("storage target not found")
	}
	base, err := exportBaseURL(t.URL)
	if err != nil {
		return 0, err
	}
	a, err := s.GetAgent(ctx, agentID)
	if err != nil {
		return 0, errors.New("unknown agent")
	}
	if !isLinuxAgent(a) {
		return 0, fmt.Errorf("%s is not a Linux machine; image export needs a Linux agent", a.Hostname)
	}
	o.URL = base
	if o.Format == "" {
		o.Format = "qcow2"
	}
	if o.Format != "qcow2" {
		return 0, errors.New("only qcow2 images are supported")
	}
	switch strings.ToLower(strings.TrimSpace(o.Uploader)) {
	case "", "auto", "obsutil", "native":
	default:
		return 0, errors.New("choose auto, obsutil or native as uploader")
	}
	name := strings.TrimSpace(o.Name)
	if name == "" {
		name = defaultExportName(a.Hostname, b.SnapshotID)
	}
	if strings.ContainsAny(name, "/\\") || !strings.HasSuffix(strings.ToLower(name), ".qcow2") {
		return 0, errors.New("the image name must be a file name ending in .qcow2 (it cannot contain folders)")
	}
	o.Name = name
	if o.SizeBytes != 0 && o.SizeBytes < 1<<30 {
		return 0, errors.New("the image size must be at least 1 GiB")
	}
	opts, _ := json.Marshal(o)
	var id int64
	err = s.db.QueryRow(ctx, `INSERT INTO runs(agent_id, job_id, kind, trigger, repo_url, target_id, snapshot_id, export)
		VALUES($1,$2,'image-export','manual',$3,$4,$5,$6) RETURNING id`,
		agentID, b.JobID, b.RepoURL, b.TargetID, b.SnapshotID, opts).Scan(&id)
	return id, err
}
