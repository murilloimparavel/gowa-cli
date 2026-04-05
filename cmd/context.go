package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/daemon"
	"github.com/murilloimparavel/gowa-cli/internal/output"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "Dump aggregated state for LLM context windows",
	Long: `Output a comprehensive state dump optimized for AI agent context windows.

Combines daemon status, device info, rate limit state, recent chats,
contact/group counts, and config summary into a single response.

Sections that require the daemon gracefully degrade when it is offline.`,
	Example: `  gowa context                    # full context dump
  gowa context --json              # JSON format (for agents)
  gowa context --daemon            # daemon section only
  gowa context --rate-limit        # rate limit state only
  gowa context --chats --config    # chats + config only`,
	RunE: runContext,
}

func init() {
	contextCmd.Flags().Bool("daemon", false, "Show daemon status section only")
	contextCmd.Flags().Bool("rate-limit", false, "Show rate limit section only")
	contextCmd.Flags().Bool("chats", false, "Show recent chats section only")
	contextCmd.Flags().Bool("config", false, "Show config section only")

	rootCmd.AddCommand(contextCmd)
}

func runContext(cmd *cobra.Command, args []string) error {
	// Determine which sections to include
	daemonFlag, _ := cmd.Flags().GetBool("daemon")
	rateLimitFlag, _ := cmd.Flags().GetBool("rate-limit")
	chatsFlag, _ := cmd.Flags().GetBool("chats")
	configFlag, _ := cmd.Flags().GetBool("config")

	// If no specific flags, show all sections
	showAll := !daemonFlag && !rateLimitFlag && !chatsFlag && !configFlag

	result := make(map[string]interface{})

	// --- Config section (offline) ---
	if showAll || configFlag {
		result["config"] = buildConfigSection()
	}

	// --- Rate limit section (offline — reads state.json) ---
	if showAll || rateLimitFlag {
		result["rate_limit"] = buildRateLimitSection()
	}

	// --- Daemon-dependent sections ---
	var dc *daemon.Client
	paths, pathErr := resolveAccountPaths(cmd)
	daemonOnline := false

	if pathErr == nil {
		running, _ := daemon.IsRunning(paths.PID)
		if running {
			client, err := daemon.NewClient(paths.Socket, paths.Token)
			if err == nil {
				dc = client
				daemonOnline = true
			}
		}
	}

	// --- Daemon section ---
	if showAll || daemonFlag {
		result["daemon"] = buildDaemonSection(dc, paths, daemonOnline)
	}

	// --- Chats, contacts, groups sections (online) ---
	if showAll || chatsFlag {
		if daemonOnline {
			result["chats"] = buildChatsSection(dc)
			result["contacts"] = buildCountSection(dc, "contact.list")
			result["groups"] = buildCountSection(dc, "group.list")
		} else {
			result["chats"] = map[string]interface{}{
				"status": "unavailable",
				"reason": "daemon offline",
			}
			result["contacts"] = map[string]interface{}{
				"status": "unavailable",
				"reason": "daemon offline",
			}
			result["groups"] = map[string]interface{}{
				"status": "unavailable",
				"reason": "daemon offline",
			}
		}
	}

	// Add metadata
	result["gowa_version"] = cliVersion
	result["timestamp"] = time.Now().UTC().Format(time.RFC3339)

	// Setup formatter (context bypasses PersistentPreRunE)
	jsonFlag, _ := cmd.Flags().GetBool("json")
	quietFlag, _ := cmd.Flags().GetBool("quiet")
	format := output.AutoDetect(jsonFlag, quietFlag)
	f := output.New(format, os.Stdout)

	return f.FormatSingle(result)
}

func buildConfigSection() map[string]interface{} {
	section := map[string]interface{}{}

	cfg, err := config.New()
	if err != nil {
		section["error"] = fmt.Sprintf("could not load config: %s", err)
		return section
	}

	section["output"] = cfg.OutputFormat()
	section["timeout"] = cfg.Timeout()
	section["risk_accepted"] = cfg.RiskAccepted()
	section["read_only"] = cfg.ReadOnly()
	section["auto_presence"] = cfg.AutoPresence()

	if id := cfg.DeviceID(); id != "" {
		section["device_id"] = id
	}

	if path, err := cfg.ConfigPath(); err == nil {
		section["path"] = path
	}

	return section
}

