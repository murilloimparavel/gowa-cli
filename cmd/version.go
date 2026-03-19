package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show CLI version",
	Example: `  gowa version
  gowa version --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		info := map[string]string{
			"cli_version": cliVersion,
			"commit":      cliCommit,
			"build_date":  cliDate,
		}

		f := runCtx.Formatter
		if f == nil {
			// version command skips PersistentPreRunE, so create a formatter
			jsonFlag, _ := cmd.Flags().GetBool("json")
			quietFlag, _ := cmd.Flags().GetBool("quiet")
			format := output.AutoDetect(jsonFlag, quietFlag)
			f = output.New(format, os.Stdout)
		}

		return f.FormatSingle(info)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
