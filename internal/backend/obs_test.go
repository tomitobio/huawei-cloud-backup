package backend

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tomitobio/huawei-cloud-backup/internal/testutil"
)

func openOBS(t *testing.T, srv *testutil.OBSServer, secure bool) Backend {
	t.Helper()
	loc := "obs://" + srv.Endpoint() + "/demos-tobio/obs_bckp"
	if !secure {
		loc += "?tls=false"
	}
	be, err := Open(context.Background(), loc, Options{S3AccessKey: "AK", S3SecretKey: "SK", S3Transport: srv.Transport()})
	if err != nil {
		t.Fatalf("Open(%s): %v", loc, err)
	}
	t.Cleanup(func() { _ = be.Close() })
	return be
}

func TestOBSVirtualHostedRequests(t *testing.T) {
	ctx := context.Background()
	srv := testutil.StartOBSServer()
	defer srv.Close()
	be := openOBS(t, srv, false)

	if got := be.Location(); !strings.HasPrefix(got, "obs://") {
		t.Errorf("Location() = %q, want obs:// prefix", got)
	}

	payload := []byte("hello-obs")
	if err := be.Save(ctx, "config", payload); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := be.Load(ctx, "config")
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("Load = %q, %v; want %q", got, err, payload)
	}
	if sz, err := be.Size(ctx, "config"); err != nil || sz != int64(len(payload)) {
		t.Errorf("Size = %d, %v; want %d", sz, err, len(payload))
	}
	list, err := be.List(ctx, "")
	if err != nil || len(list) != 1 || list[0] != "config" {
		t.Errorf("List = %v, %v; want [config]", list, err)
	}
	if err := be.Remove(ctx, "config"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	// Core assertion: virtual-hosted addressing, never path-style.
	reqs := srv.Requests()
	if len(reqs) == 0 {
		t.Fatal("no requests reached the fake OBS server")
	}
	wantHost := "demos-tobio." + srv.Endpoint()
	for _, r := range reqs {
		if r.URLHost != wantHost {
			t.Errorf("%s %s: Host = %q, want %q", r.Method, r.Path, r.URLHost, wantHost)
		}
		if strings.HasPrefix(r.Path, "/demos-tobio") {
			t.Errorf("%s %s: bucket in path (path-style addressing is forbidden by OBS)", r.Method, r.Path)
		}
	}
	var sawPut bool
	for _, r := range reqs {
		if r.Method == http.MethodPut && r.Path == "/obs_bckp/config" {
			sawPut = true
		}
	}
	if !sawPut {
		t.Errorf("no PUT to /obs_bckp/config")
	}
}

func TestOBSHTTPSPreserved(t *testing.T) {
	srv := testutil.StartOBSServerTLS()
	defer srv.Close()
	be := openOBS(t, srv, true)
	if err := be.Save(context.Background(), "config", []byte("x")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, r := range srv.Requests() {
		if r.Scheme != "https" {
			t.Errorf("%s %s: scheme = %q, want https", r.Method, r.Path, r.Scheme)
		}
	}
}

func TestOBSKeyPrefixAndList(t *testing.T) {
	srv := testutil.StartOBSServer()
	defer srv.Close()
	be := openOBS(t, srv, false)
	for _, n := range []string{"data/aa/1", "data/bb/2", "index/i1"} {
		if err := be.Save(context.Background(), n, []byte(n)); err != nil {
			t.Fatalf("Save %s: %v", n, err)
		}
	}
	list, err := be.List(context.Background(), "data")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	sort.Strings(list)
	if strings.Join(list, ",") != "data/aa/1,data/bb/2" {
		t.Errorf("List(data) = %v", list)
	}
}

func TestOBSRangeRead(t *testing.T) {
	srv := testutil.StartOBSServer()
	defer srv.Close()
	be := openOBS(t, srv, false)
	data := []byte("0123456789abcdef")
	if err := be.Save(context.Background(), "pack", data); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := be.LoadRange(context.Background(), "pack", 4, 6)
	if err != nil {
		t.Fatalf("LoadRange: %v", err)
	}
	if string(got) != "456789" {
		t.Errorf("LoadRange = %q, want %q", got, "456789")
	}
}

func TestProfileForHostAndRegion(t *testing.T) {
	cases := []struct {
		host       string
		wantName   string
		wantScheme string
	}{
		{"obs.la-south-2.myhuaweicloud.com", "huawei-obs", "obs"},
		{"obs.cn-north-4.myhuaweicloud.com:443", "huawei-obs", "obs"},
		{"OBS.LA-SOUTH-2.MYHUAWEICLOUD.COM", "huawei-obs", "obs"},
		{"obs.cn-north-4.myhuaweicloud.com.cn", "huawei-obs", "obs"},
		{"s3.amazonaws.com", "generic-s3", "s3"},
		{"minio.local:9000", "generic-s3", "s3"},
		{"10.0.0.5:9000", "generic-s3", "s3"},
	}
	for _, c := range cases {
		p := profileForHost(c.host)
		if p.Name != c.wantName || p.Scheme != c.wantScheme {
			t.Errorf("profileForHost(%q) = {%s,%s}, want {%s,%s}", c.host, p.Name, p.Scheme, c.wantName, c.wantScheme)
		}
	}
	if profileForHost("obs.la-south-2.myhuaweicloud.com").Lookup == profileGeneric.Lookup {
		t.Error("OBS profile must not use the generic bucket lookup")
	}
	regions := map[string]string{
		"obs.la-south-2.myhuaweicloud.com":     "la-south-2",
		"obs.cn-north-4.myhuaweicloud.com":     "cn-north-4",
		"obs.la-south-2.myhuaweicloud.com:443": "la-south-2",
		"minio.local:9000":                     "",
		"obs.myhuaweicloud.com":                "",
	}
	for host, want := range regions {
		if got := regionFromOBSHost(host); got != want {
			t.Errorf("regionFromOBSHost(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestOBSSaveFile(t *testing.T) {
	srv := testutil.StartOBSServer()
	defer srv.Close()
	be := openOBS(t, srv, false)
	saver, ok := be.(FileSaver)
	if !ok {
		t.Fatal("the OBS backend must implement FileSaver")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "image.qcow2")
	want := []byte("qcow2-image-bytes")
	if err := os.WriteFile(p, want, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saver.SaveFile(context.Background(), "images/restored.qcow2", p); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	got, err := be.Load(context.Background(), "images/restored.qcow2")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("stored %q, want %q", got, want)
	}
	// Still virtual-hosted, with the configured repository prefix.
	found := false
	for _, r := range srv.Requests() {
		if r.Method == http.MethodPut && r.Path == "/obs_bckp/images/restored.qcow2" {
			found = true
		}
		if strings.HasPrefix(r.Path, "/demos-tobio") {
			t.Errorf("path-style addressing: %s", r.Path)
		}
	}
	if !found {
		t.Error("no PUT to /obs_bckp/images/restored.qcow2")
	}
}

func TestOBSRequiresCredentials(t *testing.T) {
	if _, err := Open(context.Background(), "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp", Options{}); err == nil {
		t.Fatal("Open without credentials must fail")
	}
}
