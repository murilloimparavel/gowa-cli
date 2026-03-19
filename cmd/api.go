package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var apiCmd = &cobra.Command{
	Use:   "api <method> <path>",
	Short: "Direct GOWA API access (escape hatch)",
	Long: `Make direct API calls to the GOWA server.
This is a power-user command for accessing endpoints not yet wrapped by the CLI.`,
	Example: `  gowa api GET /devices
  gowa api GET /chats --query limit=10
  gowa api POST /send/message --field phone=5511999 --field message="Hello"
  gowa api DELETE /devices/123
  cat body.json | gowa api POST /send/message --input -`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		method := strings.ToUpper(args[0])
		path := args[1]

		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}

		// Accept-risk gate for POST /send/* endpoints
		if method == "POST" && strings.Contains(path, "/send/") {
			if err := checkAcceptRisk(cmd); err != nil {
				return err
			}
		}

		fields, _ := cmd.Flags().GetStringSlice("field")
		queries, _ := cmd.Flags().GetStringSlice("query")
		inputFile, _ := cmd.Flags().GetString("input")

		if len(queries) > 0 {
			sep := "?"
			if strings.Contains(path, "?") {
				sep = "&"
			}
			for _, q := range queries {
				path += sep + q
				sep = "&"
			}
		}

		var body io.Reader
		contentType := ""

		if inputFile != "" {
			if inputFile == "-" {
				body = os.Stdin
			} else {
				f, err := os.Open(inputFile)
				if err != nil {
					return fmt.Errorf("opening input file: %w", err)
				}
				defer f.Close()
				body = f
			}
			contentType = "application/json"
		} else if len(fields) > 0 {
			m := make(map[string]string)
			for _, f := range fields {
				parts := strings.SplitN(f, "=", 2)
				if len(parts) != 2 {
					return fmt.Errorf("invalid field format: %s (expected key=value)", f)
				}
				m[parts[0]] = parts[1]
			}
			data, err := json.Marshal(m)
			if err != nil {
				return err
			}
			body = bytes.NewReader(data)
			contentType = "application/json"
		}

		resp, err := runCtx.Client.Do(method, path, body, contentType)
		if err != nil {
			return err
		}

		b, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(b))
		return nil
	},
}

func init() {
	apiCmd.Flags().StringSlice("field", nil, "Request body field (key=value, repeatable)")
	apiCmd.Flags().StringSlice("query", nil, "Query parameter (key=value, repeatable)")
	apiCmd.Flags().String("input", "", "Read request body from file (use - for stdin)")

	rootCmd.AddCommand(apiCmd)
}
