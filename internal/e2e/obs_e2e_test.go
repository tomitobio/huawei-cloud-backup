package e2e

import (
	"context"
	"strings"
	"testing"

	"github.com/tomitobio/huawei-cloud-backup/internal/backend"
	"github.com/tomitobio/huawei-cloud-backup/internal/testutil"
)

// TestBackupRestoreOBS runs the full backup / restore / incremental cycle
// against a Huawei-Cloud-OBS-compatible endpoint, and verifies that every
// request used virtual-hosted-style addressing over the obs:// scheme.
func TestBackupRestoreOBS(t *testing.T) {
	srv := testutil.StartOBSServer()
	defer srv.Close()

	loc := "obs://" + srv.Endpoint() + "/demos-tobio/obs_bckp?tls=false"
	open := func() backend.Backend {
		be, err := backend.Open(context.Background(), loc, backend.Options{
			S3AccessKey: "AK", S3SecretKey: "SK", S3Transport: srv.Transport(),
		})
		if err != nil {
			t.Fatalf("open %s: %v", loc, err)
		}
		return be
	}

	// runCycle: init, full backup, restore+compare, modify, incremental
	// backup, restore both snapshots, partial restore, integrity check.
	runCycle(t, open, false)

	// Every request must have addressed the bucket through the Host header.
	wantHost := "demos-tobio." + srv.Endpoint()
	for _, r := range srv.Requests() {
		if r.URLHost != wantHost {
			t.Errorf("%s %s: Host = %q, want %q", r.Method, r.Path, r.URLHost, wantHost)
		}
		if strings.HasPrefix(r.Path, "/demos-tobio") {
			t.Errorf("%s %s: path-style addressing reached OBS: %s", r.Method, r.Path, r.Path)
		}
		if r.Scheme != "http" {
			t.Errorf("%s %s: scheme = %q, want http (tls=false)", r.Method, r.Path, r.Scheme)
		}
	}
}
