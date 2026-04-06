package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/service"
	"github.com/murilloimparavel/gowa-cli/internal/whatsapp"
)

var (
	cliVersion = "dev"
	cliCommit  = "none"
	cliDate    = "unknown"
)

type RunContext struct {
	Config       *config.Config
	Formatter    output.Formatter
	Messenger    service.Messenger
	DaemonClient *daemon.Client
	Fields       []string // --fields comma-separated field selection
}

var runCtx = &RunContext{}

var rootCmd = &cobra.Command{
	Use:   "gowa",
	Short: "WhatsApp CLI powered by embedded whatsmeow",
	Long: `gowa is a command-line interface for WhatsApp with an embedded WhatsApp
connection (whatsmeow). It provides agent-friendly, scriptable commands for
sending messages, managing devices, and more.

Get started:
  gowa pair                                          # link your WhatsApp account
  gowa daemon start                                  # start background daemon
  gowa send text --to 5511999999999 "Hello from CLI" # send a message
  gowa logout                                        # disconnect and clean up`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "help" {
			return nil
		}

		// Auto-migrate legacy paths to account structure on first run
		_ = daemon.MigrateToAccountStructure()

		// Bypass daemon for commands that don't need it
		path := cmd.CommandPath()
		switch {
		case path == "gowa pair",
			path == "gowa logout",
			path == "gowa version",
			path == "gowa context",
			path == "gowa mcp",
			strings.HasPrefix(path, "gowa daemon"),
			strings.HasPrefix(path, "gowa completion"),
			strings.HasPrefix(path, "gowa privacy"),
			strings.HasPrefix(path, "gowa audit"),
			strings.HasPrefix(path, "gowa alias"),
			strings.HasPrefix(path, "gowa account"),
			path == "gowa doctor":
			jsonFlag, _ := cmd.Flags().GetBool("json")
			quietFlag, _ := cmd.Flags().GetBool("quiet")
			outputFlag, _ := cmd.Flags().GetString("output")
			format := output.AutoDetectWithOutput(jsonFlag, quietFlag, outputFlag)
			runCtx.Formatter = output.New(format, os.Stdout)
			if fieldsStr, _ := cmd.Flags().GetString("fields"); fieldsStr != "" {
				runCtx.Fields = parseFieldsFlag(fieldsStr)
				runCtx.Formatter = output.NewFilteringFormatter(runCtx.Formatter, runCtx.Fields)
			}

			// Read-only check for bypassed write commands (e.g., logout)
			if cmd.Annotations["gowa:write"] == "true" {
				readOnlyFlag, _ := cmd.Flags().GetBool("read-only")
				if readOnlyFlag {
					return &clierr.CLIError{
						Type:     "usage_error",
						Code:     2,
						Message:  fmt.Sprintf("Command '%s' is blocked in read-only mode", cmd.CommandPath()),
						Recovery: "Remove --read-only flag or set read_only: false in config",
					}
				}
				// Check config-based read-only (need to load config)
				cfg, cfgErr := config.New()
				if cfgErr == nil && cfg.ReadOnly() {
					return &clierr.CLIError{
						Type:     "usage_error",
						Code:     2,
						Message:  fmt.Sprintf("Command '%s' is blocked in read-only mode", cmd.CommandPath()),
						Recovery: "Remove --read-only flag or set read_only: false in config",
					}
				}
			}

			return nil
		}

		cfg, err := config.New()
		if err != nil {
			return err
		}

		if d, _ := cmd.Flags().GetString("device"); d != "" {
			cfg.Set("device_id", d)
		}

		// Read-only check: block write commands when read_only is active
		readOnly, _ := cmd.Flags().GetBool("read-only")
		if readOnly || cfg.ReadOnly() {
			if ann := cmd.Annotations["gowa:write"]; ann == "true" {
				return &clierr.CLIError{
					Type:     "usage_error",
					Code:     2,
					Message:  fmt.Sprintf("Command '%s' is blocked in read-only mode", cmd.CommandPath()),
					Recovery: "Remove --read-only flag or set read_only: false in config",
				}
			}
		}

		// Apply --no-color flag
		if noColor, _ := cmd.Flags().GetBool("no-color"); noColor {
			color.NoColor = true
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		outputFlag, _ := cmd.Flags().GetString("output")
		format := output.AutoDetectWithOutput(jsonFlag, quietFlag, outputFlag)
		f := output.New(format, os.Stdout)

		runCtx.Config = cfg
		runCtx.Formatter = f

		if fieldsStr, _ := cmd.Flags().GetString("fields"); fieldsStr != "" {
			runCtx.Fields = parseFieldsFlag(fieldsStr)
			runCtx.Formatter = output.NewFilteringFormatter(runCtx.Formatter, runCtx.Fields)
		}

		// Initialize alias resolver from config
		initAliasResolver(cfg)

		// Daemon-only mode: connect to running daemon
		account, _ := cmd.Flags().GetString("account")
		if account == "" && cfg != nil {
			account = cfg.DefaultAccount()
		}
		paths, pathErr := daemon.NewPathsForAccount(account)
		if pathErr != nil {
			return &clierr.CLIError{
				Type:     "general",
				Code:     1,
				Message:  "Cannot determine config paths",
				Recovery: "Check your home directory permissions",
				Original: pathErr,
			}
		}

		running, _ := daemon.IsRunning(paths.PID)
		if !running {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     1,
				Message:  "Daemon is not running",
				Recovery: "Start it with 'gowa daemon start'",
			}
		}

		dc, dcErr := daemon.NewClient(paths.Socket, paths.Token)
		if dcErr != nil {
			return &clierr.CLIError{
				Type:     "daemon_error",
				Code:     1,
				Message:  fmt.Sprintf("Cannot connect to daemon: %s", dcErr),
				Recovery: "Try 'gowa daemon stop && gowa daemon start'",
				Original: dcErr,
			}
		}

		// Apply --timeout flag to daemon client
		if timeoutStr, _ := cmd.Flags().GetString("timeout"); timeoutStr != "" {
			if d, err := time.ParseDuration(timeoutStr); err == nil {
				dc.Timeout = d
			}
		}

		runCtx.DaemonClient = dc
		runCtx.Messenger = service.NewDaemonMessenger(dc)

		return nil
	},
}

