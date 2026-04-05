//go:build !windows

package doctor

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func checkDiskSpace() CheckResult {
	home, err := os.UserHomeDir()
	if err != nil {
		return CheckResult{
			Name:    "disk_space",
			Status:  StatusWarn,
			Message: "Cannot determine home directory",
		}
	}

	configDir := filepath.Join(home, ".config", "gowa")
	var stat unix.Statfs_t
	if err := unix.Statfs(configDir, &stat); err != nil {
		// Dir may not exist yet
		if err := unix.Statfs(home, &stat); err != nil {
			return CheckResult{
				Name:    "disk_space",
				Status:  StatusWarn,
				Message: fmt.Sprintf("Cannot check disk space: %s", err),
			}
		}
	}

	availMB := (stat.Bavail * uint64(stat.Bsize)) / (1024 * 1024)
	if availMB < 50 {
		return CheckResult{
			Name:    "disk_space",
			Status:  StatusWarn,
			Message: fmt.Sprintf("Low disk space: %d MB available", availMB),
		}
	}
	return CheckResult{
		Name:    "disk_space",
		Status:  StatusPass,
		Message: fmt.Sprintf("%d MB available", availMB),
	}
}
