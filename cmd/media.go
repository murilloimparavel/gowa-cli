package cmd

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/murilloimparavel/gowa-cli/internal/clierr"
)

var mediaCmd = &cobra.Command{
	Use:   "media",
	Short: "Download media from messages",
	Long: `Download images, videos, audio, documents, and stickers from WhatsApp messages.
Requires the message to have been received while the daemon was running
(proto must be stored in raw_json column).`,
}

var mediaDownloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download media from a message",
	Example: `  gowa media download --message-id ABC123 --chat 5511999999999 --output photo.jpg
  gowa media download --message-id DEF456 --chat GROUP_JID
  gowa media download --chat 5511999999999 --all --output-dir ./media`,
	RunE: func(cmd *cobra.Command, args []string) error {
		chatJID, _ := cmd.Flags().GetString("chat")
		messageID, _ := cmd.Flags().GetString("message-id")
		outputPath, _ := cmd.Flags().GetString("output")
		outputDir, _ := cmd.Flags().GetString("output-dir")
		all, _ := cmd.Flags().GetBool("all")

		if chatJID == "" {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  "--chat is required",
				Recovery: "gowa media download --chat <jid> --message-id <id>",
			}
		}

		if all {
			return downloadAllMedia(chatJID, outputDir)
		}

		if messageID == "" {
			return &clierr.CLIError{
				Type:     "usage_error",
				Code:     2,
				Message:  "--message-id is required (or use --all for batch download)",
				Recovery: "gowa media download --chat <jid> --message-id <id>",
			}
		}

		return downloadSingleMedia(chatJID, messageID, outputPath)
	},
}

func downloadSingleMedia(chatJID, messageID, outputPath string) error {
	resp, err := runCtx.DaemonClient.Call("media.download", map[string]interface{}{
		"chat_jid":   chatJID,
		"message_id": messageID,
	})
	if err != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     5,
			Message:  fmt.Sprintf("Failed to download media: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	if resp.Error != nil {
		return &clierr.CLIError{
			Type:     "whatsapp_error",
			Code:     5,
			Message:  resp.Error.Message,
			Recovery: "Verify the message ID and chat JID are correct",
		}
	}

	data, _ := json.Marshal(resp.Result)
	var result struct {
		Data     string `json:"data"`
		FileName string `json:"file_name"`
		MimeType string `json:"mime_type"`
		Type     string `json:"type"`
		Size     int    `json:"size"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("parsing download result: %w", err)
	}

	// Decode base64 data
	mediaData, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		return fmt.Errorf("decoding media data: %w", err)
	}

	// Determine output path
	if outputPath == "" {
		outputPath = result.FileName
	}

	if err := os.WriteFile(outputPath, mediaData, 0644); err != nil {
		return &clierr.CLIError{
			Type:     "general",
			Code:     1,
			Message:  fmt.Sprintf("Failed to write file: %s", err),
			Recovery: "Check file path and permissions",
			Original: err,
		}
	}

	return runCtx.Formatter.FormatSingle(map[string]interface{}{
		"status":    "downloaded",
		"file":      outputPath,
		"type":      result.Type,
		"mime_type": result.MimeType,
		"size":      len(mediaData),
	})
}

func downloadAllMedia(chatJID, outputDir string) error {
	if outputDir == "" {
		outputDir = "."
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return &clierr.CLIError{
			Type:     "general",
			Code:     1,
			Message:  fmt.Sprintf("Failed to create output directory: %s", err),
			Recovery: "Check directory path and permissions",
			Original: err,
		}
	}

	// Get all messages with media from the chat
	resp, err := runCtx.DaemonClient.Call("media.list", map[string]interface{}{
		"chat_jid": chatJID,
	})
	if err != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     5,
			Message:  fmt.Sprintf("Failed to list media: %s", err),
			Recovery: "Check daemon status with 'gowa daemon status'",
			Original: err,
		}
	}
	if resp.Error != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     5,
			Message:  resp.Error.Message,
		}
	}

	data, _ := json.Marshal(resp.Result)
	var mediaList []struct {
		MessageID string `json:"message_id"`
		Type      string `json:"type"`
		FileName  string `json:"file_name"`
	}
	if err := json.Unmarshal(data, &mediaList); err != nil {
		return fmt.Errorf("parsing media list: %w", err)
	}

	if len(mediaList) == 0 {
		fmt.Fprintln(os.Stderr, "No media messages found in this chat")
		return nil
	}

	fmt.Fprintf(os.Stderr, "Found %d media messages, downloading...\n", len(mediaList))

	downloaded := 0
	for _, item := range mediaList {
		outPath := filepath.Join(outputDir, item.FileName)
		if err := downloadSingleMedia(chatJID, item.MessageID, outPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to download %s: %s\n", item.MessageID, err)
			continue
		}
		downloaded++
	}

	fmt.Fprintf(os.Stderr, "Downloaded %d/%d media files to %s\n", downloaded, len(mediaList), outputDir)
	return nil
}

func init() {
	mediaDownloadCmd.Flags().String("chat", "", "Chat JID (required)")
	mediaDownloadCmd.Flags().String("message-id", "", "Message ID to download media from")
	mediaDownloadCmd.Flags().String("output", "", "Output file path (auto-detected if omitted)")
	mediaDownloadCmd.Flags().String("output-dir", "", "Output directory for batch download")
	mediaDownloadCmd.Flags().Bool("all", false, "Download all media from the chat")

	mediaCmd.AddCommand(mediaDownloadCmd)
	rootCmd.AddCommand(mediaCmd)
}
