package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/auth"
	"github.com/murilloimparavel/gowa-cli/internal/client"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/service"
)

var (
	cliVersion = "dev"
	cliCommit  = "none"
	cliDate    = "unknown"
)

type RunContext struct {
	Config    *config.Config
	Auth      *auth.Auth
	Client    *client.Client
	Formatter output.Formatter
	Messenger service.Messenger
}

var runCtx = &RunContext{}

var rootCmd = &cobra.Command{
	Use:   "gowa",
	Short: "WhatsApp CLI powered by GOWA REST API",
	Long: `gowa is a command-line interface for WhatsApp, powered by the GOWA REST API.
It provides agent-friendly commands for sending messages, managing devices,
groups, and more.

Get started:
  gowa auth login --url http://localhost:3000 --username admin --password secret
  gowa device list
  gowa send text --to 5511999999999 "Hello from CLI"`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "help" {
			return nil
		}

		// Commands that bypass REST API setup
		switch cmd.Name() {
		case "pair", "start", "stop", "status", "logs":
			jsonFlag, _ := cmd.Flags().GetBool("json")
			quietFlag, _ := cmd.Flags().GetBool("quiet")
			format := output.AutoDetect(jsonFlag, quietFlag)
			runCtx.Formatter = output.New(format, os.Stdout)
			return nil
		}

		if cmd.Name() == "version" {
			jsonFlag, _ := cmd.Flags().GetBool("json")
			quietFlag, _ := cmd.Flags().GetBool("quiet")
			format := output.AutoDetect(jsonFlag, quietFlag)
			runCtx.Formatter = output.New(format, os.Stdout)
			return nil
		}

		cfg, err := config.New()
		if err != nil {
			return err
		}

		if u, _ := cmd.Flags().GetString("api-url"); u != "" {
			cfg.Set("api_url", u)
		}
		if d, _ := cmd.Flags().GetString("device"); d != "" {
			cfg.Set("device_id", d)
		}

		a := auth.New(cfg)

		var timeout time.Duration
		if t, _ := cmd.Flags().GetString("timeout"); t != "" {
			var err error
			timeout, err = time.ParseDuration(t)
			if err != nil {
				return fmt.Errorf("invalid --timeout value %q: %w", t, err)
			}
		}

		c := client.New(cfg, a, timeout)

		jsonFlag, _ := cmd.Flags().GetBool("json")
		quietFlag, _ := cmd.Flags().GetBool("quiet")
		format := output.AutoDetect(jsonFlag, quietFlag)
		f := output.New(format, os.Stdout)

		runCtx.Config = cfg
		runCtx.Auth = a
		runCtx.Client = c
		runCtx.Formatter = f

		// Auto-detect messenger mode:
		// 1. If --api-url is explicitly set → REST mode
		// 2. If daemon is running → Daemon mode
		// 3. Otherwise → REST mode (default, backward compat)
		apiURL, _ := cmd.Flags().GetString("api-url")
		if apiURL != "" {
			runCtx.Messenger = service.NewRESTMessenger(c)
		} else if paths, pathErr := daemon.NewPaths(); pathErr == nil {
			if running, _ := daemon.IsRunning(paths.PID); running {
				if dc, dcErr := daemon.NewClient(paths.Socket, paths.Token); dcErr == nil {
					runCtx.Messenger = service.NewDaemonMessenger(dc)
				} else {
					runCtx.Messenger = service.NewRESTMessenger(c)
				}
			} else {
				runCtx.Messenger = service.NewRESTMessenger(c)
			}
		} else {
			runCtx.Messenger = service.NewRESTMessenger(c)
		}

		return nil
	},
}

func SetVersion(version, commit, date string) {
	cliVersion = version
	cliCommit = commit
	cliDate = date
}

func Execute() int {
	if err := rootCmd.Execute(); err != nil {
		jsonFlag, _ := rootCmd.PersistentFlags().GetBool("json")

		var cliErr *client.CLIError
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

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "Output in JSON format")
	rootCmd.PersistentFlags().Bool("quiet", false, "Minimal output (bare values)")
	rootCmd.PersistentFlags().String("device", "", "Device JID override")
	rootCmd.PersistentFlags().String("api-url", "", "GOWA server URL override")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().Bool("accept-risk", false, "Accept risks of using unofficial WhatsApp API")
	rootCmd.PersistentFlags().String("timeout", "30s", "HTTP request timeout (e.g., 10s, 1m)")
}
