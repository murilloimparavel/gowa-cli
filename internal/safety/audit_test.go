package safety

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// HashJID
// ---------------------------------------------------------------------------

func TestHashJID_Deterministic(t *testing.T) {
	jid := "5511999999999@s.whatsapp.net"
	salt := "test-salt-abc"

	h1 := HashJID(jid, salt)
	h2 := HashJID(jid, salt)

	if h1 != h2 {
		t.Fatalf("HashJID not deterministic: %q != %q", h1, h2)
	}
}

func TestHashJID_DifferentSaltProducesDifferentHash(t *testing.T) {
	jid := "5511999999999@s.whatsapp.net"

	h1 := HashJID(jid, "salt-a")
	h2 := HashJID(jid, "salt-b")

	if h1 == h2 {
		t.Fatal("different salts should produce different hashes")
	}
}

func TestHashJID_DifferentJIDProducesDifferentHash(t *testing.T) {
	salt := "same-salt"

	h1 := HashJID("5511111111111@s.whatsapp.net", salt)
	h2 := HashJID("5522222222222@s.whatsapp.net", salt)

	if h1 == h2 {
		t.Fatal("different JIDs should produce different hashes")
	}
}

func TestHashJID_OutputIsHex64Chars(t *testing.T) {
	h := HashJID("jid", "salt")
	if len(h) != 64 {
		t.Errorf("expected 64 hex chars (sha256), got %d", len(h))
	}
}

// ---------------------------------------------------------------------------
// LoadOrCreateSalt
// ---------------------------------------------------------------------------

func TestLoadOrCreateSalt_CreatesFileIfMissing(t *testing.T) {
	dir := t.TempDir()
	saltPath := filepath.Join(dir, "sub", "audit.salt")

	salt, err := LoadOrCreateSalt(saltPath)
	if err != nil {
		t.Fatalf("LoadOrCreateSalt: %v", err)
	}
	if salt == "" {
		t.Fatal("expected non-empty salt")
	}
	// 32 random bytes → 64 hex chars
	if len(salt) != 64 {
		t.Errorf("expected 64 hex chars, got %d", len(salt))
	}

	// File must exist
	if _, err := os.Stat(saltPath); err != nil {
		t.Fatalf("salt file should exist: %v", err)
	}
}

func TestLoadOrCreateSalt_ReadsSameValueBack(t *testing.T) {
	dir := t.TempDir()
	saltPath := filepath.Join(dir, "audit.salt")

	salt1, err := LoadOrCreateSalt(saltPath)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}

	salt2, err := LoadOrCreateSalt(saltPath)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}

	if salt1 != salt2 {
		t.Fatalf("salt should persist: %q != %q", salt1, salt2)
	}
}

func TestLoadOrCreateSalt_FilePermissions(t *testing.T) {
	dir := t.TempDir()
	saltPath := filepath.Join(dir, "audit.salt")

	if _, err := LoadOrCreateSalt(saltPath); err != nil {
		t.Fatalf("LoadOrCreateSalt: %v", err)
	}

	info, err := os.Stat(saltPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected 0600 permissions, got %04o", perm)
	}
}

func TestLoadOrCreateSalt_UniqueSaltsPerGeneration(t *testing.T) {
	dir := t.TempDir()

	salt1, _ := LoadOrCreateSalt(filepath.Join(dir, "salt1"))
	salt2, _ := LoadOrCreateSalt(filepath.Join(dir, "salt2"))

	if salt1 == salt2 {
		t.Fatal("two independently generated salts should differ")
	}
}

// ---------------------------------------------------------------------------
// ReadAuditEntries
// ---------------------------------------------------------------------------

func TestReadAuditEntries_NonExistentFile(t *testing.T) {
	dir := t.TempDir()
	entries, err := ReadAuditEntries(filepath.Join(dir, "nonexistent.log"))
	if err != nil {
		t.Fatalf("expected nil error for missing file, got: %v", err)
	}
	if entries != nil {
		t.Fatalf("expected nil entries, got %d", len(entries))
	}
}

func TestReadAuditEntries_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")
	if err := os.WriteFile(logPath, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}

