package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Manage conversations",
	Long: `List chats and retrieve message history from your WhatsApp account.

Requires the daemon to be running (gowa daemon start). The daemon maintains
the WhatsApp connection in the background and serves chat data over local RPC.`,
}

var chatListCmd = &cobra.Command{
	Use:   "list",
	Short: "List chats",
	Example: `  gowa chat list
  gowa chat list --limit 20 --search "john"
  gowa chat list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, _ := cmd.Flags().GetInt("limit")
		search, _ := cmd.Flags().GetString("search")

		resp, err := runCtx.DaemonClient.Call("chat.list", map[string]interface{}{
			"limit":  limit,
			"search": search,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to list chats: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		// Parse result into slice of maps for formatter
		data, _ := json.Marshal(resp.Result)
		var chats []map[string]interface{}
		if err := json.Unmarshal(data, &chats); err != nil {
			return fmt.Errorf("parsing chat list: %w", err)
		}

		return runCtx.Formatter.Format(chats, []output.Column{
			{Name: "JID", Field: "jid"},
			{Name: "NAME", Field: "name"},
			{Name: "LAST MESSAGE", Field: "last_msg_preview"},
			{Name: "UNREAD", Field: "unread_count"},
			{Name: "ARCHIVED", Field: "archived"},
			{Name: "PINNED", Field: "pinned"},
			{Name: "MUTED", Field: "muted_until"},
		})
	},
}

var chatMessagesCmd = &cobra.Command{
	Use:   "messages <jid>",
	Short: "Get messages from a chat",
	Example: `  gowa chat messages 5511999999999
  gowa chat messages 5511999999999 --limit 50 --since 2024-01-15T00:00:00Z
  gowa chat messages GROUP_JID --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]
		limit, _ := cmd.Flags().GetInt("limit")
		since, _ := cmd.Flags().GetString("since")
		until, _ := cmd.Flags().GetString("until")
		search, _ := cmd.Flags().GetString("search")

		if since != "" {
			if err := safety.ValidateRFC3339(since, "since"); err != nil {
				return err
			}
		}
		if until != "" {
			if err := safety.ValidateRFC3339(until, "until"); err != nil {
				return err
			}
		}

		resp, err := runCtx.DaemonClient.Call("chat.messages", map[string]interface{}{
			"jid":    jid,
			"limit":  limit,
			"since":  since,
			"until":  until,
			"search": search,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to get messages: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var messages []map[string]interface{}
		if err := json.Unmarshal(data, &messages); err != nil {
			return fmt.Errorf("parsing messages: %w", err)
		}

		return runCtx.Formatter.Format(messages, []output.Column{
			{Name: "ID", Field: "id"},
			{Name: "FROM", Field: "from"},
			{Name: "TYPE", Field: "type"},
			{Name: "TEXT", Field: "text"},
			{Name: "STATUS", Field: "status"},
		})
	},
}

var chatUnreadCmd = &cobra.Command{
	Use:   "unread",
	Short: "List chats with unread messages",
	Example: `  gowa chat unread
  gowa chat unread --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := runCtx.DaemonClient.Call("chat.unread", nil)
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to list unread chats: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var chats []map[string]interface{}
		if err := json.Unmarshal(data, &chats); err != nil {
			return fmt.Errorf("parsing unread chats: %w", err)
		}

		return runCtx.Formatter.Format(chats, []output.Column{
			{Name: "JID", Field: "jid"},
			{Name: "NAME", Field: "name"},
			{Name: "LAST MESSAGE", Field: "last_msg_preview"},
			{Name: "UNREAD", Field: "unread_count"},
		})
	},
}

var chatReadCmd = &cobra.Command{
	Use:   "read <jid>",
	Short: "Mark a chat as read",
	Example: `  gowa chat read 5511999999999
  gowa chat read 5511999999999@s.whatsapp.net --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]

		resp, err := runCtx.DaemonClient.Call("chat.read", map[string]interface{}{
			"jid": jid,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to mark chat as read: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"jid":    jid,
			"status": "read",
		})
	},
}

var chatSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search messages across all chats",
	Example: `  gowa chat search "meeting"
  gowa chat search "invoice" --limit 10 --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		limit, _ := cmd.Flags().GetInt("limit")

		resp, err := runCtx.DaemonClient.Call("chat.search", map[string]interface{}{
			"query": query,
			"limit": limit,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to search messages: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var messages []map[string]interface{}
		if err := json.Unmarshal(data, &messages); err != nil {
			return fmt.Errorf("parsing search results: %w", err)
		}

		return runCtx.Formatter.Format(messages, []output.Column{
			{Name: "ID", Field: "id"},
			{Name: "CHAT", Field: "chat_jid"},
			{Name: "FROM", Field: "sender_jid"},
			{Name: "TEXT", Field: "text"},
			{Name: "TIME", Field: "timestamp"},
		})
	},
}

var chatArchiveCmd = &cobra.Command{
	Use:   "archive <jid>",
	Short: "Archive a chat",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.archive", args[0], map[string]interface{}{"archive": true})
	},
}

var chatUnarchiveCmd = &cobra.Command{
	Use:   "unarchive <jid>",
	Short: "Unarchive a chat",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.archive", args[0], map[string]interface{}{"archive": false})
	},
}

var chatPinCmd = &cobra.Command{
	Use:   "pin <jid>",
	Short: "Pin a chat",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.pin", args[0], map[string]interface{}{"pin": true})
	},
}

var chatUnpinCmd = &cobra.Command{
	Use:   "unpin <jid>",
	Short: "Unpin a chat",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.pin", args[0], map[string]interface{}{"pin": false})
	},
}

var chatMuteCmd = &cobra.Command{
	Use:   "mute <jid>",
	Short: "Mute a chat",
	Example: `  gowa chat mute 5511999999999 --duration 8h
  gowa chat mute GROUP_JID --duration 24h
  gowa chat mute 5511999999999  # mute forever`,
	Args: cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		duration, _ := cmd.Flags().GetString("duration")
		params := map[string]interface{}{"mute": true}
		if duration != "" {
			params["duration"] = duration
		}
		return chatStateAction("chat.mute", args[0], params)
	},
}

var chatUnmuteCmd = &cobra.Command{
	Use:   "unmute <jid>",
	Short: "Unmute a chat",
	Args:  cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.mute", args[0], map[string]interface{}{"mute": false})
	},
}

var chatMarkReadCmd = &cobra.Command{
	Use:   "mark-read <jid>",
	Short: "Mark a chat as read (syncs across devices)",
	Long: `Mark a chat as read on WhatsApp servers via app state mutation.
Unlike 'chat read' which only updates local state, 'mark-read' sends
read receipts and syncs the read status across all linked devices.`,
	Args: cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		return chatStateAction("chat.mark-read", args[0], nil)
	},
}

// chatStateAction is a helper for chat state mutation commands.
func chatStateAction(method, jid string, extraParams map[string]interface{}) error {
	params := map[string]interface{}{"jid": jid}
	for k, v := range extraParams {
		params[k] = v
	}

	resp, err := runCtx.DaemonClient.Call(method, params)
	if err != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     5,
			Message:  fmt.Sprintf("Failed to execute %s: %s", method, err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	if resp.Error != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     5,
			Message:  resp.Error.Message,
			Recovery: "Check daemon logs with 'gowa daemon logs'",
		}
	}

	data, _ := json.Marshal(resp.Result)
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("parsing result: %w", err)
	}

	return runCtx.Formatter.FormatSingle(result)
}

