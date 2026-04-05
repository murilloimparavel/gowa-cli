package mcp

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
)

// checkReadOnly returns an error if read-only mode is active.
func checkReadOnly() error {
	cfg, err := config.New()
	if err != nil {
		return nil // can't load config = not read-only
	}
	if cfg.ReadOnly() {
		return fmt.Errorf("write operation blocked: read-only mode is active. Disable with 'read_only: false' in config")
	}
	return nil
}

func registerWriteTools(s *server.MCPServer, dc *daemon.Client) {
	// 1. gowa_send_text
	s.AddTool(
		mcp.NewTool("gowa_send_text",
			mcp.WithDescription("Send a text message via WhatsApp. Respects rate limits, privacy constraints, and audit logging. Use dry_run to validate without sending."),
			mcp.WithString("to", mcp.Required(), mcp.Description("Recipient phone number (E.164 without +, e.g. 5511999999999) or JID")),
			mcp.WithString("message", mcp.Required(), mcp.Description("Text message to send")),
			mcp.WithString("reply_to", mcp.Description("Message ID to reply to (optional)")),
			mcp.WithBoolean("no_presence", mcp.Description("Skip typing indicator simulation")),
			mcp.WithBoolean("dry_run", mcp.Description("Validate inputs without sending")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			to, err := req.RequireString("to")
			if err != nil {
				return errResult(err), nil
			}
			message, err := req.RequireString("message")
			if err != nil {
				return errResult(err), nil
			}

			dryRun := req.GetBool("dry_run", false)
			if dryRun {
				return jsonResult(map[string]interface{}{
					"dry_run": true,
					"to":      to,
					"message": message,
					"status":  "validated",
				})
			}

			params := map[string]interface{}{
				"to":          to,
				"message":     message,
				"no_presence": req.GetBool("no_presence", false),
			}
			if replyTo := req.GetString("reply_to", ""); replyTo != "" {
				params["reply_to"] = replyTo
			}

			data, err := callDaemon(dc, "send.text", params)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 2. gowa_send_image
	s.AddTool(
		mcp.NewTool("gowa_send_image",
			mcp.WithDescription("Send an image with optional caption via WhatsApp. File must be accessible on the server filesystem."),
			mcp.WithString("to", mcp.Required(), mcp.Description("Recipient phone number (E.164 without +) or JID")),
			mcp.WithString("file", mcp.Required(), mcp.Description("Absolute path to image file on server")),
			mcp.WithString("caption", mcp.Description("Image caption (optional)")),
			mcp.WithBoolean("no_presence", mcp.Description("Skip typing indicator simulation")),
			mcp.WithBoolean("dry_run", mcp.Description("Validate inputs without sending")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			to, err := req.RequireString("to")
			if err != nil {
				return errResult(err), nil
			}
			file, err := req.RequireString("file")
			if err != nil {
				return errResult(err), nil
			}

			dryRun := req.GetBool("dry_run", false)
			if dryRun {
				return jsonResult(map[string]interface{}{
					"dry_run": true,
					"to":      to,
					"file":    file,
					"status":  "validated",
				})
			}

			params := map[string]interface{}{
				"to":          to,
				"file":        file,
				"caption":     req.GetString("caption", ""),
				"no_presence": req.GetBool("no_presence", false),
			}

			data, err := callDaemon(dc, "send.image", params)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 3. gowa_send_file
	s.AddTool(
		mcp.NewTool("gowa_send_file",
			mcp.WithDescription("Send a document/file via WhatsApp. File must be accessible on the server filesystem."),
			mcp.WithString("to", mcp.Required(), mcp.Description("Recipient phone number (E.164 without +) or JID")),
			mcp.WithString("file", mcp.Required(), mcp.Description("Absolute path to file on server")),
			mcp.WithBoolean("no_presence", mcp.Description("Skip typing indicator simulation")),
			mcp.WithBoolean("dry_run", mcp.Description("Validate inputs without sending")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}

			to, err := req.RequireString("to")
			if err != nil {
				return errResult(err), nil
			}
			file, err := req.RequireString("file")
			if err != nil {
				return errResult(err), nil
			}

			dryRun := req.GetBool("dry_run", false)
			if dryRun {
				return jsonResult(map[string]interface{}{
					"dry_run": true,
					"to":      to,
					"file":    file,
					"status":  "validated",
				})
			}

			params := map[string]interface{}{
				"to":          to,
				"file":        file,
				"no_presence": req.GetBool("no_presence", false),
			}

			data, err := callDaemon(dc, "send.file", params)
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// Phase B tools — enabled now that W3-4 and W3-5 are complete.

	// 4. gowa_send_reaction
	s.AddTool(
		mcp.NewTool("gowa_send_reaction",
			mcp.WithDescription("Send or remove a reaction on a message. Empty emoji removes the reaction. Counts towards rate limits."),
			mcp.WithString("chat_jid", mcp.Required(), mcp.Description("Chat JID where the message is")),
			mcp.WithString("message_id", mcp.Required(), mcp.Description("Message ID to react to")),
			mcp.WithString("emoji", mcp.Description("Emoji to react with (empty = remove reaction)")),
			mcp.WithString("sender_jid", mcp.Description("Original message sender JID (needed for groups)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}
			chatJID, err := req.RequireString("chat_jid")
			if err != nil {
				return errResult(err), nil
			}
			messageID, err := req.RequireString("message_id")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "send.reaction", map[string]interface{}{
				"chat_jid":   chatJID,
				"message_id": messageID,
				"emoji":      req.GetString("emoji", ""),
				"sender_jid": req.GetString("sender_jid", ""),
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 5. gowa_edit_message
	s.AddTool(
		mcp.NewTool("gowa_edit_message",
			mcp.WithDescription("Edit a previously sent message. Only works on own messages."),
			mcp.WithString("chat_jid", mcp.Required(), mcp.Description("Chat JID")),
			mcp.WithString("message_id", mcp.Required(), mcp.Description("Message ID to edit")),
			mcp.WithString("new_text", mcp.Required(), mcp.Description("New text for the message")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}
			chatJID, err := req.RequireString("chat_jid")
			if err != nil {
				return errResult(err), nil
			}
			messageID, err := req.RequireString("message_id")
			if err != nil {
				return errResult(err), nil
			}
			newText, err := req.RequireString("new_text")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "send.edit", map[string]interface{}{
				"chat_jid":   chatJID,
				"message_id": messageID,
				"new_text":   newText,
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)

	// 6. gowa_delete_message
	s.AddTool(
		mcp.NewTool("gowa_delete_message",
			mcp.WithDescription("Delete (revoke for everyone) a previously sent message. Only works on own messages."),
			mcp.WithString("chat_jid", mcp.Required(), mcp.Description("Chat JID")),
			mcp.WithString("message_id", mcp.Required(), mcp.Description("Message ID to delete")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := checkReadOnly(); err != nil {
				return errResult(err), nil
			}
			chatJID, err := req.RequireString("chat_jid")
			if err != nil {
				return errResult(err), nil
			}
			messageID, err := req.RequireString("message_id")
			if err != nil {
				return errResult(err), nil
			}
			data, err := callDaemon(dc, "send.delete", map[string]interface{}{
				"chat_jid":   chatJID,
				"message_id": messageID,
			})
			if err != nil {
				return errResult(err), nil
			}
			return jsonResult(data)
		},
	)
}
