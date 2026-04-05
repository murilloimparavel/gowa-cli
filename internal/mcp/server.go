package mcp

import (
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
)

// NewServer creates an MCP server wired to the daemon RPC client.
func NewServer(dc *daemon.Client) *server.MCPServer {
	s := server.NewMCPServer(
		"gowa",
		"0.9.0",
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true, false),
	)

	registerReadTools(s, dc)
	registerWriteTools(s, dc)
	registerGroupTools(s, dc)
	registerResources(s, dc)

	return s
}

// Serve starts the MCP server on stdio transport.
func Serve(dc *daemon.Client) error {
	s := NewServer(dc)
	if err := server.ServeStdio(s); err != nil {
		return fmt.Errorf("MCP server error: %w", err)
	}
	return nil
}

// callDaemon is a helper to call daemon RPC and return the result or error.
func callDaemon(dc *daemon.Client, method string, params interface{}) (interface{}, error) {
	resp, err := dc.Call(method, params)
	if err != nil {
		return nil, fmt.Errorf("daemon RPC %s: %w", method, err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("daemon RPC %s: %s", method, resp.Error.Message)
	}
	return resp.Result, nil
}

// jsonResult wraps data as a JSON MCP tool result.
func jsonResult(data interface{}) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultJSON(data)
}

// errResult wraps an error as an MCP tool error result.
func errResult(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(err.Error())
}
