package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/privacy"
)

var privacyCmd = &cobra.Command{
	Use:   "privacy",
	Short: "Manage per-JID privacy constraints",
	Long: `View and manage per-JID privacy constraints that control read/write access.

Levels:
  full  — no restrictions (default)
  read  — listing/reading allowed, sending blocked
  none  — excluded from all operations`,
}

var privacyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List current privacy constraints",
	Example: `  gowa privacy list
  gowa privacy list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file at ~/.config/gowa/config.yaml",
				Original: err,
			}
		}

		constraints := cfg.PrivacyConstraints()

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, cmd.OutOrStdout())

		if len(constraints) == 0 {
			return f.FormatSingle(map[string]interface{}{
				"default":     cfg.PrivacyDefault(),
				"constraints": []privacy.Constraint{},
				"count":       0,
			})
		}

		rows := make([]map[string]interface{}, 0, len(constraints)+1)
		// Show default as first row
		rows = append(rows, map[string]interface{}{
			"pattern": "*  (default)",
			"level":   cfg.PrivacyDefault(),
		})
		for _, c := range constraints {
			rows = append(rows, map[string]interface{}{
				"pattern": c.Pattern,
				"level":   c.Level,
			})
		}

		return f.Format(rows, []output.Column{
			{Name: "PATTERN", Field: "pattern"},
			{Name: "LEVEL", Field: "level"},
		})
	},
}

var privacySetCmd = &cobra.Command{
	Use:   "set <jid-pattern> <level>",
	Short: "Set privacy constraint for a JID pattern",
	Example: `  gowa privacy set "*@g.us" read
  gowa privacy set "5511999999999@s.whatsapp.net" none
  gowa privacy set "5511*" read`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		pattern := args[0]
		levelStr := args[1]

		lvl, ok := privacy.ParseLevel(levelStr)
		if !ok {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  fmt.Sprintf("Invalid privacy level: %s", levelStr),
				Recovery: "Valid levels: full, read, none",
			}
		}

		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file at ~/.config/gowa/config.yaml",
				Original: err,
			}
		}

		// If pattern is "*", set the default level instead
		if pattern == "*" {
			cfg.SetValue("privacy.default", string(lvl))
		} else {
			constraints := cfg.PrivacyConstraints()

			// Update existing or append
			found := false
			for i, c := range constraints {
				if c.Pattern == pattern {
					constraints[i].Level = string(lvl)
					found = true
					break
				}
			}
			if !found {
				constraints = append(constraints, privacy.Constraint{
					Pattern: pattern,
					Level:   string(lvl),
				})
			}

			cfg.SetValue("privacy.constraints", constraints)
		}

		if err := cfg.Save(); err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to save config: %s", err),
				Recovery: "Check file permissions on ~/.config/gowa/config.yaml",
				Original: err,
			}
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, cmd.OutOrStdout())

		return f.FormatSingle(map[string]interface{}{
			"status":  "saved",
			"pattern": pattern,
			"level":   string(lvl),
		})
	},
}

var privacyCheckCmd = &cobra.Command{
	Use:   "check <jid>",
	Short: "Check effective privacy level for a JID",
	Example: `  gowa privacy check 5511999999999@s.whatsapp.net
  gowa privacy check 120363012345678901@g.us --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jid := args[0]

		cfg, err := config.New()
		if err != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  fmt.Sprintf("Failed to load config: %s", err),
				Recovery: "Check config file at ~/.config/gowa/config.yaml",
				Original: err,
			}
		}

		engine := cfg.PrivacyEngine()
		level := engine.Resolve(jid)

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, cmd.OutOrStdout())

		return f.FormatSingle(map[string]interface{}{
			"jid":         jid,
			"level":       string(level),
			"allow_read":  engine.AllowRead(jid),
			"allow_write": engine.AllowWrite(jid),
		})
	},
}

func init() {
	privacyCmd.AddCommand(privacyListCmd)
	privacyCmd.AddCommand(privacySetCmd)
	privacyCmd.AddCommand(privacyCheckCmd)
	rootCmd.AddCommand(privacyCmd)
}
