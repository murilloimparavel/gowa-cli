package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/murilloimparavel/gowa-cli/internal/doctor"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Run health checks and diagnose issues",
	Long: `Run comprehensive health checks on your gowa installation.

Checks: config, daemon, session, state, audit, rate limits, privacy,
disk space, socket, and whatsmeow version.

Use --fix to attempt auto-repair for common issues.`,
	Example: `  gowa doctor
  gowa doctor --json
  gowa doctor --fix`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fix, _ := cmd.Flags().GetBool("fix")
		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")

		results := doctor.RunAll(fix)

		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, os.Stdout)

		if jsonFlag {
			return f.FormatSingle(map[string]interface{}{
				"checks":     results,
				"has_errors": doctor.HasFailures(results),
			})
		}

		// Human-friendly output
		green := color.New(color.FgGreen).SprintFunc()
		yellow := color.New(color.FgYellow).SprintFunc()
		red := color.New(color.FgRed).SprintFunc()

		for _, r := range results {
			var statusStr string
			switch r.Status {
			case doctor.StatusPass:
				statusStr = green("PASS")
			case doctor.StatusWarn:
				statusStr = yellow("WARN")
			case doctor.StatusFail:
				statusStr = red("FAIL")
			}
			fmt.Fprintf(os.Stdout, "  [%s] %-28s %s\n", statusStr, r.Name, r.Message)
			if r.Fix != "" && r.Status != doctor.StatusPass {
				fmt.Fprintf(os.Stdout, "         → %s\n", r.Fix)
			}
		}

		if doctor.HasFailures(results) {
			fmt.Fprintln(os.Stderr, "\nSome checks failed. Run with --fix to attempt auto-repair.")
			return &exitError{code: 1}
		}

		return nil
	},
}

// exitError is a simple error that carries an exit code without printing an error message.
type exitError struct {
	code int
}

func (e *exitError) Error() string { return "" }

func init() {
	doctorCmd.Flags().Bool("fix", false, "Attempt auto-repair for common issues")
	rootCmd.AddCommand(doctorCmd)
}