func TestReadAuditEntries_ValidEntries(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	e1 := AuditEntry{
		Timestamp: now.Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "5511999999999",
		Result:    "success",
	}
	e2 := AuditEntry{
		Timestamp: now.Add(-time.Hour).Format(time.RFC3339),
		Operation: "send_image",
		Recipient: "5522888888888",
		Result:    "error",
		ErrorMessage: "timeout",
	}
	writeAuditEntries(t, logPath, []AuditEntry{e1, e2})

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Recipient != e1.Recipient {
		t.Errorf("first entry recipient: expected %q, got %q", e1.Recipient, entries[0].Recipient)
	}
	if entries[1].ErrorMessage != "timeout" {
		t.Errorf("second entry error_message: expected 'timeout', got %q", entries[1].ErrorMessage)
	}
}

func TestReadAuditEntries_SkipsMalformedLines(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	validEntry := AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "5511999999999",
		Result:    "success",
	}
	data, _ := json.Marshal(validEntry)

	content := string(data) + "\n" +
		"not-valid-json\n" +
		"{broken json\n" +
		"\n" + // empty line
		string(data) + "\n"

	if err := os.WriteFile(logPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 valid entries (skipping malformed), got %d", len(entries))
	}
}

// ---------------------------------------------------------------------------
// PurgeAuditBefore
// ---------------------------------------------------------------------------

