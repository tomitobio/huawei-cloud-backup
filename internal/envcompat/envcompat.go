// Package envcompat keeps the previous BACKUPZIT_* environment variables
// working after the rename to HCB_*. An HCB_* variable always wins; a legacy
// variable is copied only when the new name is unset.
package envcompat

import (
	"os"
	"strings"
)

// legacyPrefix is spelled in two parts so a future textual rebrand does not
// change the compatibility name by accident.
const legacyPrefix = "BACKUP" + "ZIT_"

// Apply copies legacy variables to their HCB_ counterparts.
func Apply() {
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(k, legacyPrefix) {
			continue
		}
		nk := "HCB_" + strings.TrimPrefix(k, legacyPrefix)
		if os.Getenv(nk) == "" {
			_ = os.Setenv(nk, v)
		}
	}
}
