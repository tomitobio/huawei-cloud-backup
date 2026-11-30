//go:build !windows && !darwin

// Command hcb-tray is the Windows notification area and macOS menu
// bar app of the agent. On other systems use "hcb-agent status".
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "hcb-tray is only available on Windows and macOS; use \"hcb-agent status\"")
	os.Exit(1)
}
