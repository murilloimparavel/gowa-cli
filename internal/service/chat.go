package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/murilloimparavel/gowa-cli/internal/client"
)

// ChatService handles chat-related API operations.
type ChatService struct {
	client *client.Client
}

// NewChatService creates a ChatService backed by the given client.
func NewChatService(c *client.Client) *ChatService {
	return &ChatService{client: c}
}

// List returns chats, optionally filtered by limit and search term.
func (s *ChatService) List(limit int, search string) ([]map[string]interface{}, error) {
	params := url.Values{}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if search != "" {
		params.Set("search", search)
	}

	resp, err := s.client.Get("/chats", params)
	if err != nil {
		return nil, err
	}

	var chats []map[string]interface{}
	if err := json.Unmarshal(resp.Results, &chats); err != nil {
		return nil, fmt.Errorf("parsing chat list: %w", err)
	}
	return chats, nil
}

// Messages returns messages for the given JID, with optional filtering.
func (s *ChatService) Messages(jid string, limit int, since, until, search string) ([]map[string]interface{}, error) {
	params := url.Values{}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if since != "" {
		params.Set("since", since)
	}
	if until != "" {
		params.Set("until", until)
	}
	if search != "" {
		params.Set("search", search)
	}

	resp, err := s.client.Get("/chats/"+jid+"/messages", params)
	if err != nil {
		return nil, err
	}

	var messages []map[string]interface{}
	if err := json.Unmarshal(resp.Results, &messages); err != nil {
		return nil, fmt.Errorf("parsing messages: %w", err)
	}
	return messages, nil
}
