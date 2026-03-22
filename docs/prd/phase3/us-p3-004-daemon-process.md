# US-P3-004: Daemon Process Management

**As a user, I want a background daemon that maintains the WhatsApp connection so that commands are instant and messages are received continuously.**

**New command:** `cmd/daemon.go`

**Command definition:**
```
gowa daemon <subcommand>

Subcommands:
  start     Start the daemon in the background
  stop      Stop the running daemon
  status    Show daemon status
  logs      Show daemon log output

Flags (start):
  --foreground    Run in foreground (for debugging, Ctrl+C to stop)
  --idle-timeout  Override idle timeout (e.g., "1h", "0" for no timeout)
```

**Daemon file paths:**
```
~/.config/gowa/gowa.sock       # Unix socket for IPC
~/.config/gowa/daemon.pid      # PID file
~/.config/gowa/daemon.lock     # Single-instance file lock
~/.config/gowa/daemon.log      # Log file (with rotation)
```

**Daemon lifecycle:**

```
gowa daemon start
  1. Check if already running (check .lock file + .pid file + process exists)
  2. If running → print "Daemon already running (PID: XXXX)" and exit 0
  3. Acquire file lock (~/.config/gowa/daemon.lock)
  4. Check session exists (session.db has valid device store)
  5. If no session → "No WhatsApp session. Run 'gowa pair' first." exit 1
  6. Fork: start new process with --foreground flag, redirect stdout/stderr to daemon.log
  7. Write PID to daemon.pid
  8. Parent: wait up to 5s for socket to appear, print "Daemon started (PID: XXXX)" exit 0

gowa daemon start --foreground
  1. Acquire file lock
  2. Initialize whatsmeow client, connect to WhatsApp
  3. Initialize msgstore (open/create messages.db)
  4. Register event handlers (save messages, update chats, sync contacts)
  5. Start Unix socket server on gowa.sock
  6. Start idle timer (reset on every socket request)
  7. Handle signals: SIGTERM, SIGINT → graceful shutdown
  8. On idle timeout → graceful shutdown

gowa daemon stop
  1. Read PID from daemon.pid
  2. Send SIGTERM to PID
  3. Wait up to 5s for process to exit
  4. If still running after 5s → SIGKILL
  5. Clean up: remove .sock, .pid files
  6. Print "Daemon stopped"

gowa daemon status
  1. Check if daemon is running (PID file + process check)
  2. If running: connect to socket, send daemon.status RPC
  3. Display: running/stopped, PID, uptime, WhatsApp connected/disconnected,
     messages stored, last activity timestamp, idle timeout remaining

**`gowa daemon status --json` output:**
```json
{
  "running": true,
  "pid": 12345,
  "uptime_seconds": 3600,
  "whatsapp_connected": true,
  "messages_stored": 1234,
  "last_activity": "2026-03-20T15:30:00Z",
  "idle_timeout_remaining": "25m30s",
  "circuit_breaker": "closed",
  "mode": "daemon",
  "db_size_bytes": 5242880
}
```

gowa daemon logs
  1. Tail daemon.log (last 50 lines, or --follow for streaming)
```

**Single-instance enforcement:**

```go
// internal/daemon/lock.go

// Uses gofrs/flock (already a dependency) on daemon.lock
// If lock cannot be acquired → daemon is already running
// Lock is held for entire daemon lifetime
// On crash: OS releases flock automatically, PID file may be stale
// Stale PID detection: read PID, check if process exists, if not → remove stale files
```

**IPC Protocol: JSON-RPC 2.0 over Unix socket**

```go
// internal/daemon/server.go

// Server accepts connections on Unix socket
// Each connection: read one JSON-RPC request, write one JSON-RPC response, close
// No persistent connections (simple request-response per connection)

// Request format:
// {"jsonrpc": "2.0", "method": "send.text", "params": {...}, "id": 1}

// Response format:
// {"jsonrpc": "2.0", "result": {...}, "id": 1}

// Error format:
// {"jsonrpc": "2.0", "error": {"code": -32601, "message": "Method not found"}, "id": 1}
```

**Socket Authentication (P0 security requirement):**
On daemon start, generate a random 32-byte token and write to `~/.config/gowa/daemon.token` (0600). Every JSON-RPC request from the CLI MUST include this token in a `_token` field. The daemon rejects requests with missing or invalid tokens.

```go
// CLI side (daemon/client.go)
token, _ := os.ReadFile(filepath.Join(configDir, "daemon.token"))
request := map[string]any{
    "jsonrpc": "2.0",
    "method":  method,
    "params":  params,
    "id":      1,
    "_token":  string(token),
}
```

