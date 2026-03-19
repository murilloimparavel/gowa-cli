package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/auth"
	"github.com/murilloimparavel/gowa-cli/internal/config"
)

// newTestClient creates a Client pointing at the given test server URL.
// Auth is configured with dummy credentials so IsAuthenticated() returns true.
func newTestClient(t *testing.T, serverURL string) *Client {
	t.Helper()

	cfg, err := config.New()
	if err != nil {
		t.Fatalf("creating config: %v", err)
	}
	cfg.Set("api_url", serverURL)
	cfg.Set("username", "testuser")
	cfg.Set("password", "testpass")

	a := auth.New(cfg)

	// Use a temp dir for state so safety.CheckAndRecordSend works without
	// touching the real user config.
	stateDir := t.TempDir()
	statePath := filepath.Join(stateDir, "state.json")

	return &Client{
		http:      &http.Client{Timeout: 10 * time.Second},
		baseURL:   serverURL,
		auth:      a,
		deviceID:  "test-device",
		statePath: statePath,
	}
}

// ---------------------------------------------------------------------------
// Retry tests
// ---------------------------------------------------------------------------

func TestGet_RetriesOn500(t *testing.T) {
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  500,
			Code:    "INTERNAL_ERROR",
			Message: "server down",
		})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.Get("/api/test", nil)

	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}

	// The client should have retried 3 times total (attempts 0, 1, 2).
	got := int(hits.Load())
	if got != 3 {
		t.Errorf("expected 3 attempts, got %d", got)
	}

	cliErr, ok := err.(*CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Type != "server_error" {
		t.Errorf("expected type server_error, got %s", cliErr.Type)
	}
}

func TestGet_RetriesOnConnectionError(t *testing.T) {
	// Point at a server that is already closed — every attempt will fail.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := srv.URL
	srv.Close() // close immediately

	c := newTestClient(t, closedURL)
	_, err := c.Get("/api/test", nil)

	if err == nil {
		t.Fatal("expected connection error, got nil")
	}

	cliErr, ok := err.(*CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Type != "server_error" {
		t.Errorf("expected type server_error, got %s", cliErr.Type)
	}
}

func TestPostSend_NoRetry(t *testing.T) {
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  500,
			Code:    "INTERNAL_ERROR",
			Message: "server down",
		})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.Post("/api/send/text", map[string]string{"phone": "123", "message": "hi"})

	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}

	// POST /send/ must NOT retry — exactly 1 attempt.
	got := int(hits.Load())
	if got != 1 {
		t.Errorf("expected 1 attempt for POST /send/, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// Error mapping tests
// ---------------------------------------------------------------------------

func TestFromHTTPStatus_ErrorMapping(t *testing.T) {
	tests := []struct {
		status   int
		wantCode int
		wantType string
	}{
		{200, 0, ""},       // no error
		{204, 0, ""},       // no error
		{400, 2, "usage_error"},
		{401, 3, "auth_error"},
		{403, 3, "auth_error"},
		{404, 4, "not_found"},
		{409, 2, "conflict"},
		{429, 6, "rate_limit"},
		{500, 5, "server_error"},
		{502, 5, "server_error"},
		{503, 5, "server_error"},
	}

	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			cliErr := FromHTTPStatus(tt.status, "test message")

			if tt.wantCode == 0 {
				if cliErr != nil {
					t.Errorf("expected nil for status %d, got %+v", tt.status, cliErr)
				}
				return
			}

			if cliErr == nil {
				t.Fatalf("expected CLIError for status %d, got nil", tt.status)
			}
			if cliErr.Code != tt.wantCode {
				t.Errorf("status %d: expected exit code %d, got %d", tt.status, tt.wantCode, cliErr.Code)
			}
			if cliErr.Type != tt.wantType {
				t.Errorf("status %d: expected type %q, got %q", tt.status, tt.wantType, cliErr.Type)
			}
		})
	}
}

func TestFromHTTPStatus_SuccessReturnsNil(t *testing.T) {
	for _, code := range []int{200, 201, 204, 299} {
		if err := FromHTTPStatus(code, "ok"); err != nil {
			t.Errorf("expected nil for %d, got %+v", code, err)
		}
	}
}

// ---------------------------------------------------------------------------
// CLIError tests
// ---------------------------------------------------------------------------

