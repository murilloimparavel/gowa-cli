# Technical Specifications

## New Dependencies

```go
// go.mod additions
require (
    go.mau.fi/whatsmeow            v0.0.0-20260315  // WhatsApp multi-device protocol
    modernc.org/sqlite              v1.29.0          // Pure Go SQLite (no CGo required)
    github.com/mdp/qrterminal/v3   v3.2.0           // QR code rendering in terminal
    github.com/skip2/go-qrcode     v0.0.0           // QR as PNG image (for --qr-file)
)
```

**Why modernc.org/sqlite over go-sqlite3:**
- Pure Go, no CGo dependency, cross-compiles trivially
- No C compiler needed on build machine
- Slightly slower than CGo version but sufficient for CLI use (< 1000 messages/query)
- whatsmeow's sqlstore also supports modernc.org/sqlite

**Why NOT go-sqlite3:**
- Requires CGo (`CGO_ENABLED=1`) which complicates cross-compilation
- Requires a C compiler on every build machine
- Would increase build complexity for a CLI tool

**CRITICAL: Go 1.25+ Required**
whatsmeow bumped minimum Go version to 1.25 in commit `6bd7aa00` (February 2026). The gowa-cli currently uses Go 1.24 — **must upgrade go.mod to Go 1.25** before starting Phase 3.

## Logging Strategy

Use Go's `log/slog` (stdlib since Go 1.21) for all daemon logging:

```go
// Daemon mode: structured JSON logs
slog.SetDefault(slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{Level: slog.LevelInfo})))
slog.Info("connected to WhatsApp", "jid", deviceJID, "mode", "daemon")
```

**Log content policy:**
- NEVER log message text content or crypto keys
- Log JIDs, operation types, error codes, latencies
- Use `log/slog` for structured JSON output (required for log aggregation)
- Daemon log rotation: use `gopkg.in/natefinish/lumberjack.v2` (5MB, 2 backups)

## New Package Structure

```
internal/
  whatsapp/                 # NEW - whatsmeow wrapper
    client.go               # WaClient struct, Connect, Disconnect, SendText, SendImage, SendFile
    events.go               # Event handler: message routing, history sync, offline sync
    qr.go                   # QR display (terminal + PNG file) + PairPhone code
    session.go              # Session management: load, check validity, logout

  daemon/                   # NEW - background process management
    daemon.go               # Start (fork), Stop (SIGTERM), Status, auto-shutdown timer
    server.go               # Unix socket server, JSON-RPC 2.0 request handler
    client.go               # Unix socket client (used by CLI commands to talk to daemon)
    lock.go                 # Single-instance file lock (prevents concurrent whatsmeow)

  msgstore/                 # NEW - message/chat/contact local storage
    store.go                # SQLite initialization, WAL mode, migrations
    messages.go             # SaveMessage, GetMessages, SearchMessages
    chats.go                # SaveChat, GetChats, GetUnreadChats, MarkRead, IncrementUnread
    contacts.go             # SaveContact, GetContacts, SearchContacts
    schema.sql              # DDL for all tables (embedded via go:embed)

cmd/
  pair.go                   # NEW - gowa pair [--phone NUMBER] [--qr-file PATH]
  daemon.go                 # NEW - gowa daemon start|stop|status|logs
```

## Modified Files (Existing)

```
cmd/
  root.go                   # Add mode selection logic in PersistentPreRunE, --direct flag
  send.go                   # Use Messenger interface instead of direct service.SendService
  chat.go                   # Add --unread, chat read, chat search subcommands
  device.go                 # Dual-mode: whatsmeow direct or REST fallback

internal/
  config/config.go          # Add new config keys (daemon_idle_timeout, typing_indicator, etc.)
  safety/ratelimit.go       # Integrate with daemon mode (rate limit in daemon server, not just HTTP)
```

## File Layout Summary

| Path | Status | Description |
|------|--------|-------------|
| `internal/whatsapp/client.go` | NEW | whatsmeow wrapper: connect, disconnect, send, receive |
| `internal/whatsapp/events.go` | NEW | Event handler for incoming messages |
| `internal/whatsapp/qr.go` | NEW | QR terminal display + PNG export + PairPhone |
| `internal/whatsapp/session.go` | NEW | Session check, load, logout |
| `internal/daemon/daemon.go` | NEW | Daemon lifecycle: start, stop, status |
| `internal/daemon/server.go` | NEW | Unix socket JSON-RPC 2.0 server |
| `internal/daemon/client.go` | NEW | Unix socket client for CLI commands |
| `internal/daemon/lock.go` | NEW | Single-instance file lock |
| `internal/msgstore/store.go` | NEW | SQLite setup + WAL + migrations |
| `internal/msgstore/messages.go` | NEW | Message CRUD |
| `internal/msgstore/chats.go` | NEW | Chat CRUD + unread tracking |
| `internal/msgstore/contacts.go` | NEW | Contact CRUD |
| `internal/msgstore/schema.sql` | NEW | Embedded DDL |
| `cmd/pair.go` | NEW | QR/phone pairing command |
| `cmd/daemon.go` | NEW | Daemon management command |
| `cmd/root.go` | MODIFIED | Mode selection, --direct flag |
| `cmd/send.go` | MODIFIED | Messenger interface |
| `cmd/chat.go` | MODIFIED | Local SQLite queries, new subcommands |
| `cmd/device.go` | MODIFIED | Dual-mode support |
| `internal/config/config.go` | MODIFIED | New config keys |

## CLI Exit Codes

Phase 3 preserves all existing exit codes and adds one new code for session expiry:

| Code | Meaning | When |
|------|---------|------|
| 0 | Success | Command completed successfully |
| 1 | General error / parse error | Unexpected errors, malformed input |
| 2 | Usage error / bad input | Invalid phone number, missing required flags |
| 3 | Authentication error | REST API auth failure (basic auth credentials) |
| 4 | Resource not found | Device or chat not found |
| 5 | Server error / connection error | REST API unreachable, daemon connection failed |
| 6 | Rate limited | Server-side 429 or local rate limiter triggered |
| 7 | Session expired | WhatsApp session invalid, needs re-pairing. Run `gowa pair` again. Distinct from exit code 3 (REST auth error). |