**Input Re-validation (P0 security requirement):**
The daemon server MUST re-validate ALL inputs using `internal/safety/` functions before processing. Never trust the CLI client — treat the socket as an untrusted boundary.

**Daemon spawn mechanism:**
Use `os/exec` (NOT fork). Go does not support safe fork() due to goroutine pre-initialization.
```go
cmd := exec.Command(os.Args[0], "daemon", "start", "--foreground")
cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
cmd.Stdout = logFile
cmd.Stderr = logFile
cmd.Start()
```

**Crash recovery for CLI clients:**
If the daemon crashes while processing a `send.text` RPC, the CLI receives a broken pipe. The CLI MUST implement retry-once semantics: detect broken pipe, attempt to auto-restart daemon (if auto-start enabled), retry the command once. If the second attempt fails, report the error to the user.

**RPC Methods:**

| Method | Params | Description |
|--------|--------|-------------|
| `send.text` | `{to, message, reply_to}` | Send text message |
| `send.image` | `{to, file, caption}` | Send image |
| `send.file` | `{to, file}` | Send file/document |
| `chat.list` | `{limit}` | List chats |
| `chat.messages` | `{jid, limit, before}` | Get messages from chat |
| `chat.unread` | `{}` | Get chats with unread messages |
| `chat.read` | `{jid}` | Mark chat as read |
| `chat.search` | `{query, limit}` | Full-text search messages |
| `contact.list` | `{limit}` | List contacts |
| `contact.search` | `{query, limit}` | Search contacts |
| `device.status` | `{}` | WhatsApp connection status |
| `daemon.ping` | `{}` | Health check (resets idle timer) |
| `daemon.status` | `{}` | Daemon status (uptime, message count, etc.) |
| `daemon.shutdown` | `{}` | Graceful shutdown |
| `message.search` | `{query, limit}` | Search all messages |

**Idle timeout and auto-shutdown:**
```go
// Auto-shutdown timer resets on EVERY socket request
// Default: 30 minutes (configurable via daemon_idle_timeout in config.yaml)
// Set to "0" to disable auto-shutdown (stay running forever)
// On shutdown: disconnect whatsmeow, close msgstore, remove socket, write final log entry
```

**Log rotation:**
```go
// daemon.log grows up to 5MB, then rotated to daemon.log.1
// Keep max 2 rotated files (daemon.log, daemon.log.1, daemon.log.2)
// Log format: 2026-03-19T10:30:00Z [INFO] Connected to WhatsApp
// Log levels: DEBUG, INFO, WARN, ERROR
```

**Acceptance Criteria:**
- [ ] `gowa daemon start` starts daemon in background
- [ ] `gowa daemon start --foreground` runs in foreground
- [ ] `gowa daemon stop` gracefully stops daemon
- [ ] `gowa daemon status` shows running/stopped, PID, uptime, connection state
- [ ] `gowa daemon status --json` outputs machine-readable status
- [ ] `gowa daemon logs` shows last 50 lines of daemon.log
- [ ] Single-instance enforced (second start shows "already running")
- [ ] Auto-shutdown after idle timeout (default 30min)
- [ ] Graceful shutdown on SIGTERM/SIGINT
- [ ] Socket cleaned up on shutdown
- [ ] Stale PID detection (daemon crashed → next start cleans up)
- [ ] CLI commands via socket respond in < 100ms
- [ ] Log file with rotation (5MB max, 2 backups)
- [ ] Daemon reconnects on WhatsApp disconnect (with exponential backoff)

**Daemon Event Handler — Required Events (from whatsmeow source analysis):**

The daemon event handler uses `client.AddEventHandler(func(evt any))` with type switch. Events are classified by priority:

**MUST handle (critical for daemon operation):**

| Event | Action |
|-------|--------|
| `*events.Connected` | Set status=connected, log JID |
| `*events.Disconnected` | Set status=disconnected (auto-reconnect handles recovery) |
| `*events.LoggedOut` | **DELETE session**, alert user to re-pair. Exit code 7. |
| `*events.TemporaryBan` | Log ban code + duration. Do NOT reconnect until `Expire` elapses. Codes: 101=too many non-contacts, 102=blocked by users, 103=too many groups, 104=same message spam, 106=broadcast abuse |
| `*events.StreamReplaced` | Another client connected. Stop daemon gracefully. |
| `*events.ClientOutdated` | Update required. Log error, stop daemon. |
| `*events.ConnectFailure` | Log reason code. Codes: 401=logged out, 402=temp banned, 403=primary gone, 405=outdated, 406=banned, 500/503=server error |
| `*events.Message` | Save to msgstore, update chat last_message_time |
| `*events.HistorySync` | Process conversations/messages, save to msgstore (see US-P3-002) |

