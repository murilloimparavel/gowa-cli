package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/msgstore"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
	"github.com/spf13/cobra"
)

// Only return the fields an agent needs. Never expose raw protocol payloads.
func incoming(rows []msgstore.Message, jid string, after int64, seen map[string]bool) []map[string]any {
	var batch []map[string]any
	for i := len(rows) - 1; i >= 0; i-- {
		m := rows[i]
		if m.ChatJID != jid || m.ID == "" || m.IsFromMe || m.IsRevoked || m.Timestamp <= after || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		batch = append(batch, map[string]any{"id": m.ID, "chat_jid": m.ChatJID, "sender_jid": m.SenderJID, "timestamp": m.Timestamp, "type": m.Type, "text": m.Text})
	}
	return batch
}

func waitIncoming(ctx context.Context, jid string, after int64, snapshot bool, interval time.Duration, fetch func() ([]msgstore.Message, error)) ([]map[string]any, error) {
	seen := map[string]bool{}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := fetch()
		if err != nil {
			return nil, err
		}
		if len(rows) >= 101 {
			return nil, fmt.Errorf("too many messages in window; inspect chat messages before resuming")
		}
		batch := incoming(rows, jid, after, seen)
		if !snapshot && len(batch) > 0 {
			return batch, nil
		}
		snapshot = false
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func init() {
	c := &cobra.Command{Use: "wait <jid>", Short: "Wait for inbound messages from one exact chat without marking them read", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]
		if !strings.Contains(jid, "@") || safety.ValidatePhone(jid) != nil {
			return fmt.Errorf("use the exact JID from chat list, including its suffix")
		}
		duration, _ := cmd.Flags().GetDuration("wait")
		if duration <= 0 {
			return fmt.Errorf("--wait must be positive")
		}
		since, _ := cmd.Flags().GetString("since")
		start := time.Now().Add(-time.Second)
		if since != "" {
			parsed, err := time.Parse(time.RFC3339, since)
			if err != nil {
				return fmt.Errorf("invalid --since: %w", err)
			}
			start = parsed
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), duration)
		defer cancel()
		client := *runCtx.DaemonClient
		batch, err := waitIncoming(ctx, jid, start.Unix(), since == "", time.Second, func() ([]msgstore.Message, error) {
			deadline, _ := ctx.Deadline()
			client.Timeout = min(runCtx.DaemonClient.Timeout, time.Until(deadline))
			resp, err := client.Call("chat.messages", map[string]any{"jid": jid, "since": start.UTC().Format(time.RFC3339), "limit": 101})
			if err != nil {
				return nil, err
			}
			if resp.Error != nil {
				return nil, fmt.Errorf("%s", resp.Error.Message)
			}
			data, err := json.Marshal(resp.Result)
			if err != nil {
				return nil, err
			}
			var rows []msgstore.Message
			err = json.Unmarshal(data, &rows)
			return rows, err
		})
		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return &clierr.CLIError{Type: "wait_timeout", Code: 8, Message: "No new inbound message before deadline", Recovery: "Check history before retrying a wait. Do not resend."}
			}
			return &clierr.CLIError{Type: "daemon_error", Code: 5, Message: err.Error()}
		}
		return runCtx.Formatter.Format(batch, []output.Column{{Name: "ID", Field: "id"}, {Name: "TYPE", Field: "type"}, {Name: "TEXT", Field: "text"}})
	}}
	c.Flags().Duration("wait", 2*time.Minute, "Maximum wait for a new inbound batch")
	c.Flags().String("since", "", "Exclusive RFC3339 cursor (whole seconds); default ignores existing messages")
	chatCmd.AddCommand(c)
}
