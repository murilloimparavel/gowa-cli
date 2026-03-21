package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/murilloimparavel/gowa-cli/internal/client"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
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
	client *daemon.Client
}

// NewDaemonMessenger creates a messenger that routes through the daemon.
func NewDaemonMessenger(dc *daemon.Client) *DaemonMessenger {
	return &DaemonMessenger{client: dc}
}

func (m *DaemonMessenger) SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error) {
	resp, err := m.client.Call("send.text", map[string]string{
		"to":       to,
		"message":  message,
		"reply_to": replyTo,
	})
	if err != nil {
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	return parseDaemonResult(resp)
}

func (m *DaemonMessenger) SendImage(ctx context.Context, to, filePath, caption string) (*SendResult, error) {
	resp, err := m.client.Call("send.image", map[string]string{
		"to":      to,
		"file":    filePath,
		"caption": caption,
	})
	if err != nil {
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	return parseDaemonResult(resp)
}

func (m *DaemonMessenger) SendFile(ctx context.Context, to, filePath string) (*SendResult, error) {
	resp, err := m.client.Call("send.file", map[string]string{
		"to":   to,
		"file": filePath,
	})
	if err != nil {
		return nil, &client.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  fmt.Sprintf("Daemon send failed: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	return parseDaemonResult(resp)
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
