package agent

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

// obsutilUploader uploads a local file to OBS with Huawei's obsutil CLI.
//
// obsutil keeps its AK/SK in $HOME/.obsutilconfig. A temporary HOME is used
// for the upload, so the agent never touches a user's configuration and the
// credentials are removed afterwards.
type obsutilUploader struct {
	Path string
	AK   string
	SK   string
}

// findObsutil returns the obsutil program when it is installed.
func findObsutil() (string, bool) {
	if p, err := exec.LookPath("obsutil"); err == nil {
		return p, true
	}
	for _, p := range []string{"/usr/local/bin/obsutil", "/usr/bin/obsutil", "/opt/obsutil/obsutil"} {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, true
		}
	}
	return "", false
}

// Upload copies localPath to destURL/name (destURL is s3://endpoint/bucket/prefix).
func (o obsutilUploader) Upload(ctx context.Context, localPath, destURL, name string) error {
	if o.AK == "" || o.SK == "" {
		return errors.New("obsutil upload needs OBS access and secret keys")
	}
	u, err := url.Parse(destURL)
	if err != nil {
		return fmt.Errorf("parse export destination: %w", err)
	}
	if u.Scheme != "s3" {
		return fmt.Errorf("obsutil upload needs an s3:// destination, got %q", u.Scheme)
	}
	parts := strings.SplitN(strings.Trim(u.Path, "/"), "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return errors.New("export destination has no bucket")
	}
	bucket, prefix := parts[0], ""
	if len(parts) == 2 {
		prefix = strings.Trim(parts[1], "/")
	}
	key := name
	if prefix != "" {
		key = prefix + "/" + name
	}

	home, err := os.MkdirTemp("", "hcb-obsutil-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	env := append(os.Environ(), "HOME="+home)

	// Configure the temporary HOME with the target account.
	cfg := exec.CommandContext(ctx, o.Path, "config",
		"-i="+o.AK, "-k="+o.SK, "-e="+u.Host) // #nosec G204 -- fixed program, credentials from the console
	cfg.Env = env
	if out, err := cfg.CombinedOutput(); err != nil {
		return fmt.Errorf("obsutil config: %w: %s", err, strings.TrimSpace(string(out)))
	}
	dst := "obs://" + bucket + "/" + key
	cp := exec.CommandContext(ctx, o.Path, "cp", localPath, dst, "-f") // #nosec G204 -- fixed program, paths from the export
	cp.Env = env
	out, err := cp.CombinedOutput()
	if err != nil {
		return fmt.Errorf("obsutil cp %s: %w: %s", dst, err, strings.TrimSpace(string(out)))
	}
	return nil
}
