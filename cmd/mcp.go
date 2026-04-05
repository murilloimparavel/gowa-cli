package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/murilloimparavel/gowa-cli/internal/clierr"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	gomcp "github.com/murilloimparavel/gowa-cli/internal/mcp"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start MCP server on stdio transport",
	Long: `Start a Model Context Protocol (MCP) server on stdio transport.

The MCP server exposes gowa's read tools and resources so AI agents
(Claude Code, etc.) can interact with WhatsApp data programmatically.

Requires the daemon to be running. The MCP server connects to the daemon
via Unix socket and inherits all safety constraints (privacy, rate limits).

Configure in claude_desktop_config.json:
  {
    "mcpServers": {
      "gowa": {
        "command": "gowa",
        "args": ["mcp"]
      }
    }
  }`,
	Example: `  gowa mcp    # start MCP server on stdio`,
	RunE:    runMCP,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}

func runMCP(cmd *cobra.Command, args []string) error {
	// Connect to daemon (MCP server needs it)
	paths, err := resolveAccountPaths(cmd)
	if err != nil {
		return &clierr.CLIError{
			Type:     "general",
			Code:     1,
			Message:  "Cannot determine config paths",
			Recovery: "Check your home directory permissions",
			Original: err,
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

	dc, err := daemon.NewClient(paths.Socket, paths.Token)
	if err != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     1,
			Message:  fmt.Sprintf("Cannot connect to daemon: %s", err),
			Recovery: "Try 'gowa daemon stop && gowa daemon start'",
			Original: err,
		}
	}

	// Verify daemon is responsive
	if err := dc.Ping(); err != nil {
		return &clierr.CLIError{
			Type:     "daemon_error",
			Code:     1,
			Message:  fmt.Sprintf("Daemon not responding: %s", err),
			Recovery: "Try 'gowa daemon stop && gowa daemon start'",
			Original: err,
		}
	}

	// MCP uses stdio, suppress any accidental stdout from libraries
	fmt.Fprintln(os.Stderr, "gowa MCP server starting on stdio...")

	return gomcp.Serve(dc)
}
