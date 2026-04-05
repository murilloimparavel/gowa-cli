package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Synchronize data with WhatsApp servers",
	Long: `Request history sync and view sync status.
History sync triggers a reconnection to request historical messages
from WhatsApp servers. WhatsApp decides what data to send.`,
}

var syncHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "Request history sync from WhatsApp servers",
	Long: `Triggers a reconnection to request historical messages.
WhatsApp servers decide what data to send — there is no granular
control over date range or per-chat selection. The request is
idempotent and safe to repeat.

Note: --full requests a full history sync type. Without it,
a standard (recent) sync is requested.`,
	Example: `  gowa sync history
  gowa sync history --full`,
	RunE: func(cmd *cobra.Command, args []string) error {
		full, _ := cmd.Flags().GetBool("full")

		resp, err := runCtx.DaemonClient.Call("sync.history", map[string]interface{}{
			"full": full,
		})
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to request history sync: %s", err),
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
	},
}

var syncStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show sync status and message counts",
	Example: `  gowa sync status
  gowa sync status --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		resp, err := runCtx.DaemonClient.Call("sync.status", nil)
		if err != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     5,
				Message:  fmt.Sprintf("Failed to get sync status: %s", err),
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
		var stats []map[string]interface{}
		if err := json.Unmarshal(data, &stats); err != nil {
			// Try single object
			var single map[string]interface{}
			if err := json.Unmarshal(data, &single); err == nil {
				return runCtx.Formatter.FormatSingle(single)
			}
			return fmt.Errorf("parsing sync status: %w", err)
		}

		return runCtx.Formatter.Format(stats, []output.Column{
			{Name: "METRIC", Field: "metric"},
			{Name: "VALUE", Field: "value"},
		})
	},
}

func init() {
	syncHistoryCmd.Flags().Bool("full", false, "Request full history sync (more data, slower)")

	syncCmd.AddCommand(syncHistoryCmd)
	syncCmd.AddCommand(syncStatusCmd)
	rootCmd.AddCommand(syncCmd)
}
