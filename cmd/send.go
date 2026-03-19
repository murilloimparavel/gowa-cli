package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/synkra/gowa-cli/internal/client"
	"github.com/synkra/gowa-cli/internal/safety"
	"github.com/synkra/gowa-cli/internal/service"
)

const riskWarning = `
WARNING: Unofficial WhatsApp API
This CLI uses an unofficial WhatsApp Web API. Using it may result in:
  - Temporary or permanent ban of your WhatsApp number
  - Loss of message history and contacts

Recommendations:
  - Use a disposable phone number (not your primary)
  - Consider the official WhatsApp Business API for production use

Risk acknowledged. This warning will not appear again.
`

func checkAcceptRisk(cmd *cobra.Command) error {
	// Already accepted in config — skip silently
	if runCtx.Config != nil && runCtx.Config.GetBool("risk_accepted") {
		return nil
	}

	// Flag --accept-risk passed — persist and show warning
	acceptRisk, _ := cmd.Flags().GetBool("accept-risk")
	if acceptRisk {
		if runCtx.Config != nil {
			runCtx.Config.SetValue("risk_accepted", true)
			_ = runCtx.Config.Save()
		}
		fmt.Fprint(os.Stderr, riskWarning)
		return nil
	}

	// Not accepted — return exit code 2
	return &client.CLIError{
		Type:     "usage_error",
		Code:     2,
		Message:  "Risk acknowledgment required for send operations",
		Recovery: "Run with --accept-risk to acknowledge risks, or add 'risk_accepted: true' to ~/.config/gowa/config.yaml",
	}
}

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send messages (text, media, files)",
	Long:  "Send text messages, images, and files via WhatsApp.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Cobra does NOT chain PersistentPreRunE — must call parent explicitly
		if rootCmd.PersistentPreRunE != nil {
			if err := rootCmd.PersistentPreRunE(cmd, args); err != nil {
				return err
			}
		}
		return checkAcceptRisk(cmd)
	},
}

var sendTextCmd = &cobra.Command{
	Use:   "text [message]",
	Short: "Send text message",
	Example: `  gowa send text --to 5511999999999 "Hello World"
  gowa send text --to 5511999999999 "Reply" --reply MSG_ID
  echo "piped message" | gowa send text --to 5511999999999`,
	RunE: func(cmd *cobra.Command, args []string) error {
		to, _ := cmd.Flags().GetString("to")
		reply, _ := cmd.Flags().GetString("reply")

		if to == "" {
			return fmt.Errorf("--to flag is required")
		}
		if err := safety.ValidatePhone(to); err != nil {
			return err
		}

		message := strings.Join(args, " ")

		// If no args provided, try reading from stdin
		if message == "" {
			if isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd()) {
				return fmt.Errorf("Provide message as argument or pipe via stdin")
			}
			data, err := io.ReadAll(io.LimitReader(os.Stdin, 64*1024))
			if err != nil {
				return fmt.Errorf("reading stdin: %w", err)
			}
			message = strings.TrimSpace(string(data))
		}

		if message == "" {
			return fmt.Errorf("message text is required")
		}

		svc := service.NewSendService(runCtx.Client)
		result, err := svc.Text(to, message, reply)
		if err != nil {
			return err
		}

		return runCtx.Formatter.FormatSingle(result)
	},
}

var sendImageCmd = &cobra.Command{
	Use:   "image",
	Short: "Send image",
	Example: `  gowa send image --to 5511999999999 --file photo.jpg
  gowa send image --to 5511999999999 --file photo.jpg --caption "Look at this!"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		to, _ := cmd.Flags().GetString("to")
		file, _ := cmd.Flags().GetString("file")
		caption, _ := cmd.Flags().GetString("caption")

		if to == "" {
			return fmt.Errorf("--to flag is required")
		}
		if file == "" {
			return fmt.Errorf("--file flag is required")
		}
		if err := safety.ValidatePhone(to); err != nil {
			return err
		}
		if err := safety.ValidateFilePath(file); err != nil {
			return err
		}
		if err := safety.ValidateFileExtension(file, []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}); err != nil {
			return err
		}

		svc := service.NewSendService(runCtx.Client)
		result, err := svc.Image(to, file, caption)
		if err != nil {
			return err
		}

		return runCtx.Formatter.FormatSingle(result)
	},
}

var sendFileCmd = &cobra.Command{
	Use:   "file",
	Short: "Send document/file",
	Example: `  gowa send file --to 5511999999999 --file report.pdf`,
	RunE: func(cmd *cobra.Command, args []string) error {
		to, _ := cmd.Flags().GetString("to")
		file, _ := cmd.Flags().GetString("file")

		if to == "" {
			return fmt.Errorf("--to flag is required")
		}
		if file == "" {
			return fmt.Errorf("--file flag is required")
		}
		if err := safety.ValidatePhone(to); err != nil {
			return err
		}
		if err := safety.ValidateFilePath(file); err != nil {
			return err
		}

		svc := service.NewSendService(runCtx.Client)
		result, err := svc.File(to, file)
		if err != nil {
			return err
		}

		return runCtx.Formatter.FormatSingle(result)
	},
}

func init() {
	sendTextCmd.Flags().String("to", "", "Recipient phone number or JID (required)")
	sendTextCmd.Flags().String("reply", "", "Message ID to reply to")

	sendImageCmd.Flags().String("to", "", "Recipient phone number or JID (required)")
	sendImageCmd.Flags().String("file", "", "Image file path (required)")
	sendImageCmd.Flags().String("caption", "", "Image caption")

	sendFileCmd.Flags().String("to", "", "Recipient phone number or JID (required)")
	sendFileCmd.Flags().String("file", "", "File path (required)")

	sendCmd.AddCommand(sendTextCmd)
	sendCmd.AddCommand(sendImageCmd)
	sendCmd.AddCommand(sendFileCmd)
	rootCmd.AddCommand(sendCmd)
}
