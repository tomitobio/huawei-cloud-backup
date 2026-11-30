package server_test

import (
	"time"

	"github.com/tomitobio/huawei-cloud-backup/internal/checker"
	"github.com/tomitobio/huawei-cloud-backup/internal/repo"
)

// Data checks read a failing pack three times; tests need no pauses.
func init() {
	checker.DefaultRetryPause = time.Millisecond
	repo.DefaultRetryPause = time.Millisecond
}
