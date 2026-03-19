package client

import "fmt"

type CLIError struct {
	Type     string
	Code     int
	Message  string
	Recovery string
	Original error
}

func (e *CLIError) Error() string {
	if e.Recovery != "" {
		return fmt.Sprintf("%s\n  Hint: %s", e.Message, e.Recovery)
	}
	return e.Message
}

func (e *CLIError) ExitCode() int {
	return e.Code
}

func (e *CLIError) Unwrap() error {
	return e.Original
}

func FromHTTPStatus(status int, message string) *CLIError {
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == 400:
		return &CLIError{
			Type:     "usage_error",
			Code:     2,
			Message:  fmt.Sprintf("Bad request: %s", message),
			Recovery: "Check your command flags and arguments",
		}
	case status == 401 || status == 403:
		return &CLIError{
			Type:     "auth_error",
			Code:     3,
			Message:  fmt.Sprintf("Authentication failed: %s", message),
			Recovery: "Run 'gowa auth login' to configure credentials",
		}
	case status == 404:
		return &CLIError{
			Type:     "not_found",
			Code:     4,
			Message:  fmt.Sprintf("Not found: %s", message),
			Recovery: "Verify the resource ID. Use 'gowa <resource> list' to see available items",
		}
	case status == 409:
		return &CLIError{
			Type:     "conflict",
			Code:     2,
			Message:  fmt.Sprintf("Conflict: %s", message),
			Recovery: "The resource already exists or is in a conflicting state",
		}
	case status == 429:
		return &CLIError{
			Type:     "rate_limit",
			Code:     6,
			Message:  "Rate limited by server",
			Recovery: "Wait a moment and try again",
		}
	case status >= 500:
		return &CLIError{
			Type:     "server_error",
			Code:     5,
			Message:  fmt.Sprintf("Server error: %s", message),
			Recovery: "Check if GOWA server is running and healthy",
		}
	default:
		return &CLIError{
			Type:    "general",
			Code:    1,
			Message: fmt.Sprintf("Unexpected error (HTTP %d): %s", status, message),
		}
	}
}

func ConnectionError(url string, err error) *CLIError {
	return &CLIError{
		Type:     "server_error",
		Code:     5,
		Message:  fmt.Sprintf("Cannot connect to GOWA server at %s", url),
		Recovery: fmt.Sprintf("Check if the server is running. Start with: docker run -p 3000:3000 aldinokemal2104/go-whatsapp-web-multidevice"),
		Original: err,
	}
}
