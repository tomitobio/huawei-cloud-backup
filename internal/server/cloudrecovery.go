package server

import (
	"context"
	"net/http"
)

// CloudRecoveryBackup is a Linux system backup shown on the Recover to ECS
// page, with its export and cloud-image state when it has one.
type CloudRecoveryBackup struct {
	Run    Run
	Export *Run
	Cloud  *CloudImage
}

// CloudRecoveryBuild is an IMS image created from an export, with the ECS
// created from it (when any).
type CloudRecoveryBuild struct {
	Cloud CloudImage
}

// handleCloudRecovery renders the machine-provisioning workflow page:
// system backup -> export to OBS -> IMS image -> ECS.
func (s *Server) handleCloudRecovery(w http.ResponseWriter, r *http.Request, user string) {
	ctx := r.Context()
	backups, err := s.cloudRecoveryBackups(ctx)
	if err != nil {
		s.serverError(w, err)
		return
	}
	builds, err := s.cloudRecoveryBuilds(ctx)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, r, "cloudrecovery", pageData{
		Title: requestLanguage(r).T("Recover to ECS"),
		Nav:   "cloud-recovery",
		User:  user,
		Data: map[string]any{
			"Backups": backups,
			"Builds":  builds,
		},
	})
}

func (s *Server) cloudRecoveryBackups(ctx context.Context) ([]CloudRecoveryBackup, error) {
	rows, err := s.store.db.Query(ctx, `SELECT id FROM runs
		WHERE kind='system-backup' AND status IN ('success','warning') AND expired=false AND snapshot_id<>''
		ORDER BY COALESCE(finished_at, queued_at) DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]CloudRecoveryBackup, 0, len(ids))
	for _, id := range ids {
		run, err := s.store.GetRun(ctx, id)
		if err != nil {
			continue
		}
		b := CloudRecoveryBackup{Run: run}
		var exportID int64
		if err := s.store.db.QueryRow(ctx, `SELECT id FROM runs
			WHERE kind='image-export' AND snapshot_id=$1 ORDER BY id DESC LIMIT 1`, run.SnapshotID).Scan(&exportID); err == nil {
			if er, err := s.store.GetRun(ctx, exportID); err == nil {
				b.Export = &er
				if ci, _ := s.store.CloudImageForRun(ctx, exportID); ci != nil {
					b.Cloud = ci
				}
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *Server) cloudRecoveryBuilds(ctx context.Context) ([]CloudRecoveryBuild, error) {
	rows, err := s.store.db.Query(ctx, `SELECT id, export_run_id, target_id, region, bucket, object, name, image_id, job_id, status, error, percent, ecs_id, ecs_name, created_at
		FROM cloud_images ORDER BY id DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CloudRecoveryBuild
	for rows.Next() {
		var c CloudImage
		if err := rows.Scan(&c.ID, &c.ExportRunID, &c.TargetID, &c.Region, &c.Bucket, &c.Object, &c.Name, &c.ImageID, &c.JobID,
			&c.Status, &c.Error, &c.Percent, &c.ECSID, &c.ECSName, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, CloudRecoveryBuild{Cloud: c})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
