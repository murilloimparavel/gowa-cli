package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/gofrs/flock"
)

// Paths returns the standard daemon file paths under the config directory.
type Paths struct {
	ConfigDir string
	Socket    string
	PID       string
	Lock      string
	Log       string
	Token     string
	SessionDB string
	MsgDB     string
}

// NewPaths returns standard daemon paths under ~/.config/gowa/.
// Uses the "default" account if no account is specified.
func NewPaths() (*Paths, error) {
	return NewPathsForAccount("")
}

// NewPathsForAccount returns daemon paths for a specific account.
// Each account has isolated data under ~/.config/gowa/accounts/<name>/.
// Empty name uses the default account.
func NewPathsForAccount(account string) (*Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	baseDir := filepath.Join(home, ".config", "gowa")

	if account == "" {
		account = "default"
	}

	dir := filepath.Join(baseDir, "accounts", account)
	return &Paths{
		ConfigDir: dir,
		Socket:    filepath.Join(dir, "gowa.sock"),
		PID:       filepath.Join(dir, "daemon.pid"),
		Lock:      filepath.Join(dir, "daemon.lock"),
		Log:       filepath.Join(dir, "daemon.log"),
		Token:     filepath.Join(dir, "daemon.token"),
		SessionDB: filepath.Join(dir, "session.db"),
		MsgDB:     filepath.Join(dir, "messages.db"),
	}, nil
}

// MigrateToAccountStructure migrates legacy files from ~/.config/gowa/
// to ~/.config/gowa/accounts/default/ on first run.
// Only migrates if legacy files exist and account dir doesn't.
func MigrateToAccountStructure() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	baseDir := filepath.Join(home, ".config", "gowa")
	defaultDir := filepath.Join(baseDir, "accounts", "default")

	// Skip if account dir already exists
	if _, err := os.Stat(defaultDir); err == nil {
		return nil
	}

	// Check if legacy files exist
	legacySession := filepath.Join(baseDir, "session.db")
	if _, err := os.Stat(legacySession); os.IsNotExist(err) {
		return nil // No legacy data to migrate
	}

	// Create account directory
	if err := os.MkdirAll(defaultDir, 0700); err != nil {
		return fmt.Errorf("creating default account dir: %w", err)
	}

	// Files to migrate
	filesToMigrate := []string{
		"session.db", "session.db-wal", "session.db-shm",
		"messages.db", "messages.db-wal", "messages.db-shm",
		"state.json", "audit.log",
		"gowa.sock", "daemon.pid", "daemon.lock", "daemon.log", "daemon.token",
	}

	for _, name := range filesToMigrate {
		src := filepath.Join(baseDir, name)
		dst := filepath.Join(defaultDir, name)
		if _, err := os.Stat(src); err == nil {
			if err := os.Rename(src, dst); err != nil {
				// Copy on cross-device
				data, readErr := os.ReadFile(src)
				if readErr == nil {
					_ = os.WriteFile(dst, data, 0600)
					_ = os.Remove(src)
				}
			}
		}
	}

	return nil
}

// ListAccounts returns all account names found under ~/.config/gowa/accounts/.
func ListAccounts() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	accountsDir := filepath.Join(home, ".config", "gowa", "accounts")
	entries, err := os.ReadDir(accountsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var accounts []string
	for _, e := range entries {
		if e.IsDir() {
			accounts = append(accounts, e.Name())
		}
	}
	return accounts, nil
}

// AcquireLock attempts to acquire the daemon file lock.
// Returns the flock instance (caller must hold it) or error if already locked.
func AcquireLock(lockPath string) (*flock.Flock, error) {
	fl := flock.New(lockPath)
	locked, err := fl.TryLock()
	if err != nil {
		return nil, fmt.Errorf("acquiring lock: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("daemon is already running (lock held)")
	}
	return fl, nil
}

// WritePID writes the current process PID to the PID file.
func WritePID(pidPath string) error {
	return os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0600)
}

// ReadPID reads the PID from the PID file.
func ReadPID(pidPath string) (int, error) {
	data, err := os.ReadFile(pidPath)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("invalid PID file: %w", err)
	}
	return pid, nil
}

// IsProcessRunning checks if a process with the given PID exists.
func IsProcessRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, FindProcess always succeeds. Send signal 0 to check existence.
	return process.Signal(syscall.Signal(0)) == nil
}

// IsRunning checks if the daemon is running by checking PID file and process.
func IsRunning(pidPath string) (bool, int) {
	pid, err := ReadPID(pidPath)
	if err != nil {
		return false, 0
	}
	return IsProcessRunning(pid), pid
}

// CleanStale removes stale PID and socket files if the daemon is not running.
func CleanStale(paths *Paths) {
	running, _ := IsRunning(paths.PID)
	if running {
		return
	}
	os.Remove(paths.PID)
	os.Remove(paths.Socket)
	os.Remove(paths.Token)
	// Do NOT remove paths.Lock. flock uses the file existence to manage exclusivity.
	// Removing it while another process is starting could cause race conditions.
}
