package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var aliasCmd = &cobra.Command{
	Use:   "alias",
	Short: "Manage JID aliases (named shortcuts)",
	Long: `Create, list, and remove named aliases for WhatsApp JIDs.
Aliases can be used in place of JIDs in any command.

Example: gowa alias set mom 5511999999999
Then:    gowa send text --to mom "Hello!"`,
}

var aliasSetCmd = &cobra.Command{
	Use:   "set <name> <jid>",
	Short: "Create or update an alias",
	Example: `  gowa alias set mom 5511999999999
  gowa alias set team 120363012345678901@g.us
  gowa alias set news newsletter-id@newsletter`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		jid := args[1]

		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file permissions",
				Original: err,
			}
		}

		cfg.SetAlias(name, jid)
		if err := cfg.Save(); err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to save config: %s", err),
				Recovery: "Check config file permissions",
				Original: err,
			}
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"name":   name,
			"jid":    jid,
			"status": "saved",
		})
	},
}

var aliasListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all aliases",
	Example: `  gowa alias list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file permissions",
				Original: err,
			}
		}

		aliases := cfg.Aliases()
		if len(aliases) == 0 {
			return runCtx.Formatter.Format([]map[string]interface{}{}, []output.Column{
				{Name: "NAME", Field: "name"},
				{Name: "JID", Field: "jid"},
			})
		}

		// Sort by name for consistent output
		names := make([]string, 0, len(aliases))
		for name := range aliases {
			names = append(names, name)
		}
		sort.Strings(names)

		data := make([]map[string]interface{}, len(names))
		for i, name := range names {
			data[i] = map[string]interface{}{
				"name": name,
				"jid":  aliases[name],
			}
		}

		return runCtx.Formatter.Format(data, []output.Column{
			{Name: "NAME", Field: "name"},
			{Name: "JID", Field: "jid"},
		})
	},
}

var aliasRemoveCmd = &cobra.Command{
	Use:     "remove <name>",
	Short:   "Remove an alias",
	Example: `  gowa alias remove mom`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file permissions",
				Original: err,
			}
		}

		if !cfg.RemoveAlias(name) {
			return &clierr.CLIError{
				Type:     "not_found",
				Code:     3,
				Message:  fmt.Sprintf("Alias '%s' not found", name),
				Recovery: "Use 'gowa alias list' to see available aliases",
			}
		}

		if err := cfg.Save(); err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to save config: %s", err),
				Recovery: "Check config file permissions",
				Original: err,
			}
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"name":   name,
			"status": "removed",
		})
	},
}

func init() {
	aliasCmd.AddCommand(aliasSetCmd)
	aliasCmd.AddCommand(aliasListCmd)
	aliasCmd.AddCommand(aliasRemoveCmd)
	rootCmd.AddCommand(aliasCmd)
}
