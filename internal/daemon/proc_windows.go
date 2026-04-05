//go:build windows

package daemon

import "os/exec"

// setSysProcAttr is a no-op on Windows.
// Windows daemon detachment is handled differently (e.g., services).
func setSysProcAttr(cmd *exec.Cmd) {
	// No-op: Windows does not support Setsid.
}