**SHOULD handle (important for quality):**

| Event | Action |
|-------|--------|
| `*events.Receipt` | Track delivery/read status. Types: `""` (delivered), `"read"`, `"played"` |
| `*events.KeepAliveTimeout` | Log warning with `ErrorCount` and `LastSuccess` |
| `*events.KeepAliveRestored` | Log recovery |
| `*events.OfflineSyncPreview` | Log expected count: `Total`, `Messages`, `Receipts` |
| `*events.OfflineSyncCompleted` | Log completed count, set sync_complete flag |
| `*events.UndecryptableMessage` | Log warning. Auto-retry is handled by whatsmeow internally. |

**Reconnect decision pattern:**
```go
// Check if event is a permanent disconnect (no auto-reconnect)
if _, ok := evt.(events.PermanentDisconnect); ok {
    // LoggedOut, TemporaryBan, StreamReplaced, ClientOutdated, ConnectFailure, CATRefreshError
    // Do NOT auto-reconnect. Handle based on specific type.
    return
}
// For plain Disconnected, whatsmeow auto-reconnects by default
```

## Referências de Implementação

| O que | Onde | Comando gh |
|-------|------|------------|
| gopls daemon pattern (referência) | golang.org/x/tools | Web: `go.dev/gopls/daemon` |
| Event types completos | `types/events/events.go` | `gh api repos/tulir/whatsmeow/contents/types/events --jq '.[].name'` |
| PermanentDisconnect interface | events package | `gh search code "PermanentDisconnect" --repo tulir/whatsmeow` |
| TempBanReason codes | events package | `gh search code "TempBanReason" --repo tulir/whatsmeow` |
| ConnectFailureReason codes | events package | `gh search code "ConnectFailureReason" --repo tulir/whatsmeow` |
| Unix socket in Go | Eli Bendersky blog | Web: eli.thegreenplace.net/2019/unix-domain-sockets-in-go |
| gofrs/flock (já no projeto) | go.mod atual | `cat go.mod \| grep flock` |

## Gotchas e Armadilhas

1. **Daemon spawn via os/exec, NÃO fork** — Go não suporta fork seguro (goroutines pré-inicializadas)
2. **SysProcAttr{Setsid: true}** — Necessário para desanexar do terminal pai
3. **Stale socket cleanup** — `os.Remove(sockPath)` ANTES de `net.Listen("unix", sockPath)`
4. **Socket permissions 0600** — Imediatamente após criar
5. **Token authentication no socket** — Gerar token random 32 bytes em daemon.token (0600), validar em cada RPC
6. **Re-validar inputs no server** — Tratar socket como boundary não-confiável. Usar safety package
7. **Presence "unavailable" no connect** — Senão rouba notificações do phone (discussion #1070)
8. **PermanentDisconnect check** — Type assertion para decidir se auto-reconnect ou não
9. **recover() em TODA goroutine** — Panic no SenderChainKey crasha tudo (issue #964)
10. **Idle timer com atomic.Value** — Thread-safe reset do timer em cada request
11. **Crash recovery para CLI** — Broken pipe → retry-once → auto-restart daemon → retry
12. **flock é liberado pelo kernel no crash** — Não precisa cleanup manual do lock file

## Checklist de Implementação

- [ ] `internal/daemon/daemon.go` — Start (os/exec + Setsid), Stop (SIGTERM), Status
- [ ] `internal/daemon/server.go` — Unix socket listener + JSON request/response handler
- [ ] `internal/daemon/server.go` — Token authentication em cada request
- [ ] `internal/daemon/server.go` — Input re-validation via safety package
- [ ] `internal/daemon/client.go` — Socket client (dial, send request, read response)
- [ ] `internal/daemon/client.go` — Crash recovery (broken pipe → retry-once)
- [ ] `internal/daemon/lock.go` — Single-instance via gofrs/flock
- [ ] `cmd/daemon.go` — Cobra commands: start, stop, status, logs
- [ ] Event handler com 9 must-handle + 6 should-handle events
- [ ] Idle timer com auto-shutdown (default 30min)
- [ ] Stale PID detection + socket cleanup
- [ ] Structured logging com log/slog (JSON)
- [ ] `go test` para server/client (test socket local)
