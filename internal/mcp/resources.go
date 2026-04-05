package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
)

func registerResources(s *server.MCPServer, dc *daemon.Client) {
	// 1. gowa://status — daemon + device status
	s.AddResource(
		mcp.NewResource("gowa://status", "Daemon and device connection status"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "daemon.status", nil)
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 2. gowa://chats — recent chats
	s.AddResource(
		mcp.NewResource("gowa://chats", "Recent WhatsApp chats"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "chat.list", map[string]interface{}{"limit": 25})
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 3. gowa://contacts — contact list
	s.AddResource(
		mcp.NewResource("gowa://contacts", "WhatsApp contacts"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "contact.list", map[string]interface{}{"limit": 0})
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 4. gowa://groups — group list
	s.AddResource(
		mcp.NewResource("gowa://groups", "WhatsApp groups"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "group.list", nil)
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 5. gowa://rate-limits — rate limit counters
	s.AddResource(
		mcp.NewResource("gowa://rate-limits", "Current rate limit counters"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "safety.rate-status", nil)
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 6. gowa://context — aggregated state dump
	s.AddResource(
		mcp.NewResource("gowa://context", "Aggregated daemon state for LLM context"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "daemon.context", nil)
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)

	// 7. gowa://unread — unread chats
	s.AddResource(
		mcp.NewResource("gowa://unread", "Chats with unread messages"),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			data, err := callDaemon(dc, "chat.unread", nil)
			if err != nil {
				return nil, err
			}
			return toResourceJSON(req.Params.URI, data)
		},
	)
}

// toResourceJSON serializes data to JSON and wraps it in MCP resource contents.
func toResourceJSON(uri string, data interface{}) ([]mcp.ResourceContents, error) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling resource data: %w", err)
	}
	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      uri,
			MIMEType: "application/json",
			Text:     string(b),
		},
	}, nil
}
