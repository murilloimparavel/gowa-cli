package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var channelCmd = &cobra.Command{
	Use:   "channel",
	Short: "Manage WhatsApp channels (newsletters)",
	Long: `List, read, subscribe, and unsubscribe from WhatsApp channels.
Channels are broadcast-only feeds identified by @newsletter JIDs.`,
}

var channelListCmd = &cobra.Command{
	Use:   "list",
	Short: "List subscribed channels",
	Example: `  gowa channel list
  gowa channel list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := runCtx.DaemonClient.Call("channel.list", nil)
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to list channels: %s", err),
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
		var channels []map[string]interface{}
		if err := json.Unmarshal(data, &channels); err != nil {
			return fmt.Errorf("parsing channel list: %w", err)
		}

		return runCtx.Formatter.Format(channels, []output.Column{
			{Name: "JID", Field: "jid"},
			{Name: "NAME", Field: "name"},
			{Name: "SUBSCRIBERS", Field: "subscriber_count"},
			{Name: "VERIFIED", Field: "verified"},
		})
	},
}

var channelMessagesCmd = &cobra.Command{
	Use:   "messages <jid>",
	Short: "Read messages from a channel",
	Example: `  gowa channel messages CHANNEL_JID
  gowa channel messages CHANNEL_JID --limit 20 --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]
		limit, _ := cmd.Flags().GetInt("limit")

		resp, err := runCtx.DaemonClient.Call("channel.messages", map[string]interface{}{
			"jid":   jid,
			"limit": limit,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to get channel messages: %s", err),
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
			return fmt.Errorf("parsing channel messages: %w", err)
		}

		return runCtx.Formatter.Format(messages, []output.Column{
			{Name: "SERVER_ID", Field: "server_id"},
			{Name: "TYPE", Field: "type"},
			{Name: "TEXT", Field: "text"},
			{Name: "VIEWS", Field: "views_count"},
			{Name: "TIMESTAMP", Field: "timestamp"},
		})
	},
}

var channelSubscribeCmd = &cobra.Command{
	Use:   "subscribe <invite-link>",
	Short: "Subscribe to a channel via invite link",
	Example: `  gowa channel subscribe https://whatsapp.com/channel/INVITE_CODE
  gowa channel subscribe INVITE_CODE`,
	Args:        cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		inviteLink := args[0]

		resp, err := runCtx.DaemonClient.Call("channel.subscribe", map[string]interface{}{
			"invite_link": inviteLink,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to subscribe to channel: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "whatsapp_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Verify the invite link is valid",
			}
		}

		data, _ := json.Marshal(resp.Result)
		var result map[string]interface{}
		if err := json.Unmarshal(data, &result); err != nil {
			return fmt.Errorf("parsing result: %w", err)
		}

		return runCtx.Formatter.FormatSingle(result)
	},
}

var channelUnsubscribeCmd = &cobra.Command{
	Use:   "unsubscribe <jid>",
	Short: "Unsubscribe from a channel",
	Example: `  gowa channel unsubscribe CHANNEL_JID@newsletter`,
	Args:        cobra.ExactArgs(1),
	Annotations: map[string]string{"gowa:write": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]

		resp, err := runCtx.DaemonClient.Call("channel.unsubscribe", map[string]interface{}{
			"jid": jid,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to unsubscribe from channel: %s", err),
				Recovery: "Check daemon status with 'gowa daemon status'",
				Original: err,
			}
		}
		if resp.Error != nil {
			return &clierr.CLIError{
				Type:     "whatsapp_error",
				Code:     5,
				Message:  resp.Error.Message,
				Recovery: "Check the channel JID is correct",
			}
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"jid":    jid,
			"status": "unsubscribed",
		})
	},
}

func init() {
	channelMessagesCmd.Flags().Int("limit", 25, "Maximum number of messages")

	channelCmd.AddCommand(channelListCmd)
	channelCmd.AddCommand(channelMessagesCmd)
	channelCmd.AddCommand(channelSubscribeCmd)
	channelCmd.AddCommand(channelUnsubscribeCmd)
	rootCmd.AddCommand(channelCmd)
}
