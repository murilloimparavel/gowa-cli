package mcp

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
)

func registerGroupTools(s *server.MCPServer, dc *daemon.Client) {
	// 1. gowa_create_group
	s.AddTool(
		mcp.NewTool("gowa_create_group",
			mcp.WithDescription("Create a new WhatsApp group. Subject to group rate limits (5/hour, 20/day). Blocked in read-only mode."),
			mcp.WithString("name", mcp.Required(), mcp.Description("Group name (1-25 characters)")),
			mcp.WithArray("participants", mcp.Description("Phone numbers to add as initial members (E.164 without +)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			name, err := req.RequireString("name")
			if err != nil {
				return errResult(err), nil
			}

			params := map[string]interface{}{
				"name": name,
			}

			// Extract participants array if provided
			if args, ok := req.Params.Arguments.(map[string]interface{}); ok {
				if p, ok := args["participants"]; ok {
					params["participants"] = p
				}
			}

			data, err := callDaemon(dc, "group.create", params)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 2. gowa_leave_group
	s.AddTool(
		mcp.NewTool("gowa_leave_group",
			mcp.WithDescription("Leave a WhatsApp group. Irreversible — you will need a new invite to rejoin. Blocked in read-only mode."),
			mcp.WithString("jid", mcp.Required(), mcp.Description("Group JID (e.g. 120363xxx@g.us)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			jid, err := req.RequireString("jid")
			if err != nil {
				return errResult(err), nil
			}

			data, err := callDaemon(dc, "group.leave", map[string]interface{}{"jid": jid})
			if err != nil {
				return errResult(err), nil
			}
			if data == nil {
				data = map[string]string{"status": "left", "jid": jid}
			}
			return jsonResult(data)
		},
	)

	// 3. gowa_get_invite_link
	s.AddTool(
		mcp.NewTool("gowa_get_invite_link",
			mcp.WithDescription("Get the invite link for a WhatsApp group. Optionally reset (revoke + regenerate) the link (admin only)."),
			mcp.WithString("jid", mcp.Required(), mcp.Description("Group JID (e.g. 120363xxx@g.us)")),
			mcp.WithBoolean("reset", mcp.Description("Revoke current link and generate new one (admin only)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			jid, err := req.RequireString("jid")
			if err != nil {
				return errResult(err), nil
			}

			reset := req.GetBool("reset", false)
			if reset {
				if err := checkReadOnly(); err != nil {
					return errResult(err), nil
				}
			}

			data, err := callDaemon(dc, "group.inviteLink", map[string]interface{}{
				"jid":   jid,
				"reset": reset,
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 4. gowa_join_group
	s.AddTool(
		mcp.NewTool("gowa_join_group",
			mcp.WithDescription("Join a WhatsApp group via invite link or code. Subject to group rate limits (5/hour, 20/day). Blocked in read-only mode."),
			mcp.WithString("code", mcp.Required(), mcp.Description("Invite code (the part after https://chat.whatsapp.com/)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			code, err := req.RequireString("code")
			if err != nil {
				return errResult(err), nil
			}

			data, err := callDaemon(dc, "group.join", map[string]interface{}{"code": code})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)
}
