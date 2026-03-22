package safety

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/clierr"
)

func TestCheckRateLimit_AllowsWithinLimit(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Empty state (no file) — should allow.
	if err := CheckRateLimit(statePath); err != nil {
		t.Fatalf("expected nil error for empty state, got: %v", err)
	}
}

func TestCheckRateLimit_BlocksPerMinute(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 3 timestamps within the last minute (hits PerMinute=3 limit).
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerMinute)
	for i := range timestamps {
		timestamps[i] = now.Add(-time.Duration(i*10) * time.Second).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckRateLimit(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "minute") {
		t.Errorf("error should mention 'minute', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckRateLimit_BlocksPerHour(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 30 timestamps spread across the last hour, but NOT more than
	// PerMinute in any single minute window.
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerHour)
	for i := range timestamps {
		// Spread evenly: one every 2 minutes within the hour.
		offset := time.Duration(i) * 2 * time.Minute
		timestamps[i] = now.Add(-offset).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckRateLimit(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	// Could trigger minute or hour — just verify it triggers.
	if !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error should contain 'Rate limit exceeded', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckRateLimit_BlocksPerDay(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 200 timestamps spread across 24h, avoiding per-minute/per-hour
	// triggers by spacing them 7 minutes apart (200 * 7min = ~23.3h).
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerDay)
	for i := range timestamps {
		offset := time.Duration(i) * 7 * time.Minute
		timestamps[i] = now.Add(-offset).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckRateLimit(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error should contain 'Rate limit exceeded', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckRateLimit_ErrorMessage(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerMinute)
	for i := range timestamps {
		timestamps[i] = now.Add(-time.Duration(i*5) * time.Second).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckRateLimit(statePath)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	if !strings.Contains(msg, "Rate limit exceeded") {
		t.Errorf("error should contain 'Rate limit exceeded', got: %s", msg)
	}
	if !strings.Contains(msg, "messages sent in last") {
		t.Errorf("error should contain 'messages sent in last', got: %s", msg)
	}
	if !strings.Contains(msg, "Wait") {
		t.Errorf("error should contain 'Wait', got: %s", msg)
	}

	var cliErr *clierr.CLIError
	if !errors.As(err, &cliErr) {
		t.Fatalf("expected *clierr.CLIError, got %T", err)
	}
	if cliErr.Code != 6 {
		t.Errorf("expected Code 6, got %d", cliErr.Code)
	}
	if cliErr.Type != "rate_limit" {
		t.Errorf("expected Type 'rate_limit', got %q", cliErr.Type)
	}
	if cliErr.Recovery == "" {
		t.Error("expected non-empty Recovery hint")
	}
}

func TestCheckAndRecordSend_RecordsTimestamp(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	if err := CheckAndRecordSend(statePath); err != nil {
		t.Fatalf("CheckAndRecordSend: %v", err)
	}

	state, err := LoadState(statePath)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(state.MessagesSent) != 1 {
		t.Fatalf("expected 1 entry after record, got %d", len(state.MessagesSent))
	}

	// Verify the recorded timestamp is recent.
	ts, err := time.Parse(time.RFC3339, state.MessagesSent[0])
	if err != nil {
		t.Fatalf("recorded timestamp is not RFC3339: %v", err)
	}
	if time.Since(ts) > 5*time.Second {
		t.Errorf("recorded timestamp is too old: %v", ts)
	}
}

func TestCheckAndRecordSend_BlocksWhenFull(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Pre-fill with PerMinute timestamps in the last minute.
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerMinute)
	for i := range timestamps {
		timestamps[i] = now.Add(-time.Duration(i*5) * time.Second).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckAndRecordSend(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error should mention rate limit, got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)

	// Verify no new entry was added.
	state, err := LoadState(statePath)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(state.MessagesSent) != DefaultLimits.PerMinute {
		t.Errorf("expected %d entries (unchanged), got %d", DefaultLimits.PerMinute, len(state.MessagesSent))
	}
}

func TestRecordSend_AppendsTimestamp(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Start with one existing entry.
	existing := time.Now().UTC().Add(-10 * time.Minute).Format(time.RFC3339)
	writeState(t, statePath, []string{existing})

	if err := RecordSend(statePath); err != nil {
		t.Fatalf("RecordSend: %v", err)
	}

	state, err := LoadState(statePath)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(state.MessagesSent) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(state.MessagesSent))
	}
	if state.MessagesSent[0] != existing {
		t.Errorf("first entry should be preserved, got %q", state.MessagesSent[0])
	}
}

// assertCLIErrorCode is a test helper that verifies the error is a *clierr.CLIError
// with the expected exit code.
func assertCLIErrorCode(t *testing.T, err error, expectedCode int) {
	t.Helper()
	var cliErr *clierr.CLIError
	if !errors.As(err, &cliErr) {
		t.Fatalf("expected *clierr.CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != expectedCode {
		t.Errorf("expected exit code %d, got %d", expectedCode, cliErr.Code)
	}
	if cliErr.Type != "rate_limit" {
		t.Errorf("expected Type 'rate_limit', got %q", cliErr.Type)
	}
}

// writeState is a test helper that writes a state file with the given timestamps.
func writeState(t *testing.T, statePath string, timestamps []string) {
	t.Helper()
	state := &State{MessagesSent: timestamps}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}
	dir := filepath.Dir(statePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(statePath, data, 0600); err != nil {
		t.Fatalf("write state: %v", err)
	}
}
