package whatsapp

import (
	"errors"
	"fmt"

	"github.com/murilloimparavel/gowa-cli/internal/client"
	"go.mau.fi/whatsmeow"
)

// wrapError wraps a whatsmeow or internal error into a CLIError
// for consistent error handling across the CLI.
// It maps known whatsmeow sentinel errors to specific exit codes:
//   - ErrNotLoggedIn, ErrNoSession → 7 (session expired)
//   - ErrNotConnected, ErrMessageTimedOut → 5 (server/connection error)
//   - ErrQRStoreContainsID, ErrBroadcastListUnsupported, ErrRecipientADJID → 2 (usage error)
//   - unknown errors → 1 (general)
func wrapError(operation string, err error) *client.CLIError {
	if err == nil {
		return nil
	}

	// If already a CLIError, return as-is
	if cliErr, ok := err.(*client.CLIError); ok {
		return cliErr
	}

	// Map known whatsmeow errors to specific exit codes
	switch {
	// Session expired — need to re-pair
	case errors.Is(err, whatsmeow.ErrNotLoggedIn):
		return &client.CLIError{
			Type:     "auth_error",
			Code:     7,
			Message:  fmt.Sprintf("WhatsApp session expired (%s): %s", operation, err.Error()),
			Recovery: "Session expired. Run 'gowa pair' to re-authenticate",
			Original: err,
		}
	case errors.Is(err, whatsmeow.ErrNoSession):
		return &client.CLIError{
			Type:     "auth_error",
			Code:     7,
			Message:  fmt.Sprintf("WhatsApp session not found (%s): %s", operation, err.Error()),
			Recovery: "No active session. Run 'gowa pair' to authenticate",
			Original: err,
		}

	// Connection / server errors
	case errors.Is(err, whatsmeow.ErrNotConnected):
		return &client.CLIError{
			Type:     "connection_error",
			Code:     5,
			Message:  fmt.Sprintf("WhatsApp not connected (%s): %s", operation, err.Error()),
			Recovery: "Check your internet connection. Run 'gowa daemon status' for details",
			Original: err,
		}
	case errors.Is(err, whatsmeow.ErrMessageTimedOut):
		return &client.CLIError{
			Type:     "server_error",
			Code:     5,
			Message:  fmt.Sprintf("WhatsApp message timed out (%s): %s", operation, err.Error()),
			Recovery: "Message send timed out. Try again or check 'gowa daemon status'",
			Original: err,
		}

	// Usage errors — bad input or unsupported operation
	case errors.Is(err, whatsmeow.ErrQRStoreContainsID):
		return &client.CLIError{
			Type:     "usage_error",
			Code:     2,
			Message:  fmt.Sprintf("WhatsApp error (%s): %s", operation, err.Error()),
			Recovery: "Device is already paired. Use 'gowa device list' to check active devices",
			Original: err,
		}
	case errors.Is(err, whatsmeow.ErrBroadcastListUnsupported):
		return &client.CLIError{
			Type:     "usage_error",
			Code:     2,
			Message:  fmt.Sprintf("WhatsApp error (%s): %s", operation, err.Error()),
			Recovery: "Broadcast lists are not supported. Send messages individually instead",
			Original: err,
		}
	case errors.Is(err, whatsmeow.ErrRecipientADJID):
		return &client.CLIError{
			Type:     "usage_error",
			Code:     2,
			Message:  fmt.Sprintf("WhatsApp error (%s): %s", operation, err.Error()),
			Recovery: "Invalid recipient JID. Use a user JID without device part (e.g., 5511999999999@s.whatsapp.net)",
			Original: err,
		}

	// Default — unknown error
	default:
		return &client.CLIError{
			Type:     "general",
			Code:     1,
			Message:  fmt.Sprintf("WhatsApp error (%s): %s", operation, err.Error()),
			Recovery: "Check your WhatsApp connection. Run 'gowa daemon status' for details",
			Original: err,
		}
	}
}
