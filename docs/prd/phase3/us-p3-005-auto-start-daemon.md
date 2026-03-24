# US-P3-005: Auto-Start Daemon from CLI

> **DEFERRED TO PHASE 3.1** — Auto-start adds complexity and edge cases (10s timeout, fallback chains, mode resolution). For v1, users run `gowa daemon start` manually. The daemon runs indefinitely by default (idle-timeout=0). Users can set `--idle-timeout 30m` to enable auto-shutdown.

**As a user, I want the daemon to start automatically when I run any gowa command so that I don't need to manage it manually.**

**Location:** `cmd/root.go` modifications

**Mode enum and resolver:**

```go
// cmd/root.go

type OperatingMode int

const (
    ModeREST     OperatingMode = iota  // Backward compat: HTTP client to GOWA server
    ModeDaemon                          // Unix socket to running daemon
    ModeOnDemand                        // Direct whatsmeow connect/disconnect per command
)

// Stored in RunContext
type RunContext struct {
    Config    *config.Config
    Auth      *auth.Auth
    Client    *client.Client       // HTTP client (Mode 3 only)
    Formatter output.Formatter
    Mode      OperatingMode        // NEW
    Daemon    *daemon.Client       // NEW - socket client (Mode 1)
    WaClient  *whatsapp.WaClient   // NEW - direct client (Mode 2)
}
```

**Resolution logic in PersistentPreRunE:**

```go
func resolveMode(cfg *config.Config, cmd *cobra.Command) (OperatingMode, error) {
    // Skip mode resolution for commands that don't need WhatsApp
    // (pair, daemon, help, version, completion, auth)

    // 1. REST API mode (backward compat)
    apiURL := cfg.APIUrl()
    if apiURL != "" && apiURL != config.DefaultAPIURL {
        return ModeREST, nil
    }

    // 2. Check if daemon is running
    socketPath := filepath.Join(configDir, "gowa.sock")
    if daemon.IsRunning(socketPath) {
        return ModeDaemon, nil
    }

    // 3. No daemon, explicit --direct flag
    noDaemon, _ := cmd.Flags().GetBool("no-daemon")
    if noDaemon {
        return ModeOnDemand, nil
    }

    // 4. Auto-start daemon
    if err := daemon.Start(); err != nil {
        // If daemon fails to start (no session, etc.), fall back to on-demand
        // with clear error message
        return ModeOnDemand, fmt.Errorf("auto-starting daemon: %w", err)
    }

    // Wait for daemon to be ready (socket appears and responds to ping)
    if err := daemon.WaitReady(socketPath, 10*time.Second); err != nil {
        return ModeOnDemand, fmt.Errorf("daemon not ready: %w", err)
    }

    return ModeDaemon, nil
}
```

**New global flag:**
```go
rootCmd.PersistentFlags().Bool("no-daemon", false, "Use on-demand connection (no background daemon)")
```

**Commands that skip mode resolution:**
- `gowa pair` (manages its own whatsmeow client)
- `gowa daemon *` (manages daemon directly)
- `gowa help`, `gowa version`, `gowa completion *`
- `gowa auth *` (only relevant in REST mode)

**Acceptance Criteria:**
- [ ] First `gowa send text --to X "Hello"` auto-starts daemon if not running
- [ ] Subsequent commands connect to running daemon instantly (< 100ms)
- [ ] `--direct` flag forces on-demand mode (no daemon started)
- [ ] `--api-url http://other:3000` forces REST mode
- [ ] Default `--api-url http://localhost:3000` does NOT force REST mode (uses daemon)
- [ ] Clear error if daemon fails to start (e.g., "No session found. Run 'gowa pair' first.")
- [ ] Mode is logged in debug output
- [ ] `gowa pair` works regardless of daemon state
- [ ] `gowa auth *` commands only work in REST mode (error in daemon/on-demand modes)

## Nota: Deferred para Phase 3.1

Esta story está deferred. Para v1, o user roda `gowa daemon start` manualmente. O contexto abaixo é para referência futura.

## Gotchas para implementação futura

1. **10s timeout** para daemon auto-start pode ser insuficiente se WhatsApp demora para conectar
2. **Spinner obrigatório** — Sem feedback visual, parece que o CLI travou
3. **Race condition** — Dois CLIs tentando auto-start simultaneamente. flock resolve
4. **Fallback chain complexa** — Mode selection REST → daemon → auto-start → on-demand adiciona muitos edge cases
