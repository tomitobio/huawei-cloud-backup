package server

import (
	"strings"
	"testing"
)

func TestExportBaseURL(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp", "s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/images", true},
		{"s3://obs.la-south-2.myhuaweicloud.com/demos-tobio", "s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/images", true},
		{"sftp://host/repo", "", false},
		{"s3://obs.la-south-2.myhuaweicloud.com", "", false},
	}
	for _, c := range cases {
		got, err := exportBaseURL(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("exportBaseURL(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
		if !c.ok && err == nil {
			t.Errorf("exportBaseURL(%q) should fail", c.in)
		}
	}
}

func TestDefaultExportName(t *testing.T) {
	got := defaultExportName("ECS-Prueba-01.example.com", "6b81f05698becf20b8ed18a238c9452b814a9ccf")
	want := "ecs-prueba-01-example-com-6b81f05698be.qcow2"
	if got != want {
		t.Errorf("defaultExportName = %q, want %q", got, want)
	}
	if got := defaultExportName("", "abc"); got != "system-abc.qcow2" {
		t.Errorf("empty host name: %q", got)
	}
}

func TestRegionFromTarget(t *testing.T) {
	if got := regionFromTarget(Target{URL: "s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp"}); got != "la-south-2" {
		t.Errorf("regionFromTarget = %q, want la-south-2", got)
	}
	if got := regionFromTarget(Target{URL: "s3://obs.cn-north-4.myhuaweicloud.com/b"}); got != "cn-north-4" {
		t.Errorf("regionFromTarget = %q, want cn-north-4", got)
	}
	if got := regionFromTarget(Target{URL: "s3://minio.local/b", S3Region: "eu-west-1"}); got != "eu-west-1" {
		t.Errorf("explicit region = %q", got)
	}
}

func TestExportBucketObject(t *testing.T) {
	b, o, err := exportBucketObject("s3://obs.la-south-2.myhuaweicloud.com/demos-tobio/images", "x.qcow2")
	if err != nil || b != "demos-tobio" || o != "images/x.qcow2" {
		t.Errorf("exportBucketObject = %q, %q, %v", b, o, err)
	}
	if _, _, err := exportBucketObject("s3://obs.la-south-2.myhuaweicloud.com", "x.qcow2"); err == nil {
		t.Error("expected an error without a bucket")
	}
}

func TestECSUserData(t *testing.T) {
	if got := ecsUserData(false, false); got != "" {
		t.Errorf("empty options must produce no user data, got %q", got)
	}
	got := ecsUserData(true, true)
	for _, want := range []string{"#cloud-config", "preserve_hostname: true", "systemctl disable --now backupzit-agent", "rm -f /etc/backupzit/agent.json"} {
		if !strings.Contains(got, want) {
			t.Errorf("user data missing %q:\n%s", want, got)
		}
	}
	onlyAgent := ecsUserData(false, true)
	if strings.Contains(onlyAgent, "preserve_hostname") {
		t.Error("disable-agent-only data must not preserve the hostname")
	}
}
