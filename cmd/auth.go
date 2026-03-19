package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/client"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication with GOWA server",
	Long:  "Login, check status, or logout from a GOWA server.",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with GOWA server",
	Example: `  gowa auth login --api-url http://localhost:3000 --username admin --password secret
  gowa auth login  # interactive mode (prompts for credentials)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		apiURL, _ := cmd.Flags().GetString("api-url")
		if apiURL == "" {
			// Fallback to deprecated --url flag for backward compatibility
			apiURL, _ = cmd.Flags().GetString("url")
		}
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")

		isTTY := isatty.IsTerminal(os.Stdin.Fd())

		if apiURL == "" && isTTY {
			apiURL = prompt("GOWA server URL", runCtx.Config.APIUrl())
		}
		if username == "" && isTTY {
			username = prompt("Username", "")
		}
		if password == "" && isTTY {
			password = prompt("Password", "")
		}

		if username == "" || password == "" {
			return fmt.Errorf("username and password are required. Use --username and --password flags")
		}

		if apiURL == "" {
			apiURL = runCtx.Config.APIUrl()
		}

		runCtx.Config.Set("api_url", apiURL)
		runCtx.Config.Set("username", username)
		runCtx.Config.Set("password", password)

		resp, err := runCtx.Client.Get("/devices", nil)
		if err != nil {
			return fmt.Errorf("connection test failed: %w", err)
		}

		var devices []interface{}
		if err := json.Unmarshal(resp.Results, &devices); err != nil {
			return &client.CLIError{
				Type:     "parse_error",
				Code:     1,
				Message:  "Failed to parse API response",
				Recovery: "This may indicate an API version mismatch",
				Original: err,
			}
		}

		if err := runCtx.Config.Save(); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		return runCtx.Formatter.FormatSingle(map[string]interface{}{
			"status":       "authenticated",
			"api_url":      apiURL,
			"device_count": len(devices),
			"config_path":  runCtx.Config.ConfigPath(),
		})
	},
}

var authStatusCmd = &cobra.Command{
	Use:     "status",
	Short:   "Show current authentication status",
	Example: "  gowa auth status",
	RunE: func(cmd *cobra.Command, args []string) error {
		connected := false
		deviceCount := 0

		if runCtx.Auth.IsAuthenticated() {
			resp, err := runCtx.Client.Get("/devices", nil)
			if err == nil {
				connected = true
				var devices []interface{}
				if err := json.Unmarshal(resp.Results, &devices); err != nil {
					return &client.CLIError{
						Type:     "parse_error",
						Code:     1,
						Message:  "Failed to parse API response",
						Recovery: "This may indicate an API version mismatch",
						Original: err,
					}
				}
				deviceCount = len(devices)
			}
		}

		info := map[string]interface{}{
			"api_url":        runCtx.Config.APIUrl(),
			"authenticated":  runCtx.Auth.IsAuthenticated(),
			"username":       runCtx.Config.Username(),
			"connected":      connected,
			"device_count":   deviceCount,
			"default_device": runCtx.Config.DeviceID(),
			"config_path":    runCtx.Config.ConfigPath(),
		}

		return runCtx.Formatter.FormatSingle(info)
	},
}

var authLogoutCmd = &cobra.Command{
	Use:     "logout",
	Short:   "Remove stored credentials",
	Example: "  gowa auth logout",
	RunE: func(cmd *cobra.Command, args []string) error {
		runCtx.Config.Set("username", "")
		runCtx.Config.Set("password", "")

		if err := runCtx.Config.Save(); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		return runCtx.Formatter.FormatSingle(map[string]string{"status": "logged_out"})
	},
}

func prompt(label, defaultVal string) string {
	if defaultVal != "" {
		fmt.Fprintf(os.Stderr, "%s [%s]: ", label, defaultVal)
	} else {
		fmt.Fprintf(os.Stderr, "%s: ", label)
	}

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return defaultVal
	}
	return input
}

func init() {
	authLoginCmd.Flags().String("api-url", "", "GOWA server URL")
	authLoginCmd.Flags().String("url", "", "GOWA server URL (deprecated: use --api-url)")
	_ = authLoginCmd.Flags().MarkDeprecated("url", "use --api-url instead")
	authLoginCmd.Flags().String("username", "", "Basic auth username")
	authLoginCmd.Flags().String("password", "", "Basic auth password")

	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authLogoutCmd)
	rootCmd.AddCommand(authCmd)

}
