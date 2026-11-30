//go:build !linux

package agent

import (
	"context"
	"fmt"

	"github.com/tomitobio/huawei-cloud-backup/internal/api"
)

// imageExport is available on Linux agents only.
func (a *Agent) imageExport(ctx context.Context, run api.Run) api.RunResult {
	return failed(fmt.Errorf("image export runs on a Linux agent"))
}
