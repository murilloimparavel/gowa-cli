package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/output"
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage WhatsApp accounts",
	Long: `Manage multiple WhatsApp accounts with isolated data directories.
Each account has its own session, message database, and configuration.
Use --account <name> on any command to specify which account to use.`,
}

var accountAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Create a new account profile",
	Long: `Create a new account profile with isolated data directory.
After adding, pair the account with: gowa pair --account <name>`,
	Example: `  gowa account add work
  gowa account add personal`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		paths, err := daemon.NewPathsForAccount(name)
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to resolve paths: %s", err),
				Recovery: "Check home directory permissions",
				Original: err,
			}
		}

		// Check if account already exists
		if _, err := os.Stat(paths.ConfigDir); err == nil {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  fmt.Sprintf("Account '%s' already exists", name),
				Recovery: "Use a different name or 'gowa account remove' first",
			}
		}

		// Create account directory
		if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to create account directory: %s", err),
				Recovery: "Check filesystem permissions",
				Original: err,
			}
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"name":   name,
			"path":   paths.ConfigDir,
			"status": "created",
			"next":   fmt.Sprintf("gowa pair --account %s", name),
		})
	},
}

var accountListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all accounts",
	Example: `  gowa account list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		accounts, err := daemon.ListAccounts()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to list accounts: %s", err),
				Recovery: "Check config directory permissions",
				Original: err,
			}
		}

		// Get default account from config
		cfg, _ := config.New()
		defaultAccount := "default"
		if cfg != nil {
			if da := cfg.DefaultAccount(); da != "" {
				defaultAccount = da
			}
		}

		var data []map[string]interface{}
		for _, name := range accounts {
			paths, _ := daemon.NewPathsForAccount(name)
			paired := false
			if paths != nil {
				if _, err := os.Stat(paths.SessionDB); err == nil {
					paired = true
				}
			}
			running := false
			if paths != nil {
				running, _ = daemon.IsRunning(paths.PID)
			}

			data = append(data, map[string]interface{}{
				"name":    name,
				"default": name == defaultAccount,
				"paired":  paired,
				"running": running,
			})
		}

		if len(data) == 0 {
			data = []map[string]interface{}{}
		}

		return runCtx.Formatter.Format(data, []output.Column{
			{Name: "NAME", Field: "name"},
			{Name: "DEFAULT", Field: "default"},
			{Name: "PAIRED", Field: "paired"},
			{Name: "RUNNING", Field: "running"},
		})
	},
}

var accountUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Set default account",
	Example: `  gowa account use work`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Verify account exists
		paths, err := daemon.NewPathsForAccount(name)
		if err != nil {
			return err
		}
		if _, err := os.Stat(paths.ConfigDir); os.IsNotExist(err) {
			return &clierr.CLIError{
				Type:     "not_found",
				Code:     3,
				Message:  fmt.Sprintf("Account '%s' not found", name),
				Recovery: "Use 'gowa account list' to see available accounts",
			}
		}

		cfg, err := config.New()
		if err != nil {
			return err
		}
		cfg.Set("default_account", name)
		if err := cfg.Save(); err != nil {
			return err
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"name":   name,
			"status": "set_as_default",
		})
	},
}

var accountRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove an account and its data",
	Long: `Remove an account profile and all its data (session, messages, logs).
This is irreversible. The account must not be running.`,
	Example: `  gowa account remove work`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if name == "default" {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  "Cannot remove the default account",
				Recovery: "You can remove non-default accounts only",
			}
		}

		paths, err := daemon.NewPathsForAccount(name)
		if err != nil {
			return err
		}

		// Check if running
		if running, _ := daemon.IsRunning(paths.PID); running {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  fmt.Sprintf("Account '%s' daemon is running", name),
				Recovery: fmt.Sprintf("Stop it first: gowa daemon stop --account %s", name),
			}
		}

		// Remove account directory
		if err := os.RemoveAll(paths.ConfigDir); err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to remove account: %s", err),
				Recovery: "Check filesystem permissions",
				Original: err,
			}
		}

		// Clear default if this was the default
		cfg, _ := config.New()
		if cfg != nil && cfg.DefaultAccount() == name {
			cfg.Set("default_account", "default")
			_ = cfg.Save()
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"name":   name,
			"status": "removed",
		})
	},
}

func init() {
	accountCmd.AddCommand(accountAddCmd)
	accountCmd.AddCommand(accountListCmd)
	accountCmd.AddCommand(accountUseCmd)
	accountCmd.AddCommand(accountRemoveCmd)
	rootCmd.AddCommand(accountCmd)
}

