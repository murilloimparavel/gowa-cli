package cmd

import (
	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
	"github.com/murilloimparavel/gowa-cli/internal/service"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Manage conversations",
	Long:  "List chats, retrieve message history.",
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

		svc := service.NewChatService(runCtx.Client)
		chats, err := svc.List(limit, search)
		if err != nil {
			return err
		}

		return runCtx.Formatter.Format(chats, []output.Column{
			{Name: "JID", Field: "jid"},
			{Name: "NAME", Field: "name"},
			{Name: "LAST MESSAGE", Field: "last_message"},
			{Name: "UNREAD", Field: "unread_count"},
		})
	},
}

var chatMessagesCmd = &cobra.Command{
	Use:   "messages <jid>",
	Short: "Get messages from a chat",
	Example: `  gowa chat messages 5511999999999
  gowa chat messages 5511999999999 --limit 50 --since 2024-01-01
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

		svc := service.NewChatService(runCtx.Client)
		messages, err := svc.Messages(jid, limit, since, until, search)
		if err != nil {
			return err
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

func init() {
	chatListCmd.Flags().Int("limit", 25, "Maximum number of chats")
	chatListCmd.Flags().String("search", "", "Search filter")

	chatMessagesCmd.Flags().Int("limit", 50, "Maximum number of messages")
	chatMessagesCmd.Flags().String("since", "", "Start date (RFC3339)")
	chatMessagesCmd.Flags().String("until", "", "End date (RFC3339)")
	chatMessagesCmd.Flags().String("search", "", "Search in message text")

	chatCmd.AddCommand(chatListCmd)
	chatCmd.AddCommand(chatMessagesCmd)
	rootCmd.AddCommand(chatCmd)

}