var chatExportCmd = &cobra.Command{
	Use:   "export <jid>",
	Short: "Export chat history in multiple formats",
	Long: `Export chat messages in chronological order with streaming pagination.
Supported formats: jsonl (default), json, csv, md (markdown).
Uses cursor-based pagination to avoid memory accumulation on large chats.`,
	Example: `  gowa chat export 5511999999999 --format jsonl
  gowa chat export GROUP_JID --format md --since 2026-01-01T00:00:00Z
  gowa chat export 5511999999999 --format csv --since 2026-03-01T00:00:00Z --until 2026-04-01T00:00:00Z`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]
		format, _ := cmd.Flags().GetString("format")
		since, _ := cmd.Flags().GetString("since")
		until, _ := cmd.Flags().GetString("until")

		if since != "" {
			if err := safety.ValidateRFC3339(since, "since"); err != nil {
				return err
			}
		}
		if until != "" {
			if err := safety.ValidateRFC3339(until, "until"); err != nil {
				return err
			}
		}

		return exportChat(os.Stdout, jid, format, since, until, true)
	},
}

var chatExportAllCmd = &cobra.Command{
	Use:   "export-all",
	Short: "Export all chats (respects privacy constraints)",
	Long: `Export all chat histories. Each chat is exported sequentially.
Privacy constraints are enforced — restricted chats are skipped.
Default format is jsonl for streaming-friendly output.`,
	Example: `  gowa chat export-all --format jsonl
  gowa chat export-all --format csv --since 2026-01-01T00:00:00Z`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		since, _ := cmd.Flags().GetString("since")
		until, _ := cmd.Flags().GetString("until")

		if since != "" {
			if err := safety.ValidateRFC3339(since, "since"); err != nil {
				return err
			}
		}
		if until != "" {
			if err := safety.ValidateRFC3339(until, "until"); err != nil {
				return err
			}
		}

		// Get all chats (privacy-filtered by daemon)
		resp, err := runCtx.DaemonClient.Call("chat.list", map[string]interface{}{
			"limit": 0,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to list chats: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var chats []map[string]interface{}
		if err := json.Unmarshal(data, &chats); err != nil {
			return fmt.Errorf("parsing chat list: %w", err)
		}

		w := os.Stdout
		for i, chat := range chats {
			chatJID, _ := chat["jid"].(string)
			if chatJID == "" {
				continue
			}

			// Separator between chats (except first)
			if i > 0 && format == "md" {
				fmt.Fprint(w, "\n---\n\n")
			}

			if err := exportChat(w, chatJID, format, since, until, format != "jsonl" && format != "csv"); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to export chat %s: %s\n", chatJID, err)
				continue
			}
		}

		return nil
	},
}

