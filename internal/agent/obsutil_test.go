package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestObsutilUpload(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "obsutil")
	log := filepath.Join(dir, "calls")
	// A fake obsutil that records its arguments.
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$@\" >> "+log+"\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := obsutilUploader{Path: script, AK: "AK", SK: "SK"}
	err := u.Upload(context.Background(), "/tmp/image.qcow2",
		"s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/images", "restored.qcow2")
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, "config -i=AK -k=SK -e=obs.la-south-2.myhuaweicloud.com") {
		t.Errorf("config call missing: %s", got)
	}
	if !strings.Contains(got, "cp /tmp/image.qcow2 obs://demos-tobio/images/restored.qcow2 -f") {
		t.Errorf("cp call missing: %s", got)
	}
}

func TestObsutilUploadRejectsNonS3(t *testing.T) {
	u := obsutilUploader{Path: "/bin/true", AK: "AK", SK: "SK"}
	if err := u.Upload(context.Background(), "/tmp/x", "sftp://host/repo", "x.qcow2"); err == nil {
		t.Fatal("expected an error for a non-S3 destination")
	}
}