// isReadOnly returns true if the current invocation is in read-only mode
// (via --read-only flag or read_only config key).
func isReadOnly(cmd *cobra.Command) bool {
	flag, _ := cmd.Flags().GetBool("read-only")
	if flag {
		return true
	}
	return runCtx.Config != nil && runCtx.Config.ReadOnly()
}

// parseFieldsFlag splits a comma-separated fields string into a slice,
// trimming whitespace from each field name.
func parseFieldsFlag(s string) []string {
	parts := strings.Split(s, ",")
	var fields []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			fields = append(fields, p)
		}
	}
	return fields
}

func SetVersion(version, commit, date string) {
	cliVersion = version
	cliCommit = commit
	cliDate = date
}

func Execute() int {
	if err := rootCmd.Execute(); err != nil {
		jsonFlag, _ := rootCmd.PersistentFlags().GetBool("json")

		var cliErr *clierr.CLIError
		if errors.As(err, &cliErr) {
			if jsonFlag {
				writeJSONError(cliErr.Type, cliErr.Code, cliErr.Message, cliErr.Recovery)
			} else {
				fmt.Fprintln(os.Stderr, cliErr.Error())
			}
			return cliErr.ExitCode()
		}

		if jsonFlag {
			writeJSONError("general", 1, err.Error(), "")
		} else {
			fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		}
		return 1
	}
	return 0
}

func writeJSONError(errType string, code int, message, recovery string) {
	payload := map[string]interface{}{
		"error":   true,
		"type":    errType,
		"code":    code,
		"message": message,
	}
	if recovery != "" {
		payload["recovery"] = recovery
	}
	_ = json.NewEncoder(os.Stderr).Encode(payload)
}

// resolveAccountPaths returns daemon paths for the current --account flag or default.
func resolveAccountPaths(cmd *cobra.Command) (*daemon.Paths, error) {
	account, _ := cmd.Flags().GetString("account")
	if account == "" {
		cfg, err := config.New()
		if err == nil && cfg != nil {
			account = cfg.DefaultAccount()
		}
	}
	return daemon.NewPathsForAccount(account)
}

// initAliasResolver sets up the alias resolver from config aliases.
// Aliases resolve before privacy constraint checks in parseJID.
func initAliasResolver(cfg *config.Config) {
	aliases := cfg.Aliases()
	if len(aliases) == 0 {
		return
	}
	// Build lowercase lookup for case-insensitive alias matching
	lookup := make(map[string]string, len(aliases))
	for name, jid := range aliases {
		lookup[strings.ToLower(name)] = jid
	}
	whatsapp.SetAliasResolver(func(input string) (string, bool) {
		if jid, ok := lookup[strings.ToLower(input)]; ok {
			return jid, true
		}
		return "", false
	})
}

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "Output in JSON format (alias for --output json)")
	rootCmd.PersistentFlags().Bool("quiet", false, "Minimal output (alias for --output quiet)")
	rootCmd.PersistentFlags().String("output", "", "Output format: table, json, quiet, jsonl, csv, tsv")
	rootCmd.PersistentFlags().String("fields", "", "Comma-separated list of fields to include in output")
	rootCmd.PersistentFlags().String("device", "", "Device JID override")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().String("timeout", "30s", "Request timeout (e.g., 10s, 1m)")
	rootCmd.PersistentFlags().Bool("read-only", false, "Block all write operations for this invocation")
	rootCmd.PersistentFlags().String("account", "", "Account name to use (default: from config or 'default')")
}
