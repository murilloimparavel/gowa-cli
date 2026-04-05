//go:build windows

package doctor

func checkDiskSpace() CheckResult {
	return CheckResult{
		Name:    "disk_space",
		Status:  StatusWarn,
		Message: "Disk space check not implemented on Windows",
	}
}