func TestCLIError_Error(t *testing.T) {
	e := &CLIError{
		Type:     "auth_error",
		Code:     3,
		Message:  "Authentication failed",
		Recovery: "Run 'gowa auth login'",
	}
	got := e.Error()
	if got != "Authentication failed\n  Hint: Run 'gowa auth login'" {
		t.Errorf("unexpected Error() output: %s", got)
	}
}

func TestCLIError_ErrorWithoutRecovery(t *testing.T) {
	e := &CLIError{
		Type:    "general",
		Code:    1,
		Message: "something went wrong",
	}
	if e.Error() != "something went wrong" {
		t.Errorf("unexpected Error() output: %s", e.Error())
	}
}

func TestCLIError_ExitCode(t *testing.T) {
	e := &CLIError{Code: 5}
	if e.ExitCode() != 5 {
		t.Errorf("expected exit code 5, got %d", e.ExitCode())
	}
}

func TestConnectionError(t *testing.T) {
	err := ConnectionError("http://localhost:3000", os.ErrNotExist)
	if err.Type != "server_error" {
		t.Errorf("expected type server_error, got %s", err.Type)
	}
	if err.Code != 5 {
		t.Errorf("expected code 5, got %d", err.Code)
	}
	if err.Unwrap() != os.ErrNotExist {
		t.Error("Unwrap() did not return original error")
	}
}

// ---------------------------------------------------------------------------
// Successful GET / POST tests
// ---------------------------------------------------------------------------

func TestGet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("expected Authorization header")
		}
		if r.Header.Get("X-Device-Id") != "test-device" {
			t.Errorf("expected X-Device-Id=test-device, got %s", r.Header.Get("X-Device-Id"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Status:  200,
			Code:    "SUCCESS",
			Message: "ok",
			Results: json.RawMessage(`[{"id":"1"}]`),
		})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	resp, err := c.Get("/api/devices", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != 200 {
		t.Errorf("expected status 200, got %d", resp.Status)
	}
	if resp.Code != "SUCCESS" {
		t.Errorf("expected code SUCCESS, got %s", resp.Code)
	}
}

func TestPost_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Status:  200,
			Code:    "SUCCESS",
			Message: "created",
		})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	resp, err := c.Post("/api/groups", map[string]string{"name": "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != 200 {
		t.Errorf("expected status 200, got %d", resp.Status)
	}
}

func TestGet_HTTPErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		httpStatus int
		wantType   string
		wantCode   int
	}{
		{"bad_request", 400, "usage_error", 2},
		{"unauthorized", 401, "auth_error", 3},
		{"not_found", 404, "not_found", 4},
		{"rate_limit", 429, "rate_limit", 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.httpStatus)
				json.NewEncoder(w).Encode(APIResponse{
					Status:  tt.httpStatus,
					Code:    "ERROR",
					Message: "test error",
				})
			}))
			defer srv.Close()

			c := newTestClient(t, srv.URL)
			_, err := c.Get("/api/test", nil)

			if err == nil {
				t.Fatalf("expected error for HTTP %d", tt.httpStatus)
			}
			cliErr, ok := err.(*CLIError)
			if !ok {
				t.Fatalf("expected *CLIError, got %T", err)
			}
			if cliErr.Type != tt.wantType {
				t.Errorf("expected type %q, got %q", tt.wantType, cliErr.Type)
			}
			if cliErr.Code != tt.wantCode {
				t.Errorf("expected code %d, got %d", tt.wantCode, cliErr.Code)
			}
		})
	}
}

func TestDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Status:  200,
			Code:    "SUCCESS",
			Message: "deleted",
		})
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	resp, err := c.Delete("/api/devices/123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Code != "SUCCESS" {
		t.Errorf("expected SUCCESS, got %s", resp.Code)
	}
}

func TestGet_NonJSONSuccessResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("plain text response"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	resp, err := c.Get("/api/health", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != 200 {
		t.Errorf("expected status 200, got %d", resp.Status)
	}
	if resp.Code != "SUCCESS" {
		t.Errorf("expected code SUCCESS, got %s", resp.Code)
	}
}

func TestGet_NonJSONErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("<html>Bad Gateway</html>"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.Get("/api/test", nil)
	if err == nil {
		t.Fatal("expected error for non-JSON error response")
	}
	cliErr, ok := err.(*CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T", err)
	}
	if cliErr.Type != "parse_error" {
		t.Errorf("expected type parse_error, got %s", cliErr.Type)
	}
}