func buildRateLimitSection() map[string]interface{} {
	status, err := safety.GetRateStatus(safety.DefaultStatePath())
	if err != nil {
		return map[string]interface{}{
			"error": fmt.Sprintf("could not read rate limit state: %s", err),
		}
	}

	// Build top_recipients list for per_recipient section
	topRecipients := make([]map[string]interface{}, len(status.TopRecipients))
	for i, r := range status.TopRecipients {
		topRecipients[i] = map[string]interface{}{
			"jid":        r.JID,
			"hour_count": r.HourCount,
			"day_count":  r.DayCount,
		}
	}

	return map[string]interface{}{
		"messages": map[string]interface{}{
			"minute_remaining": status.MinuteRemaining,
			"hour_remaining":   status.HourRemaining,
			"day_remaining":    status.DayRemaining,
			"minute_limit":     status.MinuteLimit,
			"hour_limit":       status.HourLimit,
			"day_limit":        status.DayLimit,
		},
		"groups": map[string]interface{}{
			"create_hour_remaining": status.GroupCreateHourRemaining,
			"create_day_remaining":  status.GroupCreateDayRemaining,
			"join_hour_remaining":   status.GroupJoinHourRemaining,
			"join_day_remaining":    status.GroupJoinDayRemaining,
			"hour_limit":           status.GroupHourLimit,
			"day_limit":            status.GroupDayLimit,
		},
		"per_recipient": map[string]interface{}{
			"unique_recipients_day":    status.UniqueRecipientsDay,
			"unique_recipients_limit":  status.UniqueRecipientsLimit,
			"per_recipient_hour_limit": status.PerRecipientHourLimit,
			"per_recipient_day_limit":  status.PerRecipientDayLimit,
			"top_recipients":           topRecipients,
		},
	}
}

func buildDaemonSection(dc *daemon.Client, paths *daemon.Paths, online bool) map[string]interface{} {
	section := map[string]interface{}{
		"online": online,
	}

	if !online {
		section["hint"] = "Start with 'gowa daemon start'"
		return section
	}

	// Get detailed status via RPC
	resp, err := dc.Call("daemon.status", nil)
	if err != nil {
		section["status_error"] = err.Error()
		return section
	}
	if resp.Error != nil {
		section["status_error"] = resp.Error.Message
		return section
	}

	// Merge daemon status into section
	if status, ok := resp.Result.(map[string]interface{}); ok {
		for k, v := range status {
			section[k] = v
		}
	}

	// Get device info
	devResp, err := dc.Call("device.status", nil)
	if err == nil && devResp.Error == nil {
		if dev, ok := devResp.Result.(map[string]interface{}); ok {
			section["device"] = dev
		}
	}

	return section
}

func buildChatsSection(dc *daemon.Client) interface{} {
	resp, err := dc.Call("chat.list", map[string]interface{}{
		"limit": 10,
	})
	if err != nil {
		return map[string]interface{}{
			"error": fmt.Sprintf("could not fetch chats: %s", err),
		}
	}
	if resp.Error != nil {
		return map[string]interface{}{
			"error": resp.Error.Message,
		}
	}

	// Extract chats and count
	data, _ := json.Marshal(resp.Result)
	var chats []interface{}
	if err := json.Unmarshal(data, &chats); err != nil {
		return map[string]interface{}{
			"error": fmt.Sprintf("parsing chats: %s", err),
		}
	}

	return map[string]interface{}{
		"recent": chats,
		"count":  len(chats),
	}
}

func buildCountSection(dc *daemon.Client, method string) interface{} {
	resp, err := dc.Call(method, nil)
	if err != nil {
		return map[string]interface{}{
			"error": fmt.Sprintf("could not fetch: %s", err),
		}
	}
	if resp.Error != nil {
		return map[string]interface{}{
			"error": resp.Error.Message,
		}
	}

	data, _ := json.Marshal(resp.Result)
	var items []interface{}
	if err := json.Unmarshal(data, &items); err != nil {
		return map[string]interface{}{
			"count": 0,
			"error": fmt.Sprintf("parsing: %s", err),
		}
	}

	return map[string]interface{}{
		"count": len(items),
	}
}
