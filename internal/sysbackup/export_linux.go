//go:build linux

package sysbackup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tomitobio/huawei-cloud-backup/internal/repo"
	"github.com/tomitobio/huawei-cloud-backup/internal/restorer"
)

// ExportOptions configure ExportImage.
type ExportOptions struct {
	// Format is "qcow2" (default) or "raw".
	Format string
	// WorkDir holds the temporary raw image (default: os.TempDir()).
	WorkDir string
	// SizeBytes overrides the image size; 0 picks the backup's disk size
	// (capped at a sensible default so a huge mostly-empty disk does not
	// produce a huge image).
	SizeBytes uint64
	// KeepTemp keeps the intermediate raw image.
	KeepTemp bool
	// QemuImg is the qemu-img program (default "qemu-img").
	QemuImg string
	Log     func(string)
	// Progress reports the export stage ("restore", "convert") and bytes.
	Progress func(stage string, done, total uint64)
}

// ExportResult describes the produced image file.
type ExportResult struct {
	Path   string
	Bytes  uint64
	Format string
}

// defaultExportSize is the disk size used when the backup's disk is bigger:
// 40 GiB fits backups of typical cloud system disks without producing an
// 80 GiB image for 8 GiB of data.
const defaultExportSize = 40 << 30

// ExportImage rebuilds a Linux system backup into a disk image file. It
// restores the snapshot into a sparse file (the same code path as a bare-metal
// restore) and converts the result with qemu-img. The caller uploads the file.
func ExportImage(ctx context.Context, r *repo.Repository, sn *repo.Snapshot, opts ExportOptions) (*ExportResult, error) {
	if sn.System == nil {
		return nil, errors.New("not a Linux system backup")
	}
	if opts.Format == "" {
		opts.Format = "qcow2"
	}
	if opts.Format != "qcow2" && opts.Format != "raw" {
		return nil, fmt.Errorf("unsupported image format %q (use qcow2 or raw)", opts.Format)
	}
	if opts.WorkDir == "" {
		opts.WorkDir = os.TempDir()
	}
	if err := os.MkdirAll(opts.WorkDir, 0o700); err != nil {
		return nil, err
	}
	plan, err := PlanRestore(sn.System, "", 0)
	if err != nil {
		return nil, err
	}
	size := opts.SizeBytes
	if size == 0 {
		size = sn.System.Disks[0].Size
		if size > defaultExportSize {
			size = defaultExportSize
		}
		if size < plan.RequiredBytes {
			size = roundUpGiB(plan.RequiredBytes)
		}
	}
	if size < plan.RequiredBytes {
		return nil, fmt.Errorf("the image size (%s) is smaller than the backup needs (%s)", human(size), human(plan.RequiredBytes))
	}
	id := sn.ID.Short()
	rawPath := filepath.Join(opts.WorkDir, "export-"+id+".img")
	outPath := filepath.Join(opts.WorkDir, "export-"+id+"."+opts.Format)

	// A sparse file of the target size; the restore writes the real data.
	f, err := os.OpenFile(rawPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) // #nosec G304 -- temp file in the agent's work dir
	if err != nil {
		return nil, err
	}
	if err := f.Truncate(int64(size)); err != nil { // #nosec G115 -- image sizes are below 2^63
		_ = f.Close()
		_ = os.Remove(rawPath)
		return nil, err
	}
	_ = f.Close()

	if opts.Log != nil {
		opts.Log(fmt.Sprintf("rebuilding %s (%s) into %s", sn.System.OS, human(size), rawPath))
	}
	if _, err := Restore(ctx, r, sn, RestoreOptions{
		Target:      rawPath,
		NewHardware: true,
		Log:         opts.Log,
		Progress: func(_ string, s *restorer.Stats) {
			if opts.Progress != nil {
				opts.Progress("restore", s.Bytes, size)
			}
		},
	}); err != nil {
		_ = os.Remove(rawPath)
		return nil, fmt.Errorf("rebuild the image: %w", err)
	}

	if opts.Format == "raw" {
		return &ExportResult{Path: rawPath, Bytes: size, Format: "raw"}, nil
	}

	qemu := opts.QemuImg
	if qemu == "" {
		qemu = "qemu-img"
	}
	if _, err := exec.LookPath(qemu); err != nil {
		return nil, errors.New("qemu-img is required to export qcow2 images; install the qemu-utils package")
	}
	if opts.Progress != nil {
		opts.Progress("convert", 0, size)
	}
	if opts.Log != nil {
		opts.Log("converting to qcow2 with " + qemu)
	}
	cmd := exec.CommandContext(ctx, qemu, "convert", "-p", "-f", "raw", "-O", "qcow2", rawPath, outPath) // #nosec G204 -- fixed program and operator-controlled paths
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.Remove(outPath)
		return nil, fmt.Errorf("qemu-img convert: %w: %s", err, strings.TrimSpace(string(out)))
	}
	fi, err := os.Stat(outPath)
	if err != nil {
		return nil, err
	}
	if !opts.KeepTemp {
		_ = os.Remove(rawPath)
	}
	return &ExportResult{Path: outPath, Bytes: uint64(fi.Size()), Format: "qcow2"}, nil
}

func roundUpGiB(n uint64) uint64 {
	const gib = uint64(1) << 30
	return (n + gib - 1) &^ (gib - 1)
}
