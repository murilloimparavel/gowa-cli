package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Manage the audit log (export, purge, stats)",
	Long: `View and manage the send operation audit log.

The audit log records all send operations in JSONL format at ~/.config/gowa/audit.log.
Recipient JIDs are hashed by default for GDPR/LGPD compliance.`,
}

var auditExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export audit log entries",
	Example: `  gowa audit export --format jsonl
  gowa audit export --format csv > sends.csv
  gowa audit export --format json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")

		entries, err := safety.ReadAuditEntries(safety.DefaultAuditPath())
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to read audit log: %s", err),
				Recovery: "Check file permissions on ~/.config/gowa/audit.log",
				Original: err,
			}
		}

		if len(entries) == 0 {
			fmt.Fprintln(os.Stderr, "No audit entries found")
			return nil
		}

		switch strings.ToLower(format) {
		case "jsonl":
			enc := json.NewEncoder(os.Stdout)
			for _, e := range entries {
				enc.Encode(e)
			}
		case "json":
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(entries)
		case "csv":
			w := csv.NewWriter(os.Stdout)
			w.Write([]string{"timestamp", "operation", "recipient", "result", "error_message"})
			for _, e := range entries {
				w.Write([]string{e.Timestamp, e.Operation, e.Recipient, e.Result, e.ErrorMessage})
			}
			w.Flush()
		default:
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  fmt.Sprintf("Unknown format: %s", format),
				Recovery: "Valid formats: jsonl, json, csv",
			}
		}

		return nil
	},
}

var auditPurgeCmd = &cobra.Command{
	Use:   "purge",
	Short: "Delete audit entries before a date",
	Example: `  gowa audit purge --before 2026-01-01 --confirm
  gowa audit purge --before 2026-03-01 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		beforeStr, _ := cmd.Flags().GetString("before")
		confirm, _ := cmd.Flags().GetBool("confirm")

		if beforeStr == "" {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  "--before flag is required",
				Recovery: "Use --before YYYY-MM-DD to specify the cutoff date",
			}
		}

		if !confirm {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  "Purge requires --confirm flag (destructive operation)",
				Recovery: "Add --confirm to acknowledge deletion of audit entries",
			}
		}

		before, err := time.Parse(time.RFC3339, beforeStr+"T00:00:00Z")
		if err != nil {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  fmt.Sprintf("Invalid date: %s", beforeStr),
				Recovery: "Use YYYY-MM-DD format, e.g., 2026-01-01",
			}
		}

		removed, purgeErr := safety.PurgeAuditBefore(safety.DefaultAuditPath(), before)
		if purgeErr != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Purge failed: %s", purgeErr),
				Recovery: "Check file permissions on ~/.config/gowa/audit.log",
				Original: purgeErr,
			}
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, os.Stdout)

		return f.FormatSingle(map[string]interface{}{
			"status":  "purged",
			"removed": removed,
			"before":  beforeStr,
		})
	},
}

var auditStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show audit log statistics",
	Example: `  gowa audit stats
  gowa audit stats --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		entries, err := safety.ReadAuditEntries(safety.DefaultAuditPath())
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to read audit log: %s", err),
				Recovery: "Check file permissions on ~/.config/gowa/audit.log",
				Original: err,
			}
		}

		stats := safety.ComputeAuditStats(entries)

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, os.Stdout)

		return f.FormatSingle(stats)
	},
}

func init() {
	auditExportCmd.Flags().String("format", "jsonl", "Export format: jsonl, json, csv")

	auditPurgeCmd.Flags().String("before", "", "Delete entries before this date (YYYY-MM-DD)")
	auditPurgeCmd.Flags().Bool("confirm", false, "Confirm destructive purge operation")

	auditCmd.AddCommand(auditExportCmd)
	auditCmd.AddCommand(auditPurgeCmd)
	auditCmd.AddCommand(auditStatsCmd)
	rootCmd.AddCommand(auditCmd)
}