// exportChat exports a single chat's messages in the specified format using streaming pagination.
func exportChat(w io.Writer, jid, format, since, until string, includeHeader bool) error {
	const batchSize = 500

	// Get chat info for header
	var chatName string
	infoResp, err := runCtx.DaemonClient.Call("chat.export.info", map[string]interface{}{
		"jid": jid,
	})
	if err == nil && infoResp.Error == nil {
		infoData, _ := json.Marshal(infoResp.Result)
		var info map[string]interface{}
		if json.Unmarshal(infoData, &info) == nil {
			if name, ok := info["name"].(string); ok && name != "" {
				chatName = name
			}
		}
	}
	if chatName == "" {
		chatName = jid
	}

	// Get message count for metadata
	var totalCount int64
	countResp, err := runCtx.DaemonClient.Call("chat.export.count", map[string]interface{}{
		"jid":   jid,
		"since": since,
		"until": until,
	})
	if err == nil && countResp.Error == nil {
		countData, _ := json.Marshal(countResp.Result)
		var countInfo map[string]interface{}
		if json.Unmarshal(countData, &countInfo) == nil {
			if c, ok := countInfo["count"].(float64); ok {
				totalCount = int64(c)
			}
		}
	}

	if totalCount == 0 {
		if format == "md" && includeHeader {
			fmt.Fprintf(w, "# %s\n\n_No messages found._\n", chatName)
		}
		return nil
	}

	// Name resolver cache for markdown format
	nameCache := make(map[string]string)
	resolveName := func(senderJID string) string {
		if name, ok := nameCache[senderJID]; ok {
			return name
		}
		nameResp, err := runCtx.DaemonClient.Call("chat.export.resolve-name", map[string]interface{}{
			"jid": senderJID,
		})
		name := senderJID
		if err == nil && nameResp.Error == nil {
			nameData, _ := json.Marshal(nameResp.Result)
			var result map[string]string
			if json.Unmarshal(nameData, &result) == nil {
				if n, ok := result["name"]; ok && n != "" {
					name = n
				}
			}
		}
		nameCache[senderJID] = name
		return name
	}

	// Write header
	if includeHeader {
		switch format {
		case "md":
			fmt.Fprintf(w, "# %s\n\n", chatName)
			fmt.Fprintf(w, "> Exported: %s | Messages: %d", time.Now().Format(time.RFC3339), totalCount)
			if since != "" {
				fmt.Fprintf(w, " | Since: %s", since)
			}
			if until != "" {
				fmt.Fprintf(w, " | Until: %s", until)
			}
			fmt.Fprint(w, "\n\n")
		case "json":
			// JSON format: wrap in object with metadata + messages array
			fmt.Fprintf(w, `{"chat":"%s","name":"%s","exported":"%s","total_messages":%d,"messages":[`,
				jid, escapeJSON(chatName), time.Now().Format(time.RFC3339), totalCount)
		}
	}

	// CSV header
	csvColumns := []output.Column{
		{Name: "ID", Field: "id"},
		{Name: "CHAT_JID", Field: "chat_jid"},
		{Name: "SENDER_JID", Field: "sender_jid"},
		{Name: "TIMESTAMP", Field: "timestamp"},
		{Name: "TYPE", Field: "type"},
		{Name: "TEXT", Field: "text"},
		{Name: "IS_FROM_ME", Field: "is_from_me"},
	}

	if format == "csv" {
		headers := make([]string, len(csvColumns))
		for i, c := range csvColumns {
			headers[i] = c.Name
		}
		fmt.Fprintln(w, strings.Join(headers, ","))
	}

	// Streaming pagination loop
	var cursor int64
	var totalExported int
	firstJSON := true

	for {
		params := map[string]interface{}{
			"jid":   jid,
			"limit": batchSize,
			"after": cursor,
		}
		if since != "" && cursor == 0 {
			params["since"] = since
		}
		if until != "" {
			params["until"] = until
		}

		resp, err := runCtx.DaemonClient.Call("chat.export", params)
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to export messages: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check daemon logs with 'gowa daemon logs'",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var messages []map[string]interface{}
		if err := json.Unmarshal(data, &messages); err != nil {
			return fmt.Errorf("parsing export messages: %w", err)
		}

		if len(messages) == 0 {
			break
		}

		// Write batch in requested format
		for _, msg := range messages {
			switch format {
			case "jsonl":
				line, _ := json.Marshal(msg)
				fmt.Fprintln(w, string(line))

			case "json":
				if !firstJSON {
					fmt.Fprint(w, ",")
				}
				firstJSON = false
				line, _ := json.Marshal(msg)
				fmt.Fprint(w, string(line))

			case "csv":
				vals := make([]string, len(csvColumns))
				for i, col := range csvColumns {
					vals[i] = csvEscape(fmt.Sprintf("%v", valueOrEmpty(msg[col.Field])))
				}
				fmt.Fprintln(w, strings.Join(vals, ","))

			case "md":
				ts := int64(0)
				if v, ok := msg["timestamp"].(float64); ok {
					ts = int64(v)
				}
				timeStr := time.Unix(ts, 0).Format("2006-01-02 15:04")

				senderJID, _ := msg["sender_jid"].(string)
				senderName := resolveName(senderJID)
				if isMe, ok := msg["is_from_me"].(bool); ok && isMe {
					senderName = "Me"
				}

				text, _ := msg["text"].(string)
				msgType, _ := msg["type"].(string)

				if text == "" && msgType != "" && msgType != "text" {
					text = fmt.Sprintf("_%s_", msgType)
				}

				if isRevoked, ok := msg["is_revoked"].(bool); ok && isRevoked {
					text = "_message deleted_"
				}
				if isEdited, ok := msg["is_edited"].(bool); ok && isEdited {
					text = text + " _(edited)_"
				}

				fmt.Fprintf(w, "[%s] **%s**: %s\n", timeStr, senderName, text)
			}
		}

		totalExported += len(messages)

		// Update cursor to last message timestamp for next page
		if lastMsg := messages[len(messages)-1]; lastMsg != nil {
			if ts, ok := lastMsg["timestamp"].(float64); ok {
				cursor = int64(ts)
			}
		}

		// If we got fewer than batchSize, we've reached the end
		if len(messages) < batchSize {
			break
		}
	}

	// Close JSON array
	if format == "json" && includeHeader {
		fmt.Fprintln(w, "]}")
	}

	return nil
}