func TestPurgeAuditBefore_RemovesOldKeepsNew(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	old := AuditEntry{
		Timestamp: now.Add(-48 * time.Hour).Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "old-jid",
		Result:    "success",
	}
	recent := AuditEntry{
		Timestamp: now.Add(-1 * time.Hour).Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "new-jid",
		Result:    "success",
	}
	writeAuditEntries(t, logPath, []AuditEntry{old, recent})

	cutoff := now.Add(-24 * time.Hour)
	removed, err := PurgeAuditBefore(logPath, cutoff)
	if err != nil {
		t.Fatalf("PurgeAuditBefore: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("ReadAuditEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 remaining entry, got %d", len(entries))
	}
	if entries[0].Recipient != "new-jid" {
		t.Errorf("expected new-jid to remain, got %q", entries[0].Recipient)
	}
}

func TestPurgeAuditBefore_RemovesAll(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	entries := []AuditEntry{
		{Timestamp: now.Add(-72 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "a", Result: "success"},
		{Timestamp: now.Add(-48 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "b", Result: "success"},
	}
	writeAuditEntries(t, logPath, entries)

	removed, err := PurgeAuditBefore(logPath, now)
	if err != nil {
		t.Fatalf("PurgeAuditBefore: %v", err)
	}
	if removed != 2 {
		t.Fatalf("expected 2 removed, got %d", removed)
	}

	remaining, _ := ReadAuditEntries(logPath)
	if len(remaining) != 0 {
		t.Errorf("expected 0 remaining, got %d", len(remaining))
	}
}

func TestPurgeAuditBefore_RemovesNone(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	entries := []AuditEntry{
		{Timestamp: now.Add(-1 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "a", Result: "success"},
	}
	writeAuditEntries(t, logPath, entries)

	cutoff := now.Add(-24 * time.Hour)
	removed, err := PurgeAuditBefore(logPath, cutoff)
	if err != nil {
		t.Fatalf("PurgeAuditBefore: %v", err)
	}
	if removed != 0 {
		t.Fatalf("expected 0 removed, got %d", removed)
	}
}

func TestPurgeAuditBefore_MalformedTimestampTreatedAsOld(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	// Write one entry with bad timestamp and one valid recent entry.
	badEntry := AuditEntry{
		Timestamp: "not-a-date",
		Operation: "send_text",
		Recipient: "bad",
		Result:    "success",
	}
	goodEntry := AuditEntry{
		Timestamp: now.Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "good",
		Result:    "success",
	}
	writeAuditEntries(t, logPath, []AuditEntry{badEntry, goodEntry})

	removed, err := PurgeAuditBefore(logPath, now.Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("PurgeAuditBefore: %v", err)
	}
	// bad timestamp should be purged (parse error → removed)
	if removed != 1 {
		t.Fatalf("expected 1 removed (malformed timestamp), got %d", removed)
	}

	entries, _ := ReadAuditEntries(logPath)
	if len(entries) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(entries))
	}
	if entries[0].Recipient != "good" {
		t.Errorf("expected 'good' to remain, got %q", entries[0].Recipient)
	}
}

// ---------------------------------------------------------------------------
// ComputeAuditStats
// ---------------------------------------------------------------------------

func TestComputeAuditStats_Empty(t *testing.T) {
	stats := ComputeAuditStats(nil)
	if stats.TotalEntries != 0 {
		t.Errorf("expected 0 total entries, got %d", stats.TotalEntries)
	}
	if stats.SendCount != 0 {
		t.Errorf("expected 0 send count, got %d", stats.SendCount)
	}
	if stats.ErrorCount != 0 {
		t.Errorf("expected 0 error count, got %d", stats.ErrorCount)
	}
}

func TestComputeAuditStats_CountsSuccessAndError(t *testing.T) {
	now := time.Now().UTC()
	entries := []AuditEntry{
		{Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "a", Result: "success"},
		{Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "b", Result: "success"},
		{Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "c", Result: "error", ErrorMessage: "timeout"},
	}

	stats := ComputeAuditStats(entries)
	if stats.TotalEntries != 3 {
		t.Errorf("expected 3 total, got %d", stats.TotalEntries)
	}
	if stats.SendCount != 2 {
		t.Errorf("expected 2 sends, got %d", stats.SendCount)
	}
	if stats.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", stats.ErrorCount)
	}
}

func TestComputeAuditStats_ByDay(t *testing.T) {
	entries := []AuditEntry{
		{Timestamp: "2026-01-15T10:00:00Z", Operation: "send_text", Recipient: "a", Result: "success"},
		{Timestamp: "2026-01-15T14:00:00Z", Operation: "send_text", Recipient: "b", Result: "success"},
		{Timestamp: "2026-01-16T10:00:00Z", Operation: "send_text", Recipient: "c", Result: "success"},
	}

	stats := ComputeAuditStats(entries)
	if len(stats.ByDay) != 2 {
		t.Fatalf("expected 2 day buckets, got %d", len(stats.ByDay))
	}
	if stats.ByDay[0].Date != "2026-01-15" || stats.ByDay[0].Count != 2 {
		t.Errorf("day[0]: expected 2026-01-15 count=2, got %s count=%d", stats.ByDay[0].Date, stats.ByDay[0].Count)
	}
	if stats.ByDay[1].Date != "2026-01-16" || stats.ByDay[1].Count != 1 {
		t.Errorf("day[1]: expected 2026-01-16 count=1, got %s count=%d", stats.ByDay[1].Date, stats.ByDay[1].Count)
	}
}

func TestComputeAuditStats_ByHour(t *testing.T) {
	entries := []AuditEntry{
		{Timestamp: "2026-01-15T10:00:00Z", Operation: "send_text", Recipient: "a", Result: "success"},
		{Timestamp: "2026-01-15T10:30:00Z", Operation: "send_text", Recipient: "b", Result: "success"},
		{Timestamp: "2026-01-15T14:00:00Z", Operation: "send_text", Recipient: "c", Result: "success"},
	}

	stats := ComputeAuditStats(entries)
	if len(stats.ByHour) != 2 {
		t.Fatalf("expected 2 hour buckets, got %d", len(stats.ByHour))
	}
	// Hour 10 should have 2 entries
	found := false
	for _, h := range stats.ByHour {
		if h.Hour == 10 && h.Count == 2 {
			found = true
		}
	}
	if !found {
		t.Error("expected hour 10 with count 2")
	}
}

func TestComputeAuditStats_TopRecipients(t *testing.T) {
	now := time.Now().UTC()
	entries := make([]AuditEntry, 0)
	// "top" gets 5 entries, "second" gets 3, "third" gets 1
	for i := 0; i < 5; i++ {
		entries = append(entries, AuditEntry{
			Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "top-jid", Result: "success",
		})
	}
	for i := 0; i < 3; i++ {
		entries = append(entries, AuditEntry{
			Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "second-jid", Result: "success",
		})
	}
	entries = append(entries, AuditEntry{
		Timestamp: now.Format(time.RFC3339), Operation: "send_text", Recipient: "third-jid", Result: "success",
	})

	stats := ComputeAuditStats(entries)
	if len(stats.TopRecipients) != 3 {
		t.Fatalf("expected 3 top recipients, got %d", len(stats.TopRecipients))
	}
	if stats.TopRecipients[0].JID != "top-jid" {
		t.Errorf("expected top recipient 'top-jid', got %q", stats.TopRecipients[0].JID)
	}
	if stats.TopRecipients[0].DayCount != 5 {
		t.Errorf("expected top count 5, got %d", stats.TopRecipients[0].DayCount)
	}
	if stats.TopRecipients[1].JID != "second-jid" {
		t.Errorf("expected second recipient 'second-jid', got %q", stats.TopRecipients[1].JID)
	}
}

func TestComputeAuditStats_TopRecipientsMaxTen(t *testing.T) {
	now := time.Now().UTC()
	var entries []AuditEntry
	// Create 15 distinct recipients
	for i := 0; i < 15; i++ {
		entries = append(entries, AuditEntry{
			Timestamp: now.Format(time.RFC3339),
			Operation: "send_text",
			Recipient: strings.Repeat("x", i+1), // unique recipients
			Result:    "success",
		})
	}

	stats := ComputeAuditStats(entries)
	if len(stats.TopRecipients) != 10 {
		t.Errorf("expected max 10 top recipients, got %d", len(stats.TopRecipients))
	}
}

// ---------------------------------------------------------------------------
// EnforceRetention
// ---------------------------------------------------------------------------

func TestEnforceRetention_PurgesOldEntries(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	now := time.Now().UTC()
	entries := []AuditEntry{
		{Timestamp: now.Add(-10 * 24 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "old", Result: "success"},
		{Timestamp: now.Add(-1 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "recent", Result: "success"},
	}
	writeAuditEntries(t, logPath, entries)

	removed, err := EnforceRetention(logPath, 7)
	if err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}

	remaining, _ := ReadAuditEntries(logPath)
	if len(remaining) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(remaining))
	}
	if remaining[0].Recipient != "recent" {
		t.Errorf("expected 'recent' to remain, got %q", remaining[0].Recipient)
	}
}

