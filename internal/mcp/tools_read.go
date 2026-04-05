package mcp

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
)

func registerReadTools(s *server.MCPServer, dc *daemon.Client) {
	// 1. gowa_list_chats
	s.AddTool(
		mcp.NewTool("gowa_list_chats",
			mcp.WithDescription("List recent WhatsApp chats with last message preview, unread count, and metadata"),
			mcp.WithNumber("limit", mcp.Description("Max chats to return (0 = all)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			limit := req.GetInt("limit", 25)
			data, err := callDaemon(dc, "chat.list", map[string]interface{}{"limit": limit})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 2. gowa_get_chat_messages
	s.AddTool(
		mcp.NewTool("gowa_get_chat_messages",
			mcp.WithDescription("Get messages from a specific chat by JID, with optional time range and search filters"),
			mcp.WithString("jid", mcp.Required(), mcp.Description("Chat JID (e.g. 5511999999999@s.whatsapp.net or 120363xxx@g.us)")),
			mcp.WithNumber("limit", mcp.Description("Max messages to return (default 50)")),
			mcp.WithNumber("before", mcp.Description("Unix timestamp — return messages before this time")),
			mcp.WithString("since", mcp.Description("RFC3339 timestamp — return messages after this time")),
			mcp.WithString("until", mcp.Description("RFC3339 timestamp — return messages before this time")),
			mcp.WithString("search", mcp.Description("Full-text search query within this chat")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			jid, err := req.RequireString("jid")
			if err != nil {
				return errResult(err), nil
			}
			params := map[string]interface{}{
				"jid":   jid,
				"limit": req.GetInt("limit", 50),
			}
			if v := req.GetInt("before", 0); v != 0 {
				params["before"] = v
			}
			if v := req.GetString("since", ""); v != "" {
				params["since"] = v
			}
			if v := req.GetString("until", ""); v != "" {
				params["until"] = v
			}
			if v := req.GetString("search", ""); v != "" {
				params["search"] = v
			}
			data, err := callDaemon(dc, "chat.messages", params)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 3. gowa_search_messages
	s.AddTool(
		mcp.NewTool("gowa_search_messages",
			mcp.WithDescription("Full-text search across all chats for messages matching a query"),
			mcp.WithString("query", mcp.Required(), mcp.Description("Search query string")),
			mcp.WithNumber("limit", mcp.Description("Max results to return (default 25)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			query, err := req.RequireString("query")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "chat.search", map[string]interface{}{
				"query": query,
				"limit": req.GetInt("limit", 25),
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 4. gowa_list_contacts
	s.AddTool(
		mcp.NewTool("gowa_list_contacts",
			mcp.WithDescription("List WhatsApp contacts with JID and push name"),
			mcp.WithNumber("limit", mcp.Description("Max contacts to return (0 = all)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			data, err := callDaemon(dc, "contact.list", map[string]interface{}{
				"limit": req.GetInt("limit", 0),
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 5. gowa_get_contact
	s.AddTool(
		mcp.NewTool("gowa_get_contact",
			mcp.WithDescription("Search for a specific contact by name or JID"),
			mcp.WithString("query", mcp.Required(), mcp.Description("Contact name or JID to search")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			query, err := req.RequireString("query")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "contact.search", map[string]interface{}{
				"query": query,
				"limit": 10,
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 6. gowa_list_groups
	s.AddTool(
		mcp.NewTool("gowa_list_groups",
			mcp.WithDescription("List all WhatsApp groups the user has joined, with participant count and last activity"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			data, err := callDaemon(dc, "group.list", nil)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 7. gowa_get_group_info
	s.AddTool(
		mcp.NewTool("gowa_get_group_info",
			mcp.WithDescription("Get detailed info about a WhatsApp group: name, description, participants, admins"),
			mcp.WithString("jid", mcp.Required(), mcp.Description("Group JID (e.g. 120363xxx@g.us)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			jid, err := req.RequireString("jid")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "group.info", map[string]interface{}{"jid": jid})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 8. gowa_get_device_status
	s.AddTool(
		mcp.NewTool("gowa_get_device_status",
			mcp.WithDescription("Get WhatsApp device connection status: connected, logged in, needs pairing"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			data, err := callDaemon(dc, "device.status", nil)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 9. gowa_get_rate_limit_status
	s.AddTool(
		mcp.NewTool("gowa_get_rate_limit_status",
			mcp.WithDescription("Get current rate limit counters: messages remaining per minute/hour/day, per-recipient limits"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			data, err := callDaemon(dc, "safety.rate-status", nil)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 10. gowa_get_context
	s.AddTool(
		mcp.NewTool("gowa_get_context",
			mcp.WithDescription("Get aggregated daemon state: connection, device, rate limits, chat/contact counts — optimized for LLM context windows"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			data, err := callDaemon(dc, "daemon.context", nil)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 11. gowa_check_number
	s.AddTool(
		mcp.NewTool("gowa_check_number",
			mcp.WithDescription("Check if a phone number is registered on WhatsApp and get its JID"),
			mcp.WithString("phone", mcp.Required(), mcp.Description("Phone number in E.164 format without + (e.g. 5511999999999)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			phone, err := req.RequireString("phone")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "check.number", map[string]interface{}{"phone": phone})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 12. gowa_get_privacy_level
	s.AddTool(
		mcp.NewTool("gowa_get_privacy_level",
			mcp.WithDescription("Get the privacy access level for a JID: full (read+write), read (read-only), or none (blocked)"),
			mcp.WithString("jid", mcp.Required(), mcp.Description("JID to check privacy level for")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			jid, err := req.RequireString("jid")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "privacy.check", map[string]interface{}{"jid": jid})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)
}
