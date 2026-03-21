package whatsapp

import (
	"fmt"

	"github.com/murilloimparavel/gowa-cli/internal/client"
)

// wrapError wraps a whatsmeow or internal error into a CLIError
// for consistent error handling across the CLI.
func wrapError(operation string, err error) *client.CLIError {
	if err == nil {
		return nil
	}

	// If already a CLIError, return as-is
	if cliErr, ok := err.(*client.CLIError); ok {
		return cliErr
	}

	return &client.CLIError{
		Type:     "whatsapp_error",
		Code:     5,
		Message:  fmt.Sprintf("WhatsApp error (%s): %s", operation, err.Error()),
		Recovery: "Check your WhatsApp connection. Run 'gowa daemon status' for details",
		Original: err,
	}
}
