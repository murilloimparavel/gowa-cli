package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/client"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

type SendResult struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}

type SendService struct {
	client    *client.Client
	auditPath string
}

func NewSendService(c *client.Client) *SendService {
	return &SendService{
		client:    c,
		auditPath: safety.DefaultAuditPath(),
	}
}

func (s *SendService) Text(phone, message string, replyID string) (*SendResult, error) {
	body := map[string]interface{}{
		"phone":   phone,
		"message": message,
	}
	if replyID != "" {
		body["reply_message_id"] = replyID
	}

	resp, err := s.client.Post("/send/message", body)

	entry := safety.AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_text",
		Recipient: phone,
	}
	if err != nil {
		entry.Result = "error"
		entry.ErrorMessage = err.Error()
		_ = safety.LogSendOperationTo(s.auditPath, entry)
		return nil, err
	}
	entry.Result = "success"
	_ = safety.LogSendOperationTo(s.auditPath, entry)

	var result SendResult
	if err := json.Unmarshal(resp.Results, &result); err != nil {
		return nil, fmt.Errorf("parsing send result: %w", err)
	}
	return &result, nil
}

func (s *SendService) Image(phone, filePath, caption string) (*SendResult, error) {
	fields := map[string]string{
		"phone": phone,
	}
	if caption != "" {
		fields["caption"] = caption
	}

	files := map[string]string{
		"image": filePath,
	}

	resp, err := s.client.PostMultipart("/send/image", fields, files)

	entry := safety.AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_image",
		Recipient: phone,
	}
	if err != nil {
		entry.Result = "error"
		entry.ErrorMessage = err.Error()
		_ = safety.LogSendOperationTo(s.auditPath, entry)
		return nil, err
	}
	entry.Result = "success"
	_ = safety.LogSendOperationTo(s.auditPath, entry)

	var result SendResult
	if err := json.Unmarshal(resp.Results, &result); err != nil {
		return nil, fmt.Errorf("parsing send result: %w", err)
	}
	return &result, nil
}

func (s *SendService) File(phone, filePath string) (*SendResult, error) {
	fields := map[string]string{
		"phone": phone,
	}

	files := map[string]string{
		"file": filePath,
	}

	resp, err := s.client.PostMultipart("/send/file", fields, files)

	entry := safety.AuditEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: "send_file",
		Recipient: phone,
	}
	if err != nil {
		entry.Result = "error"
		entry.ErrorMessage = err.Error()
		_ = safety.LogSendOperationTo(s.auditPath, entry)
		return nil, err
	}
	entry.Result = "success"
	_ = safety.LogSendOperationTo(s.auditPath, entry)

	var result SendResult
	if err := json.Unmarshal(resp.Results, &result); err != nil {
		return nil, fmt.Errorf("parsing send result: %w", err)
	}
	return &result, nil
}
