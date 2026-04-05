package doctor

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/privacy"
	"github.com/murilloimparavel/gowa-cli/internal/safety"

	"golang.org/x/sys/unix"
)

// Status represents the result of a health check.
type Status string

const (
	StatusPass Status = "PASS"
	StatusWarn Status = "WARN"
	StatusFail Status = "FAIL"
)

// CheckResult holds the outcome of a single health check.
type CheckResult struct {
	Name    string `json:"name"`
	Status  Status `json:"status"`
	Message string `json:"message"`
	Fix     string `json:"fix,omitempty"`
}

// whatsmeowVersion is set at build time via ldflags.
var WhatsmeowVersion = "unknown"

// RunAll executes all health checks and returns the results.
func RunAll(fix bool) []CheckResult {
	var results []CheckResult

	results = append(results, checkConfigReadable())
	results = append(results, checkDaemonRunning())
	results = append(results, checkSessionValid())
	results = append(results, checkStateIntact(fix))
	results = append(results, checkAuditWritable())
	results = append(results, checkRateLimitHeadroom())
	results = append(results, checkPrivacyConstraintsValid())
	results = append(results, checkDiskSpace())
	results = append(results, checkSocketAccessible())
	results = append(results, checkWhatsmeowVersion())

	return results
}

// HasFailures returns true if any check resulted in FAIL.
func HasFailures(results []CheckResult) bool {
	for _, r := range results {
		if r.Status == StatusFail {
			return true
		}
	}
	return false
}

func checkConfigReadable() CheckResult {
	cfg, err := config.New()
	if err != nil {
		return CheckResult{
			Name:    "config_readable",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot read config: %s", err),
			Fix:     "Check permissions on ~/.config/gowa/config.yaml",
		}
	}
	path, _ := cfg.ConfigPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return CheckResult{
			Name:    "config_readable",
			Status:  StatusWarn,
			Message: "Config file does not exist (using defaults)",
		}
	}
	return CheckResult{
		Name:    "config_readable",
		Status:  StatusPass,
		Message: fmt.Sprintf("Config loaded from %s", path),
	}
}

func checkDaemonRunning() CheckResult {
	paths, err := daemon.NewPaths()
	if err != nil {
		return CheckResult{
			Name:    "daemon_running",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot determine paths: %s", err),
		}
	}

	running, _ := daemon.IsRunning(paths.PID)
	if !running {
		return CheckResult{
			Name:    "daemon_running",
			Status:  StatusWarn,
			Message: "Daemon is not running",
			Fix:     "Start with 'gowa daemon start'",
		}
	}
	return CheckResult{
		Name:    "daemon_running",
		Status:  StatusPass,
		Message: "Daemon is running",
	}
}

func checkSessionValid() CheckResult {
	paths, err := daemon.NewPaths()
	if err != nil {
		return CheckResult{
			Name:    "session_valid",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot determine paths: %s", err),
		}
	}

	info, err := os.Stat(paths.SessionDB)
	if os.IsNotExist(err) {
		return CheckResult{
			Name:    "session_valid",
			Status:  StatusFail,
			Message: "Session database not found",
			Fix:     "Run 'gowa pair' to link your WhatsApp account",
		}
	}
	if err != nil {
		return CheckResult{
			Name:    "session_valid",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot stat session.db: %s", err),
		}
	}
	if info.Size() == 0 {
		return CheckResult{
			Name:    "session_valid",
			Status:  StatusFail,
			Message: "Session database is empty (0 bytes)",
			Fix:     "Run 'gowa pair' to create a new session",
		}
	}
	return CheckResult{
		Name:    "session_valid",
		Status:  StatusPass,
		Message: fmt.Sprintf("Session database exists (%d bytes)", info.Size()),
	}
}

func checkStateIntact(fix bool) CheckResult {
	statePath := safety.DefaultStatePath()
	_, err := safety.LoadState(statePath)
	if err != nil {
		if fix {
			if saveErr := safety.SaveState(statePath, &safety.State{MessagesSent: []string{}}); saveErr == nil {
				return CheckResult{
					Name:    "state_intact",
					Status:  StatusWarn,
					Message: "State was corrupted — auto-repaired with empty state",
				}
			}
		}
		return CheckResult{
			Name:    "state_intact",
			Status:  StatusFail,
			Message: fmt.Sprintf("State file error: %s", err),
			Fix:     "Run with --fix to regenerate, or delete ~/.config/gowa/state.json",
		}
	}
	return CheckResult{
		Name:    "state_intact",
		Status:  StatusPass,
		Message: "State file is valid",
	}
}

