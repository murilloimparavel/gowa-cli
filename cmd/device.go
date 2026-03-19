package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/client"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/service"
)

var deviceCmd = &cobra.Command{
	Use:   "device",
	Short: "Manage WhatsApp devices",
	Long:  "List, connect, and manage WhatsApp linked devices.",
}

var deviceListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all registered devices",
	Example: "  gowa device list\n  gowa device list --json",
	RunE: func(cmd *cobra.Command, args []string) error {
		svc := service.NewDeviceService(runCtx.Client)
		devices, err := svc.List()
		if err != nil {
			return err
		}

		return runCtx.Formatter.Format(devices, []output.Column{
			{Name: "ID", Field: "id"},
			{Name: "STATUS", Field: "status"},
			{Name: "PHONE", Field: "phone"},
			{Name: "NAME", Field: "name"},
		})
	},
}

var deviceStatusCmd = &cobra.Command{
	Use:   "status [device-id]",
	Short: "Check device connection status",
	Example: `  gowa device status
  gowa device status 628xxx@s.whatsapp.net`,
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID := runCtx.Config.DeviceID()
		if len(args) > 0 {
			deviceID = args[0]
		}
		if deviceID == "" {
			return fmt.Errorf("no device specified. Use 'gowa device use <id>' to set a default or pass device ID as argument")
		}

		svc := service.NewDeviceService(runCtx.Client)
		status, err := svc.Status(deviceID)
		if err != nil {
			return err
		}

		return runCtx.Formatter.FormatSingle(status)
	},
}

var deviceUseCmd = &cobra.Command{
	Use:   "use <device-id>",
	Short: "Set default device for all commands",
	Example: `  gowa device use 628xxx@s.whatsapp.net
  gowa device list  # find your device ID first`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deviceID := args[0]

		runCtx.Config.Set("device_id", deviceID)
		if err := runCtx.Config.Save(); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		return runCtx.Formatter.FormatSingle(map[string]string{
			"device_id": deviceID,
			"status":    "default_set",
		})
	},
}

var deviceLoginCmd = &cobra.Command{
	Use:   "login <device-id>",
	Short: "Login device via QR code",
	Example: `  gowa device login 628xxx
  gowa device login 628xxx --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		svc := service.NewDeviceService(runCtx.Client)
		result, err := svc.Login(args[0])
		if err != nil {
			return err
		}

		var data interface{}
		if err := json.Unmarshal(result, &data); err != nil {
			return &client.CLIError{
				Type:     "parse_error",
				Code:     1,
				Message:  "Failed to parse API response",
				Recovery: "This may indicate an API version mismatch",
				Original: err,
			}
		}
		return runCtx.Formatter.FormatSingle(data)
	},
}

func init() {
	deviceCmd.AddCommand(deviceListCmd)
	deviceCmd.AddCommand(deviceStatusCmd)
	deviceCmd.AddCommand(deviceUseCmd)
	deviceCmd.AddCommand(deviceLoginCmd)
	rootCmd.AddCommand(deviceCmd)
}
