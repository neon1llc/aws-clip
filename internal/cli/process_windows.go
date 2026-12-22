//go:build windows

// internal/cli/process_windows.go - Preserve Windows interrupts and child exit statuses.

package cli

import (
	"os"
	"os/exec"
)

// Only interrupts reach the child on Windows
func forwardedSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}

// Child's exit code, or the cannot-run status when Windows reports none
func processExitCode(exitError *exec.ExitError) int {
	code := exitError.ExitCode()
	// Negative codes indicate that no native child status is available
	if code < 0 {
		return exitCannotRun
	}
	return code
}