func TestEnforceRetention_ZeroDaysNoOp(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	entries := []AuditEntry{
		{Timestamp: time.Now().UTC().Add(-100 * 24 * time.Hour).Format(time.RFC3339), Operation: "send_text", Recipient: "a", Result: "success"},
	}
	writeAuditEntries(t, logPath, entries)

	removed, err := EnforceRetention(logPath, 0)
	if err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}
	if removed != 0 {
		t.Errorf("expected 0 removed for retentionDays=0, got %d", removed)
	}
}

func TestEnforceRetention_NegativeDaysNoOp(t *testing.T) {
	removed, err := EnforceRetention("/nonexistent/path", -5)
	if err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}
	if removed != 0 {
		t.Errorf("expected 0 removed for negative retentionDays, got %d", removed)
	}
}

// ---------------------------------------------------------------------------
// LogSendOperationTo
// ---------------------------------------------------------------------------

func TestLogSendOperationTo_WritesEntry(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	entry := AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "5511999999999",
		Result:    "success",
	}
	if err := LogSendOperationTo(logPath, entry); err != nil {
		t.Fatalf("LogSendOperationTo: %v", err)
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("ReadAuditEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Recipient != "5511999999999" {
		t.Errorf("expected recipient '5511999999999', got %q", entries[0].Recipient)
	}
}

func TestLogSendOperationTo_HashesJIDWhenEnabled(t *testing.T) {
	// Ensure hashing state is restored after test
	defer DisableAuditHashing()

	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	InitAuditHashing("my-test-salt")

	entry := AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_text",
		Recipient: "5511999999999",
		Result:    "success",
	}
	if err := LogSendOperationTo(logPath, entry); err != nil {
		t.Fatalf("LogSendOperationTo: %v", err)
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("ReadAuditEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	expectedHash := HashJID("5511999999999", "my-test-salt")
	if entries[0].Recipient != expectedHash {
		t.Errorf("expected hashed recipient %q, got %q", expectedHash, entries[0].Recipient)
	}
}

func TestLogSendOperationTo_AppendsMultipleEntries(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.log")

	for i := 0; i < 3; i++ {
		entry := AuditEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Operation: "send_text",
			Recipient: "5511999999999",
			Result:    "success",
		}
		if err := LogSendOperationTo(logPath, entry); err != nil {
			t.Fatalf("LogSendOperationTo iteration %d: %v", i, err)
		}
	}

	entries, err := ReadAuditEntries(logPath)
	if err != nil {
		t.Fatalf("ReadAuditEntries: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries after 3 writes, got %d", len(entries))
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// writeAuditEntries writes a slice of AuditEntry as JSONL to the given path.
func writeAuditEntries(t *testing.T, logPath string, entries []AuditEntry) {
	t.Helper()
	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var lines []byte
	for _, e := range entries {
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatalf("marshal entry: %v", err)
		}
		lines = append(lines, append(data, '\n')...)
	}
	if err := os.WriteFile(logPath, lines, 0600); err != nil {
		t.Fatalf("write audit log: %v", err)
	}
}