// escapeJSON escapes a string for inline JSON embedding.
func escapeJSON(s string) string {
	b, _ := json.Marshal(s)
	// Remove surrounding quotes
	if len(b) >= 2 {
		return string(b[1 : len(b)-1])
	}
	return s
}

// csvEscape wraps a value in quotes if it contains commas, quotes, or newlines.
func csvEscape(s string) string {
	if strings.ContainsAny(s, ",\"\n\r") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

// valueOrEmpty returns the value or empty string if nil.
func valueOrEmpty(v interface{}) interface{} {
	if v == nil {
		return ""
	}
	return v
}

func init() {
	chatListCmd.Flags().Int("limit", 25, "Maximum number of chats")
	chatListCmd.Flags().String("search", "", "Search filter")

	chatMessagesCmd.Flags().Int("limit", 50, "Maximum number of messages")
	chatMessagesCmd.Flags().String("since", "", "Start date (RFC3339)")
	chatMessagesCmd.Flags().String("until", "", "End date (RFC3339)")
	chatMessagesCmd.Flags().String("search", "", "Search in message text")

	chatSearchCmd.Flags().Int("limit", 50, "Maximum number of results")

	chatMuteCmd.Flags().String("duration", "", "Mute duration (e.g., 8h, 24h, 7d)")

	chatExportCmd.Flags().String("format", "jsonl", "Export format: jsonl, json, csv, md")
	chatExportCmd.Flags().String("since", "", "Start date (RFC3339)")
	chatExportCmd.Flags().String("until", "", "End date (RFC3339)")

	chatExportAllCmd.Flags().String("format", "jsonl", "Export format: jsonl, json, csv, md")
	chatExportAllCmd.Flags().String("since", "", "Start date (RFC3339)")
	chatExportAllCmd.Flags().String("until", "", "End date (RFC3339)")

	chatCmd.AddCommand(chatListCmd)
	chatCmd.AddCommand(chatMessagesCmd)
	chatCmd.AddCommand(chatUnreadCmd)
	chatCmd.AddCommand(chatReadCmd)
	chatCmd.AddCommand(chatSearchCmd)
	chatCmd.AddCommand(chatArchiveCmd)
	chatCmd.AddCommand(chatUnarchiveCmd)
	chatCmd.AddCommand(chatPinCmd)
	chatCmd.AddCommand(chatUnpinCmd)
	chatCmd.AddCommand(chatMuteCmd)
	chatCmd.AddCommand(chatUnmuteCmd)
	chatCmd.AddCommand(chatMarkReadCmd)
	chatCmd.AddCommand(chatExportCmd)
	chatCmd.AddCommand(chatExportAllCmd)
	rootCmd.AddCommand(chatCmd)
}
