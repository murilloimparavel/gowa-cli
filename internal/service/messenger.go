package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/client"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

// Messenger is the unified interface for sending WhatsApp messages
// across all modes (daemon, REST API, on-demand).
type Messenger interface {
	SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error)
	SendImage(ctx context.Context, to, filePath, caption string) (*SendResult, error)
	SendFile(ctx context.Context, to, filePath string) (*SendResult, error)
	Close() error
}

// DaemonMessenger sends messages via the daemon Unix socket.
type DaemonMessenger struct {
	client    *daemon.Client
	auditPath string
}

// NewDaemonMessenger creates a messenger that routes through the daemon.
func NewDaemonMessenger(dc *daemon.Client) *DaemonMessenger {
	return &DaemonMessenger{
		client:    dc,
		auditPath: safety.DefaultAuditPath(),
	}
}

// logAudit records a send operation to the audit log.
func (m *DaemonMessenger) logAudit(operation, recipient, result string, sendErr error) {
	entry := safety.AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: operation,
		Recipient: recipient,
		Result:    result,
	}
	if sendErr != nil {
		entry.ErrorMessage = sendErr.Error()
	}
	_ = safety.LogSendOperationTo(m.auditPath, entry)
}

func (m *DaemonMessenger) SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error) {
	resp, err := m.client.Call("send.text", map[string]string{
		"to":       to,
		"message":  message,
		"reply_to": replyTo,
	})
	if err != nil {
		m.logAudit("send_text", to, "error", err)
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	result, parseErr := parseDaemonResult(resp)
	if parseErr != nil {
		m.logAudit("send_text", to, "error", parseErr)
		return nil, parseErr
	}
	m.logAudit("send_text", to, "success", nil)
	return result, nil
}

func (m *DaemonMessenger) SendImage(ctx context.Context, to, filePath, caption string) (*SendResult, error) {
	resp, err := m.client.Call("send.image", map[string]string{
		"to":      to,
		"file":    filePath,
		"caption": caption,
	})
	if err != nil {
		m.logAudit("send_image", to, "error", err)
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	result, parseErr := parseDaemonResult(resp)
	if parseErr != nil {
		m.logAudit("send_image", to, "error", parseErr)
		return nil, parseErr
	}
	m.logAudit("send_image", to, "success", nil)
	return result, nil
}

func (m *DaemonMessenger) SendFile(ctx context.Context, to, filePath string) (*SendResult, error) {
	resp, err := m.client.Call("send.file", map[string]string{
		"to":   to,
		"file": filePath,
	})
	if err != nil {
		m.logAudit("send_file", to, "error", err)
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	result, parseErr := parseDaemonResult(resp)
	if parseErr != nil {
		m.logAudit("send_file", to, "error", parseErr)
		return nil, parseErr
	}
	m.logAudit("send_file", to, "success", nil)
	return result, nil
}

func (m *DaemonMessenger) Close() error { return nil }

func parseDaemonResult(resp *daemon.RPCResponse) (*SendResult, error) {
	if resp.Error != nil {
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  resp.Error.Message,
			Recovery: "Check daemon logs with 'gowa daemon logs'",
		}
	}

	data, err := json.Marshal(resp.Result)
	if err != nil {
		return nil, fmt.Errorf("parsing daemon response: %w", err)
	}

	var result SendResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing send result: %w", err)
	}
	return &result, nil
}

// RESTMessenger wraps the existing SendService for REST API mode.
type RESTMessenger struct {
	svc *SendService
}

// NewRESTMessenger creates a messenger that uses the GOWA REST API.
func NewRESTMessenger(c *client.Client) *RESTMessenger {
	return &RESTMessenger{svc: NewSendService(c)}
}

func (m *RESTMessenger) SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error) {
	return m.svc.Text(to, message, replyTo)
}

func (m *RESTMessenger) SendImage(ctx context.Context, to, filePath, caption string) (*SendResult, error) {
	return m.svc.Image(to, filePath, caption)
}

func (m *RESTMessenger) SendFile(ctx context.Context, to, filePath string) (*SendResult, error) {
	return m.svc.File(to, filePath)
}

func (m *RESTMessenger) Close() error { return nil }
