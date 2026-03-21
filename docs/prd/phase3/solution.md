# Solution: Embedded whatsmeow with Lazy Daemon

## Connection Model: Three Operating Modes

The CLI supports three operating modes, selected automatically based on configuration:

**Mode 1: Daemon (recommended for agents)**
- `gowa daemon start` or auto-started on first command
- Stays connected to WhatsApp via persistent WebSocket
- Receives messages in real-time, stores in local SQLite
- Auto-shutdown after configurable idle timeout (default 30min)
- CLI communicates with daemon via Unix socket (`~/.config/gowa/gowa.sock`)
- Latency: < 100ms per command

**Mode 2: On-demand (fallback for occasional use)**
- Activated when daemon is not running AND `--direct` flag is set
- Connect to WhatsApp, perform operation, disconnect (~3-5s overhead per command)
- Higher ban risk if used frequently (>10 connects/hour triggers WhatsApp rate limiting)
- Suitable for one-off sends, not for polling chat history

> **Note:** Mode 2 is discouraged and may be deferred to Phase 3.1. The daemon pattern (Mode 1) is strongly recommended. On-demand mode increases ban risk and adds implementation complexity.

**Mode 3: REST API (backward compatible)**
- Activated when `--api-url` is configured to a non-default URL
- Uses the existing HTTP client from Phase 2 (`internal/client/`)
- Full backward compatibility with GOWA REST API server
- No whatsmeow involved, no daemon, no SQLite

## Mode Selection Logic (in root.go PersistentPreRunE)

```
if --api-url is set AND != "http://localhost:3000" → Mode 3 (REST API)
else if daemon is running (check Unix socket) → Mode 1 (Daemon, connect via socket)
else if --direct flag → Mode 2 (On-demand, connect/disconnect per command)
else → auto-start daemon in background, wait up to 10s, then Mode 1
```

This logic is transparent to commands. Commands use a `Messenger` interface that abstracts the underlying mode.
