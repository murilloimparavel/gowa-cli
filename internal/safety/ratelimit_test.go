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

func TestCheckAndRecordSend_AllowsWithinLimit(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Empty state (no file) — should allow.
	if err := CheckAndRecordSend(statePath); err != nil {
		t.Fatalf("expected nil error for empty state, got: %v", err)
	}
}

func TestCheckAndRecordSend_BlocksPerMinute(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 3 timestamps within the last minute (hits PerMinute=3 limit).
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerMinute)
	for i := range timestamps {
		timestamps[i] = now.Add(-time.Duration(i*10) * time.Second).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckAndRecordSend(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "minute") {
		t.Errorf("error should mention 'minute', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckAndRecordSend_BlocksPerHour(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 30 timestamps spread across the last hour.
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerHour)
	for i := range timestamps {
		offset := time.Duration(i) * 2 * time.Minute
		timestamps[i] = now.Add(-offset).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckAndRecordSend(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error should contain 'Rate limit exceeded', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckAndRecordSend_BlocksPerDay(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Fill with 200 timestamps spread across 24h.
	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerDay)
	for i := range timestamps {
		offset := time.Duration(i) * 7 * time.Minute
		timestamps[i] = now.Add(-offset).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckAndRecordSend(statePath)
	if err == nil {
		t.Fatal("expected rate limit error, got nil")
	}
	if !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error should contain 'Rate limit exceeded', got: %v", err)
	}
	assertCLIErrorCode(t, err, 6)
}

func TestCheckAndRecordSend_ErrorFormat(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	now := time.Now().UTC()
	timestamps := make([]string, DefaultLimits.PerMinute)
	for i := range timestamps {
		timestamps[i] = now.Add(-time.Duration(i*5) * time.Second).Format(time.RFC3339)
	}
	writeState(t, statePath, timestamps)

	err := CheckAndRecordSend(statePath)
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

	ts, err := time.Parse(time.RFC3339, state.MessagesSent[0])
	if err != nil {
		t.Fatalf("recorded timestamp is not RFC3339: %v", err)
	}
	if time.Since(ts) > 5*time.Second {
		t.Errorf("recorded timestamp is too old: %v", ts)
	}
}

func TestCheckAndRecordSend_BlocksAndDoesNotRecord(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")

	// Pre-fill with PerMinute timestamps.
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

// assertCLIErrorCode verifies the error is a *clierr.CLIError with the expected exit code.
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

// writeState writes a state file with the given timestamps.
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
