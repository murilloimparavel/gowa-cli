package safety

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

// maxAuditSize is the maximum audit log file size before rotation (1 MB).
const maxAuditSize = 1 * 1024 * 1024

// auditHashSalt holds the salt for JID hashing. Set via InitAuditHashing.
var auditHashSalt string
var auditHashEnabled bool

// InitAuditHashing enables JID hashing in audit entries with the given salt.
func InitAuditHashing(salt string) {
	auditHashSalt = salt
	auditHashEnabled = true
}

// DisableAuditHashing disables JID hashing in audit entries.
func DisableAuditHashing() {
	auditHashEnabled = false
	auditHashSalt = ""
}

// AuditEntry represents a single audit log record for a send operation.
type AuditEntry struct {
	Timestamp    string `json:"timestamp"`
	Operation    string `json:"operation"`
	Recipient    string `json:"recipient"`
	Result       string `json:"result"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// DefaultAuditPath returns the default path for the audit log:
// ~/.config/gowa/audit.log
func DefaultAuditPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "gowa", "audit.log")
}

// LogSendOperation appends an audit entry to the default audit log.
func LogSendOperation(entry AuditEntry) error {
	return LogSendOperationTo(DefaultAuditPath(), entry)
}

// HashJID hashes a JID with sha256(jid + salt) for GDPR/LGPD compliance.
func HashJID(jid, salt string) string {
	h := sha256.Sum256([]byte(jid + salt))
	return hex.EncodeToString(h[:])
}

// LoadOrCreateSalt reads the salt from the given path, or generates a new one.
func LoadOrCreateSalt(saltPath string) (string, error) {
	data, err := os.ReadFile(saltPath)
	if err == nil {
		return strings.TrimSpace(string(data)), nil
	}
	if !os.IsNotExist(err) {
		return "", fmt.Errorf("reading salt: %w", err)
	}

	// Generate 32 random bytes
	saltBytes := make([]byte, 32)
	if _, err := rand.Read(saltBytes); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}
	salt := hex.EncodeToString(saltBytes)

	dir := filepath.Dir(saltPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("creating salt directory: %w", err)
	}
	if err := os.WriteFile(saltPath, []byte(salt), 0600); err != nil {
		return "", fmt.Errorf("writing salt: %w", err)
	}

	return salt, nil
}

// DefaultSaltPath returns ~/.config/gowa/audit.salt.
func DefaultSaltPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "gowa", "audit.salt")
}

// ReadAuditEntries reads all entries from the audit log file.
func ReadAuditEntries(auditPath string) ([]AuditEntry, error) {
	f, err := os.Open(auditPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("opening audit log: %w", err)
	}
	defer f.Close()

	var entries []AuditEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var entry AuditEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue // skip malformed lines
		}
		entries = append(entries, entry)
	}
	return entries, scanner.Err()
}

// PurgeAuditBefore removes entries before the given date from the audit log.
// Returns the number of entries removed.
func PurgeAuditBefore(auditPath string, before time.Time) (int, error) {
	entries, err := ReadAuditEntries(auditPath)
	if err != nil {
		return 0, err
	}

	var kept []AuditEntry
	removed := 0
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.Timestamp)
		if err != nil || t.Before(before) {
			removed++
			continue
		}
		kept = append(kept, e)
	}

	// Rewrite file
	lock := flock.New(auditPath + ".lock")
	if err := lock.Lock(); err != nil {
		return 0, fmt.Errorf("acquiring audit lock: %w", err)
	}
	defer lock.Unlock()

	f, err := os.OpenFile(auditPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return 0, fmt.Errorf("opening audit log for rewrite: %w", err)
	}
	defer f.Close()

	for _, e := range kept {
		data, _ := json.Marshal(e)
		f.Write(append(data, '\n'))
	}

	return removed, nil
}

// EnforceRetention purges entries older than retentionDays from the audit log.
func EnforceRetention(auditPath string, retentionDays int) (int, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	return PurgeAuditBefore(auditPath, cutoff)
}

// AuditDayStat holds send counts for a single day.
type AuditDayStat struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// AuditHourStat holds send counts for a single hour.
type AuditHourStat struct {
	Hour  int `json:"hour"`
	Count int `json:"count"`
}

// AuditStats holds aggregate statistics from the audit log.
type AuditStats struct {
	TotalEntries    int              `json:"total_entries"`
	SendCount       int              `json:"send_count"`
	ErrorCount      int              `json:"error_count"`
	ByDay           []AuditDayStat   `json:"by_day"`
	ByHour          []AuditHourStat  `json:"by_hour"`
	TopRecipients   []RecipientStat  `json:"top_recipients,omitempty"`
}

// ComputeAuditStats computes aggregate statistics from audit entries.
func ComputeAuditStats(entries []AuditEntry) *AuditStats {
	stats := &AuditStats{}

	dayMap := make(map[string]int)
	hourMap := make(map[int]int)
	recipMap := make(map[string]int)

	for _, e := range entries {
		stats.TotalEntries++
		if e.Result == "success" {
			stats.SendCount++
		}
		if e.ErrorMessage != "" {
			stats.ErrorCount++
		}

		if t, err := time.Parse(time.RFC3339, e.Timestamp); err == nil {
			dayMap[t.Format("2006-01-02")]++
			hourMap[t.Hour()]++
		}

		if e.Recipient != "" {
			recipMap[e.Recipient]++
		}
	}

	// Convert day map to sorted slice
	for day, count := range dayMap {
		stats.ByDay = append(stats.ByDay, AuditDayStat{Date: day, Count: count})
	}
	sort.Slice(stats.ByDay, func(i, j int) bool {
		return stats.ByDay[i].Date < stats.ByDay[j].Date
	})

	// Convert hour map to sorted slice (0-23)
	for hour := 0; hour < 24; hour++ {
		if count, ok := hourMap[hour]; ok {
			stats.ByHour = append(stats.ByHour, AuditHourStat{Hour: hour, Count: count})
		}
	}

	// Top 10 recipients
	type rc struct {
		jid   string
		count int
	}
	var recipSlice []rc
	for jid, count := range recipMap {
		recipSlice = append(recipSlice, rc{jid: jid, count: count})
	}
	sort.Slice(recipSlice, func(i, j int) bool {
		return recipSlice[i].count > recipSlice[j].count
	})
	topN := 10
	if len(recipSlice) < topN {
		topN = len(recipSlice)
	}
	for i := 0; i < topN; i++ {
		stats.TopRecipients = append(stats.TopRecipients, RecipientStat{
			JID:      recipSlice[i].jid,
			DayCount: recipSlice[i].count,
		})
	}

	return stats
}

// LogSendOperationTo appends an audit entry to the given audit log path.
// It uses file locking for safe concurrent access and performs simple rotation
// when the file exceeds 1 MB.
func LogSendOperationTo(auditPath string, entry AuditEntry) error {
	lock := flock.New(auditPath + ".lock")
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("acquiring audit lock: %w", err)
	}
	defer lock.Unlock()

	// Ensure directory exists.
	dir := filepath.Dir(auditPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating audit directory: %w", err)
	}

	// Hash recipient JID if hashing is enabled
	if auditHashEnabled && entry.Recipient != "" && auditHashSalt != "" {
		entry.Recipient = HashJID(entry.Recipient, auditHashSalt)
	}

	// Check file size for rotation.
	if info, err := os.Stat(auditPath); err == nil && info.Size() > maxAuditSize {
		// Rotate: preserve .1 as .2 before overwriting.
		_ = os.Rename(auditPath+".1", auditPath+".2")
		_ = os.Rename(auditPath, auditPath+".1")
	}

	// Marshal entry as compact JSON (single line).
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshaling audit entry: %w", err)
	}

	// Append to file.
	f, err := os.OpenFile(auditPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("opening audit log: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("writing audit entry: %w", err)
	}

	return nil
}