func checkAuditWritable() CheckResult {
	auditPath := safety.DefaultAuditPath()
	dir := filepath.Dir(auditPath)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return CheckResult{
			Name:    "audit_writable",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot create audit directory: %s", err),
		}
	}

	// Test write access by opening in append mode
	f, err := os.OpenFile(auditPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return CheckResult{
			Name:    "audit_writable",
			Status:  StatusFail,
			Message: fmt.Sprintf("Audit log not writable: %s", err),
			Fix:     "Check permissions on ~/.config/gowa/audit.log",
		}
	}
	f.Close()

	return CheckResult{
		Name:    "audit_writable",
		Status:  StatusPass,
		Message: "Audit log is writable",
	}
}

func checkRateLimitHeadroom() CheckResult {
	status, err := safety.GetRateStatus(safety.DefaultStatePath())
	if err != nil {
		return CheckResult{
			Name:    "rate_limit_headroom",
			Status:  StatusWarn,
			Message: fmt.Sprintf("Cannot read rate status: %s", err),
		}
	}

	if status.DayRemaining == 0 {
		return CheckResult{
			Name:    "rate_limit_headroom",
			Status:  StatusFail,
			Message: "Daily send limit reached (0 remaining)",
			Fix:     "Wait for rate limit window to expire",
		}
	}
	if status.HourRemaining == 0 {
		return CheckResult{
			Name:    "rate_limit_headroom",
			Status:  StatusWarn,
			Message: "Hourly send limit reached (0 remaining)",
		}
	}
	return CheckResult{
		Name:    "rate_limit_headroom",
		Status:  StatusPass,
		Message: fmt.Sprintf("Remaining: %d/min, %d/hr, %d/day", status.MinuteRemaining, status.HourRemaining, status.DayRemaining),
	}
}

func checkPrivacyConstraintsValid() CheckResult {
	cfg, err := config.New()
	if err != nil {
		return CheckResult{
			Name:    "privacy_constraints_valid",
			Status:  StatusWarn,
			Message: "Cannot load config to check privacy constraints",
		}
	}

	constraints := cfg.PrivacyConstraints()
	for _, c := range constraints {
		if _, ok := privacy.ParseLevel(c.Level); !ok {
			return CheckResult{
				Name:    "privacy_constraints_valid",
				Status:  StatusFail,
				Message: fmt.Sprintf("Invalid privacy level '%s' for pattern '%s'", c.Level, c.Pattern),
				Fix:     "Valid levels: full, read, none",
			}
		}
	}

	return CheckResult{
		Name:    "privacy_constraints_valid",
		Status:  StatusPass,
		Message: fmt.Sprintf("%d constraints configured, all valid", len(constraints)),
	}
}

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

func checkSocketAccessible() CheckResult {
	paths, err := daemon.NewPaths()
	if err != nil {
		return CheckResult{
			Name:    "socket_accessible",
			Status:  StatusFail,
			Message: fmt.Sprintf("Cannot determine paths: %s", err),
		}
	}

	if _, err := os.Stat(paths.Socket); os.IsNotExist(err) {
		return CheckResult{
			Name:    "socket_accessible",
			Status:  StatusWarn,
			Message: "Socket file does not exist (daemon not running?)",
		}
	}

	conn, err := net.Dial("unix", paths.Socket)
	if err != nil {
		return CheckResult{
			Name:    "socket_accessible",
			Status:  StatusWarn,
			Message: fmt.Sprintf("Cannot connect to socket: %s", err),
			Fix:     "Try 'gowa daemon stop && gowa daemon start'",
		}
	}
	conn.Close()

	return CheckResult{
		Name:    "socket_accessible",
		Status:  StatusPass,
		Message: "Socket is accessible",
	}
}

func checkWhatsmeowVersion() CheckResult {
	if WhatsmeowVersion == "unknown" {
		return CheckResult{
			Name:    "whatsmeow_version",
			Status:  StatusWarn,
			Message: "whatsmeow version not embedded (dev build)",
		}
	}
	return CheckResult{
		Name:    "whatsmeow_version",
		Status:  StatusPass,
		Message: fmt.Sprintf("whatsmeow %s", WhatsmeowVersion),
	}
}
