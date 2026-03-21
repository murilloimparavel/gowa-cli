package whatsapp

import (
	"errors"
	"testing"

	"github.com/murilloimparavel/gowa-cli/internal/client"
)

func TestWrapError_NilError(t *testing.T) {
	result := wrapError("test", nil)
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestWrapError_GenericError(t *testing.T) {
	err := errors.New("connection refused")
	result := wrapError("connecting", err)

	if result == nil {
		t.Fatal("expected CLIError, got nil")
	}
	if result.Type != "whatsapp_error" {
		t.Errorf("Type = %q, want %q", result.Type, "whatsapp_error")
	}
	if result.Code != 5 {
		t.Errorf("Code = %d, want 5", result.Code)
	}
	if result.Original != err {
		t.Error("Original should reference the wrapped error")
	}
	if result.Recovery == "" {
		t.Error("Recovery hint should not be empty")
	}
}

func TestWrapError_CLIErrorPassthrough(t *testing.T) {
	original := &client.CLIError{
		Type:    "auth_error",
		Code:    3,
		Message: "not authenticated",
	}

	result := wrapError("sending", original)
	if result != original {
		t.Error("CLIError should pass through unchanged")
	}
}

func TestWrapError_MessageContainsOperation(t *testing.T) {
	err := errors.New("timeout")
	result := wrapError("uploading image", err)

	if result == nil {
		t.Fatal("expected CLIError, got nil")
	}
	want := "WhatsApp error (uploading image): timeout"
	if result.Message != want {
		t.Errorf("Message = %q, want %q", result.Message, want)
	}
}
