//go:build linux

package agent

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/tomitobio/huawei-cloud-backup/internal/api"
	"github.com/tomitobio/huawei-cloud-backup/internal/backend"
	"github.com/tomitobio/huawei-cloud-backup/internal/sysbackup"
)

// imageExport rebuilds a Linux system backup as a qcow2 image and uploads it
// to object storage (Huawei Cloud OBS), ready to be imported by IMS.
func (a *Agent) imageExport(ctx context.Context, run api.Run) api.RunResult {
	o := run.Export
	if o == nil {
		return failed(fmt.Errorf("export options missing"))
	}
	if runtime.GOOS != "linux" {
		return failed(fmt.Errorf("image export runs on a Linux agent"))
	}
	r, closeRepo, err := a.openRepo(ctx, run.Repository, false)
	if err != nil {
		return failed(fmt.Errorf("open repository: %w", err))
	}
	defer closeRepo()
	lock, err := r.Lock(ctx, false, lockWait)
	if err != nil {
		return failed(err)
	}
	defer lock.Unlock()
	sn, err := r.LoadSnapshot(ctx, run.SnapshotID)
	if err != nil {
		return failed(err)
	}
	if sn.System == nil {
		return failed(fmt.Errorf("this backup is not a Linux system backup; export is supported for system backups only"))
	}

	// The destination uses the same OBS credentials as the repository, so
	// nothing new has to be configured on the agent.
	rs := run.Repository
	uploader := strings.ToLower(strings.TrimSpace(o.Uploader))
	obsPath, hasObs := "", false
	switch uploader {
	case "", "auto":
		obsPath, hasObs = findObsutil()
	case "obsutil":
		obsPath, hasObs = findObsutil()
		if !hasObs {
			return failed(fmt.Errorf("obsutil was selected but is not installed on this agent"))
		}
	case "native":
	default:
		return failed(fmt.Errorf("unknown uploader %q (use auto, obsutil or native)", o.Uploader))
	}

	work, err := os.MkdirTemp("", "hcb-export-")
	if err != nil {
		return failed(err)
	}
	defer os.RemoveAll(work)

	res, err := sysbackup.ExportImage(ctx, r, sn, sysbackup.ExportOptions{
		Format: o.Format, WorkDir: work, SizeBytes: o.SizeBytes, KeepTemp: o.KeepTemp,
		Log: func(s string) { a.log.Info("image export", "run", run.ID, "msg", s) },
		Progress: func(stage string, done, total uint64) {
			a.progressStage(ctx, stage, done, total)
		},
	})
	if err != nil {
		return failed(err)
	}
	if hasObs {
		a.log.Info("image export: uploading with obsutil", "run", run.ID, "program", obsPath)
		if err := (obsutilUploader{Path: obsPath, AK: rs.S3AccessKey, SK: rs.S3SecretKey}).Upload(ctx, res.Path, o.URL, o.Name); err != nil {
			return failed(fmt.Errorf("upload %s with obsutil: %w", o.Name, err))
		}
	} else {
		be, err := backend.Open(ctx, o.URL, backend.Options{
			S3AccessKey: rs.S3AccessKey, S3SecretKey: rs.S3SecretKey, S3Region: rs.S3Region,
		})
		if err != nil {
			return failed(fmt.Errorf("open export destination: %w", err))
		}
		defer be.Close()
		saver, ok := be.(backend.FileSaver)
		if !ok {
			return failed(fmt.Errorf("the export destination does not support large file uploads"))
		}
		if err := saver.SaveFile(ctx, o.Name, res.Path); err != nil {
			return failed(fmt.Errorf("upload %s: %w", o.Name, err))
		}
	}
	_ = lock.Unlock()
	return api.RunResult{
		Status: api.StatusSuccess,
		Message: fmt.Sprintf("%s image (%s) exported to %s/%s",
			strings.ToUpper(res.Format), humanSize(res.Bytes), strings.TrimRight(o.URL, "/"), o.Name),
	}
}
