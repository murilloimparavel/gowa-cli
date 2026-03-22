# GOWA CLI Phase 3: Embedded WhatsApp Engine

## Executive Summary

Replace the external GOWA REST API dependency with the embedded whatsmeow library. The CLI becomes a single binary with zero external dependencies (no Docker, no server). Uses a lazy daemon pattern for persistent WhatsApp connection with automatic lifecycle management.

**Target:** Single Go binary that an AI agent can use to send/receive WhatsApp messages without any infrastructure setup.

**Scope:** 6 user stories (MVP), with 2 deferred to Phase 3.1, 3 implementation phases (Foundation, Daemon, Integration), estimated 14-18 hours of development time.

---

## Problem Statement

The current Phase 2 architecture has significant operational overhead:

1. **External dependency:** Requires the GOWA REST API server running 24/7 in Docker (`docker run codein/go-whatsapp-web-multidevice`)
2. **Resource waste:** Server consumes ~50-100MB RAM even when idle, plus Docker overhead
3. **Infrastructure burden:** Agent code must ensure Docker is running, GOWA container is up, and port 3000 is accessible
4. **Fragile API contract:** The CLI depends on an external project's HTTP API stability (undocumented, community-maintained)
5. **Latency:** Every CLI command requires an HTTP round-trip to localhost, adding ~5-20ms per operation
6. **The CLI is NOT passive:** Agent code only sends messages and periodically checks history. There are no webhooks, no real-time event listeners. This means a full 24/7 server is overkill.

### Current Architecture (Phase 2)

```
Agent Code (Claude Code / script)
    |
    v
gowa-cli (Go binary)
    |  HTTP requests (basic auth)
    v
GOWA REST API Server (Docker, port 3000, 24/7)
    |  whatsmeow internally
    v
WhatsApp Servers
```

### Target Architecture (Phase 3)

```
Agent Code (Claude Code / script)
    |
    v
gowa-cli (Go binary)
    |  Unix socket (JSON-RPC 2.0)
    v
gowa daemon (auto-managed background process)
    |  whatsmeow (embedded)
    |  SQLite (messages, chats, contacts, session)
    v
WhatsApp Servers
```

### Prior Art & Validation

This architecture is validated by multiple production projects:

- **vicentereig/whatsapp-cli** (107 stars) — Nearly identical approach: Go + whatsmeow + SQLite + CLI + JSON output for AI agents. Validates the entire embedded whatsmeow pattern. Does NOT have a daemon (gowa-cli's differentiator).
- **GoClaw** (sausheong/goclaw) — AI agent gateway using whatsmeow + SQLite. Validates single-binary + whatsmeow pattern.
- **gopls** (golang.org/x/tools) — Uses the exact daemon + Unix socket + auto-start + idle shutdown pattern proposed here. Reference implementation for daemon architecture.
- **Evolution API** — Production-grade Go server using whatsmeow at scale. Validates whatsmeow for high-volume messaging.

### Key Lessons from Prior Art

1. **Consumer-defined interfaces** (from whatsapp-cli) — Define `WhatsAppClient` and `MessageStore` interfaces at the consumer level, not the provider. Enables clean mock testing.
2. **Composite PK for messages** — WhatsApp message IDs are only unique within a chat. Must use `PRIMARY KEY (id, chat_jid)`, not `id TEXT PRIMARY KEY`.
3. **UPSERT with COALESCE** — Message metadata arrives incrementally (history sync partial, real-time fills gaps). Use COALESCE in UPSERT to preserve non-empty values.
4. **whatsmeow version pinning is critical** — WebSocket auth failures resolved by version bumps. Pin to known-good commit hash.
5. **Daemon spawn via os/exec** — Go does not support safe fork(). Use `exec.Command(os.Args[0], "daemon", "start", "--foreground")` with `SysProcAttr{Setsid: true}`.

---

## Solution: Embedded whatsmeow with Lazy Daemon

### Connection Model: Three Operating Modes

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

### Mode Selection Logic (in root.go PersistentPreRunE)

```
if --api-url is set AND != "http://localhost:3000" → Mode 3 (REST API)
else if daemon is running (check Unix socket) → Mode 1 (Daemon, connect via socket)
else if --direct flag → Mode 2 (On-demand, connect/disconnect per command)
else → auto-start daemon in background, wait up to 10s, then Mode 1
```

This logic is transparent to commands. Commands use a `Messenger` interface that abstracts the underlying mode.

---

## Technical Specifications

### New Dependencies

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

### Logging Strategy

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

### New Package Structure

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

### Modified Files (Existing)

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

### File Layout Summary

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

### CLI Exit Codes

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

---

## Detailed User Stories

### US-P3-001: WhatsApp Client Wrapper

**As a developer, I want a clean wrapper around whatsmeow so that all WhatsApp operations are abstracted behind a simple Go interface.**

**Package:** `internal/whatsapp/`

**Struct and Interface:**

```go
// internal/whatsapp/client.go

// WhatsAppClient defines the interface for testing/mocking whatsmeow operations
type WhatsAppClient interface {
    Connect(ctx context.Context) error
    Disconnect()
    SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error)
    SendImage(ctx context.Context, to, path, caption string) (*SendResult, error)
    SendFile(ctx context.Context, to, path string) (*SendResult, error)
    IsConnected() bool
    IsAuthenticated() bool
}

type WaClient struct {
    client    *whatsmeow.Client
    container *sqlstore.Container
    log       waLog.Logger
    sessionDB string  // path to session.db
}

// Constructor
func NewWaClient(dbPath string, log waLog.Logger) (*WaClient, error)

// Connection lifecycle
func (w *WaClient) Connect(ctx context.Context) error
func (w *WaClient) Disconnect()
func (w *WaClient) IsConnected() bool
func (w *WaClient) IsLoggedIn() bool
func (w *WaClient) NeedsPairing() bool  // returns true when Store.ID == nil

// Messaging
func (w *WaClient) SendText(ctx context.Context, to string, message string, replyTo string) (SendResult, error)
func (w *WaClient) SendImage(ctx context.Context, to string, filePath string, caption string) (SendResult, error)
func (w *WaClient) SendFile(ctx context.Context, to string, filePath string) (SendResult, error)

// Pairing
func (w *WaClient) GetQRChannel(ctx context.Context) (<-chan whatsmeow.QRChannelItem, error)
func (w *WaClient) PairPhone(ctx context.Context, phone string) (string, error)

// Chat operations
func (w *WaClient) GetContacts(ctx context.Context) (map[types.JID]types.ContactInfo, error)
func (w *WaClient) GetGroups(ctx context.Context) ([]*types.GroupInfo, error)
func (w *WaClient) MarkRead(ctx context.Context, chatJID string, messageIDs []string) error
func (w *WaClient) SendPresence(ctx context.Context, chatJID string, composing bool) error

// Event handler registration
func (w *WaClient) OnMessage(handler func(evt *events.Message))
func (w *WaClient) OnHistorySync(handler func(evt *events.HistorySync))
func (w *WaClient) OnOfflineSyncComplete(handler func(count int))
```

> **Implementation note:** Use `client.ConnectContext(ctx)` (not `Connect()`). The `Connect()` method uses a background context internally. `ConnectContext(ctx)` accepts your context for proper cancellation/timeout propagation.

**Presence Management (CRITICAL):**

On daemon connect, the client MUST set presence to "unavailable":
```go
client.SendPresence(types.PresenceUnavailable)
```

**Why:** If the daemon connects with "available" presence + keepalive, the user's phone and other devices will STOP receiving push notifications for new messages. Setting "unavailable" preserves normal notification behavior on all other devices. This is confirmed by community testing (whatsmeow discussion #1070).

**Rule:** The daemon should NEVER set presence to "available" unless explicitly requested by the user.

**Goroutine Safety (CRITICAL):**

All goroutines handling whatsmeow events or message processing MUST use `recover()`:
```go
go func() {
    defer func() {
        if r := recover(); r != nil {
            slog.Error("panic in event handler", "panic", r, "stack", string(debug.Stack()))
        }
    }()
    // handle event...
}()
```

**Why:** whatsmeow issue #964 documents a nil pointer panic in `SessionCipher.Encrypt` during retry receipt handling that crashes the entire process. Without recovery, the daemon dies silently.

**Post-Pairing Warm-up (IMPORTANT):**

After fresh QR/phone pairing, the first outbound message to some contacts may appear "sent" but never arrives on the recipient's device. This is a Signal Protocol session ratchet issue — the session needs an inbound message to fully sync.

**Mitigation:**
1. After pairing, wait for history sync to complete before allowing sends
2. Display warning: "Fresh session — first messages to some contacts may not deliver until they message you"
3. Implement a `warm_up_complete` flag that becomes true after first successful inbound message reception

**Evidence:** whatsmeow issues #1095, #984, #993.

**whatsmeow API Mapping (validated from source code):**

| WaClient Method | whatsmeow Real API | Notes |
|---|---|---|
| `Connect(ctx)` | `client.ConnectContext(ctx)` | NOT `Connect()` |
| `Disconnect()` | `client.Disconnect()` | Exact match |
| `IsConnected()` | `client.IsConnected()` | Exact match |
| `IsAuthenticated()` | `client.Store.ID != nil` | No direct method — check Store |
| `NeedsPairing()` | `client.Store.ID == nil` | Inverse of IsAuthenticated |
| `SendText(ctx,to,msg,reply)` | `client.SendMessage(ctx, JID, *waE2E.Message)` | Needs JID parse + protobuf build |
| `SendImage(ctx,to,path,caption)` | `client.Upload(ctx, bytes, MediaImage)` + `SendMessage` | 2-step: upload then send |
| `SendFile(ctx,to,path)` | `client.Upload(ctx, bytes, MediaDocument)` + `SendMessage` | 2-step: upload then send |
| `GetQRChannel(ctx)` | `client.GetQRChannel(ctx)` | Exact match — call BEFORE Connect |
| `PairPhone(ctx,phone)` | `client.PairPhone(ctx, phone, true, PairClientChrome, "Chrome (Linux)")` | 4 extra params with defaults |

**JID conversion:** whatsmeow uses `types.JID` struct, not strings. Use `types.NewJID(phone, types.DefaultUserServer)` or `types.ParseJID(jidString)`.

**SendResult mapping:** whatsmeow returns `SendResponse{ID, Timestamp, ServerID, Sender}`. Map to our `SendResult{MessageID: string(resp.ID), Timestamp: resp.Timestamp.Unix(), Status: "sent"}`.

**MIME type detection:** whatsmeow requires `Mimetype` field on ImageMessage/DocumentMessage. Use `mime.TypeByExtension(filepath.Ext(path))` or `http.DetectContentType(data)`.

**SendResult struct** (replaces `service.SendResult`):
```go
type SendResult struct {
    MessageID string `json:"message_id"`
    Timestamp int64  `json:"timestamp"`
    Status    string `json:"status"`  // "sent"
}
```

**Phone number to JID conversion** (internal helper):
```go
// parseJID converts a phone number (5511999999999) or JID string to types.JID
func parseJID(input string) (types.JID, error) {
    // If already a JID (contains @), parse directly
    // If numeric only, create types.NewJID(number, types.DefaultUserServer)
    // Validate: must be 7-15 digits for phone numbers
}
```

**Session storage:** `~/.config/gowa/session.db` (whatsmeow sqlstore, separate from messages.db)

**whatsmeow client configuration:**
```go
// PairClientType for device name shown on WhatsApp
client.Store.Platform = "GOWA CLI"

// Disable auto-reconnect (we manage reconnection ourselves)
// Use history sync to populate local msgstore on first pair
```

**Acceptance Criteria:**
- [ ] `go build` compiles with whatsmeow and modernc.org/sqlite
- [ ] Can connect to WhatsApp with an existing session
- [ ] Can send text messages, images, and files
- [ ] Can receive messages via event handler callbacks
- [ ] Session persists between process restarts (session.db)
- [ ] File permissions 0600 on session.db
- [ ] `parseJID` correctly handles both phone numbers and JID strings
- [ ] Graceful disconnect on context cancellation
- [ ] Error wrapping follows CLIError patterns

**Implementation Notes:**
- whatsmeow requires `GetQRChannel()` to be called BEFORE `Connect()` for QR pairing
- For phone pairing, call `Connect()` first, wait for the first QR event, then call `PairPhone()`
- Image/file sending requires uploading media first via `client.Upload()`, then sending the message with the upload response
- All whatsmeow errors should be wrapped into CLIError types for consistent error handling

**whatsmeow Issues to Watch:**

| Issue | Impact | Action |
|---|---|---|
| #1081 (tctoken lifecycle) | Fixes Error 463 — messages silently not delivered to some contacts | **Upgrade immediately when merged** |
| #1027 (PN-to-LID migration) | Messages appear "delivered" but never seen by recipient | Log per-device encryption success; don't trust receipts alone |
| #810 (account risk warning) | Accounts warned/banned even with low volume | Anti-ban measures (US-P3-008) are critical |
| #964 (nil SenderChainKey panic) | Crashes the process | `recover()` in all goroutines (see Goroutine Safety above) |
| #1085 (data race in FrameSocket) | Race condition during reconnect | Run with `-race` during development |

---

### US-P3-002: Message Store (SQLite)

**As a developer, I want a local SQLite database for messages, chats, and contacts so that the CLI can query history without being connected to WhatsApp.**

**Package:** `internal/msgstore/`

**SQLite Database:** `~/.config/gowa/messages.db` (separate from whatsmeow's session.db)

**Schema** (embedded via `//go:embed schema.sql`):

```sql
-- Messages table
CREATE TABLE IF NOT EXISTS messages (
    id TEXT NOT NULL,                 -- WhatsApp message ID (from events.Message.Info.ID)
    chat_jid TEXT NOT NULL,           -- chat JID (user or group)
    sender_jid TEXT NOT NULL,         -- sender JID (same as chat_jid for 1:1)
    timestamp INTEGER NOT NULL,       -- Unix timestamp (seconds)
    type TEXT NOT NULL,               -- text, image, video, audio, document, sticker, location, contact
    text TEXT,                        -- message text or caption
    media_type TEXT,                  -- MIME type for media messages
    media_path TEXT,                  -- local file path if downloaded (future use)
    is_from_me INTEGER NOT NULL DEFAULT 0,
    is_read INTEGER NOT NULL DEFAULT 0,
    reply_to TEXT,                    -- replied message ID (if reply)
    raw_json TEXT,                    -- full event as JSON for future use/debugging
    PRIMARY KEY (id, chat_jid),
    FOREIGN KEY (chat_jid) REFERENCES chats(jid)
);

-- Chats table
CREATE TABLE IF NOT EXISTS chats (
    jid TEXT PRIMARY KEY,             -- chat JID
    name TEXT,                        -- display name (push_name for users, subject for groups)
    is_group INTEGER NOT NULL DEFAULT 0,
    last_msg_timestamp INTEGER,       -- timestamp of last message
    last_msg_preview TEXT,            -- first 100 chars of last message
    unread_count INTEGER NOT NULL DEFAULT 0,
    archived INTEGER NOT NULL DEFAULT 0,
    pinned INTEGER NOT NULL DEFAULT 0,
    muted_until INTEGER NOT NULL DEFAULT 0
);

-- Contacts table
CREATE TABLE IF NOT EXISTS contacts (
    jid TEXT PRIMARY KEY,
    push_name TEXT,                   -- name set by the contact
    full_name TEXT,                   -- full name from address book
    business_name TEXT,               -- business profile name
    phone TEXT                        -- phone number extracted from JID
);

-- Indexes for query performance
CREATE INDEX IF NOT EXISTS idx_messages_chat_ts ON messages(chat_jid, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_messages_unread ON messages(chat_jid, is_read) WHERE is_read = 0;
CREATE INDEX IF NOT EXISTS idx_chats_unread ON chats(unread_count) WHERE unread_count > 0;
CREATE INDEX IF NOT EXISTS idx_chats_last_msg ON chats(last_msg_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_contacts_phone ON contacts(phone);

-- FTS5 for full-text search (optional, graceful fallback to LIKE)
CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
    text,
    content=messages,
    content_rowid=rowid
);

-- Trigger to keep FTS in sync
CREATE TRIGGER IF NOT EXISTS messages_fts_insert AFTER INSERT ON messages BEGIN
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;

CREATE TRIGGER IF NOT EXISTS messages_fts_delete AFTER DELETE ON messages BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES('delete', old.rowid, old.text);
END;

CREATE TRIGGER IF NOT EXISTS messages_fts_update AFTER UPDATE ON messages BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES('delete', old.rowid, old.text);
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;
```

> **v1 Simplification:** FTS5 is deferred to Phase 3.1. Use `LIKE` queries for text search in v1. The schema includes FTS5 definitions for reference but implementation should use simple LIKE queries initially.

**Interface:**

```go
// internal/msgstore/store.go

type MsgStore struct {
    db     *sql.DB
    dbPath string
    hasFTS bool  // true if FTS5 is available
}

func NewMsgStore(dbPath string) (*MsgStore, error)
func (s *MsgStore) Close() error
func (s *MsgStore) Migrate() error  // apply schema.sql

// internal/msgstore/messages.go

type Message struct {
    ID         string `json:"id"`
    ChatJID    string `json:"chat_jid"`
    SenderJID  string `json:"sender_jid"`
    Timestamp  int64  `json:"timestamp"`
    Type       string `json:"type"`
    Text       string `json:"text,omitempty"`
    MediaType  string `json:"media_type,omitempty"`
    MediaPath  string `json:"media_path,omitempty"`
    IsFromMe   bool   `json:"is_from_me"`
    IsRead     bool   `json:"is_read"`
    ReplyTo    string `json:"reply_to,omitempty"`
}

func (s *MsgStore) SaveMessage(msg *Message) error
func (s *MsgStore) GetMessages(chatJID string, limit int, before int64) ([]*Message, error)
func (s *MsgStore) SearchMessages(query string, limit int) ([]*Message, error)

// internal/msgstore/chats.go

type Chat struct {
    JID              string `json:"jid"`
    Name             string `json:"name"`
    IsGroup          bool   `json:"is_group"`
    LastMsgTimestamp int64  `json:"last_msg_timestamp,omitempty"`
    LastMsgPreview   string `json:"last_msg_preview,omitempty"`
    UnreadCount      int    `json:"unread_count"`
    Archived         bool   `json:"archived"`
    Pinned           bool   `json:"pinned"`
    MutedUntil       int64  `json:"muted_until,omitempty"`
}

func (s *MsgStore) UpsertChat(chat *Chat) error
func (s *MsgStore) GetChats(limit int) ([]*Chat, error)
func (s *MsgStore) GetUnreadChats() ([]*Chat, error)
func (s *MsgStore) MarkChatRead(chatJID string) error
func (s *MsgStore) IncrementUnread(chatJID string) error
func (s *MsgStore) UpdateLastMessage(chatJID string, timestamp int64, preview string) error

// internal/msgstore/contacts.go

type Contact struct {
    JID          string `json:"jid"`
    PushName     string `json:"push_name,omitempty"`
    FullName     string `json:"full_name,omitempty"`
    BusinessName string `json:"business_name,omitempty"`
    Phone        string `json:"phone,omitempty"`
}

func (s *MsgStore) UpsertContact(contact *Contact) error
func (s *MsgStore) GetContacts(limit int) ([]*Contact, error)
func (s *MsgStore) SearchContacts(query string, limit int) ([]*Contact, error)
```

**UPSERT Strategy (from whatsapp-cli validation):**
- Use `INSERT ... ON CONFLICT(id, chat_jid) DO UPDATE SET` with `COALESCE` for preserving non-empty values
- Message metadata arrives incrementally (history sync provides partial data, real-time events fill gaps)
- Chat name UPSERT must avoid overwriting friendly names with raw JIDs

**SQLite Configuration:**
```go
// On database open:
db.Exec("PRAGMA journal_mode=WAL")       // WAL for concurrent read/write
db.Exec("PRAGMA busy_timeout=5000")       // 5s busy timeout
db.Exec("PRAGMA foreign_keys=ON")
db.Exec("PRAGMA synchronous=NORMAL")      // Good balance of safety/speed
db.SetMaxOpenConns(1)                      // SQLite doesn't benefit from multiple connections
```

**FTS5 Fallback:**
```go
// In NewMsgStore, after applying schema:
// Test if FTS5 is available by querying messages_fts
// If it fails (e.g., SQLite compiled without FTS5), set s.hasFTS = false
// SearchMessages uses FTS5 when available, LIKE '%query%' as fallback
```

**Acceptance Criteria:**
- [ ] SQLite DB created at `~/.config/gowa/messages.db` on first use
- [ ] Schema applied via embedded `schema.sql` (go:embed)
- [ ] CRUD operations work for messages, chats, contacts
- [ ] SaveMessage is idempotent (INSERT OR REPLACE keyed by message ID)
- [ ] UpsertChat correctly merges with existing data
- [ ] FTS5 search works when available
- [ ] Fallback to `LIKE '%query%'` when FTS5 is unavailable
- [ ] File permissions 0600 on messages.db
- [ ] WAL mode enabled for concurrent access from daemon + potential future reads
- [ ] Close() properly closes the database connection
- [ ] Unit tests with in-memory SQLite (`:memory:`)

**History Sync Integration (from whatsmeow deep dive):**

History sync arrives via `events.HistorySync` with `Data.Conversations[]` containing `Messages[]`. Each message is a `WebMessageInfo` that must be parsed via `client.ParseWebMessage(chatJID, webMsg)` to get a standard `events.Message`.

**Sync types and when they fire:**

| Type | When | Volume |
|------|------|--------|
| `INITIAL_BOOTSTRAP` | First pairing | Recent messages, arrives in chunks |
| `FULL` | After bootstrap | Older messages, can take minutes to hours |
| `RECENT` | On reconnect | Missed messages only |
| `ON_DEMAND` | Manual request via `BuildHistorySyncRequest()` | Specific chat, up to 50 msgs per request |
| `PUSH_NAME` | During sync | Contact names only, no messages |

**Critical implementation details:**
1. History sync arrives in **chunks** (`ChunkOrder` field). Process sequentially, track `Progress` (0-100%).
2. **Media keys EXPIRE** — WhatsApp media URLs are temporary. Download media ASAP during sync or the URLs return 404 later. Use `client.Download(ctx, mediaMsg)` which handles re-fetching.
3. **Full history sync is NOT re-requestable** after initial pairing. Only per-chat on-demand requests (`BuildHistorySyncRequest`) are available afterward.
4. Use `ParseWebMessage()` to convert `WebMessageInfo` → `events.Message` for uniform processing between real-time and history sync messages.
5. **UPSERT is mandatory** — same message can arrive from both history sync (partial metadata) and real-time event (full metadata). Use `INSERT ON CONFLICT DO UPDATE` with `COALESCE` to merge data.
6. The `historySyncNotifications` channel has a buffer of 32. Processing must not block or messages will be lost.

**Message type extraction pattern:**
```go
msg := evt.Message
switch {
case msg.GetConversation() != "":           // Simple text
case msg.GetExtendedTextMessage() != nil:   // Text with links/mentions
case msg.GetImageMessage() != nil:          // Image
case msg.GetVideoMessage() != nil:          // Video
case msg.GetDocumentMessage() != nil:       // Document/file
case msg.GetAudioMessage() != nil:          // Audio (check .GetPTT() for voice note)
case msg.GetStickerMessage() != nil:        // Sticker
case msg.GetContactMessage() != nil:        // Contact card
case msg.GetLocationMessage() != nil:       // Location
case msg.GetReactionMessage() != nil:       // Reaction (emoji)
}
```

---

### US-P3-003: QR Pairing + Phone Pairing

**As a user, I want to pair my WhatsApp account using QR code or phone number so that the CLI can access my messages.**

**New command:** `cmd/pair.go`

**Command definition:**
```
gowa pair [flags]

Flags:
  --phone string    Pair via phone number (e.g., +5511999999999)
  --qr-file string  Also save QR code as PNG image to this path
  --force           Force re-pairing even if already paired
  --json            Output in JSON format (inherited)
  --quiet           Minimal output (inherited)
```

**Method 1 - QR Code (default, no flags):**
```bash
$ gowa pair
Scan this QR code with WhatsApp:
  WhatsApp > Settings > Linked Devices > Link a Device

  [QR CODE DISPLAYED IN TERMINAL]

  QR refreshes in 20s... (1/8)

Paired successfully!
  JID: 5511999999999@s.whatsapp.net
  Session saved to: ~/.config/gowa/session.db
```

```bash
$ gowa pair --qr-file /tmp/qr.png
# Same as above, but also writes QR as PNG to /tmp/qr.png
# Useful for terminals that cannot render Unicode QR
```

**Method 2 - Phone Pairing Code:**
```bash
$ gowa pair --phone +5511999999999
Link using this code:

  A3K9-BWLM

  On your phone: WhatsApp > Linked Devices > Link with phone number
  Enter the code above when prompted.

  Waiting for pairing... (timeout: 120s)

Paired successfully!
  JID: 5511999999999@s.whatsapp.net
```

**JSON output** (for agent consumption):
```bash
$ gowa pair --json
# Emits one JSON object per line to stdout:
{"event": "qr", "code": "2@ABC...", "attempt": 1, "max_attempts": 8}
{"event": "qr", "code": "2@DEF...", "attempt": 2, "max_attempts": 8}
{"event": "paired", "jid": "5511999999999@s.whatsapp.net"}

$ gowa pair --phone +5511999999999 --json
{"event": "code", "code": "A3K9-BWLM", "phone": "+5511999999999"}
{"event": "paired", "jid": "5511999999999@s.whatsapp.net"}
```

**Already paired behavior:**
```bash
$ gowa pair
Already paired as 5511999999999@s.whatsapp.net
Use --force to re-pair with a different account.

$ gowa pair --force
# Logs out current session, then starts QR flow
```

**Implementation details:**

1. QR Flow:
   - Call `GetQRChannel(ctx)` BEFORE `Connect(ctx)`
   - Loop over QR channel items:
     - On QR code: render with `qrterminal.GenerateHalfBlock()` to stderr
     - On success: print success message, break
     - On timeout: print timeout message, exit 1
   - QR rendered to stderr so JSON events go to stdout cleanly
   - If `--qr-file` set, also write QR as PNG via `go-qrcode.WriteFile()`
   - whatsmeow QR timing: first code valid ~60s, subsequent ~20s each, ~8 codes total (~160s window)

2. Phone Flow:
   - Call `Connect(ctx)` and wait for first QR event
   - Call `PairPhone(ctx, phone)` which returns the 8-char code
   - Display code, wait for pairing confirmation via event
   - Timeout: 120 seconds

3. Both flows:
   - Set `PairClientType` to `PairClientChrome` with display name "GOWA CLI"
   - Save session to `~/.config/gowa/session.db`
   - On first pair, trigger initial history sync (handled by events.go)
   - Daemon must NOT be running during pairing (pairing starts its own whatsmeow client)

**Acceptance Criteria:**
- [ ] QR code displays in terminal using half-block Unicode characters
- [ ] QR refreshes automatically (8 attempts, ~160s total window)
- [ ] Phone pairing shows 8-character code and waits for confirmation
- [ ] Session persists after pairing (verified by subsequent `gowa daemon start`)
- [ ] `gowa pair` when already paired shows "Already paired" message
- [ ] `gowa pair --force` re-pairs successfully
- [ ] `--json` mode outputs one JSON event per line to stdout
- [ ] `--qr-file` generates valid PNG file
- [ ] Works from Claude Code terminal (half-block QR renders in VS Code terminal)
- [ ] Daemon is stopped if running before pairing starts
- [ ] Exit code 1 on timeout, exit code 0 on success

**QR Code Timing (from whatsmeow source):**

`GetQRChannel()` MUST be called BEFORE `Connect()`. It returns a buffered channel (size 8) of `QRChannelItem`:
- First QR code: **60 seconds** display time
- Subsequent QR codes: **20 seconds** each
- Typically **6 QR codes** = ~160 seconds total before timeout
- Terminal events: `"success"`, `"timeout"`, `"error"`, `"client-outdated"`, `"scanned-without-multidevice"`

```go
qrChan, _ := client.GetQRChannel(ctx)
err := client.Connect()

for evt := range qrChan {
    switch evt.Event {
    case "code":
        qrterminal.GenerateHalfBlock(evt.Code, qrterminal.M, os.Stderr)
    case "success":
        return nil // Paired!
    case "timeout":
        return fmt.Errorf("QR pairing timed out after ~160 seconds")
    }
}
```

**Phone Pairing (PairPhone) Details:**

`PairPhone()` must be called AFTER `Connect()` and after receiving the first QR event. Parameters:
```go
code, err := client.PairPhone(ctx, phoneNumber, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
// code = "XXXX-XXXX" (8-char linking code)
// User enters this code on WhatsApp phone app → Settings → Linked Devices → Link with Phone Number
```

The `PairClientChrome` constant makes the linked device appear as "Chrome" in WhatsApp's linked devices list. This is the recommended disguise for unofficial clients.

**Session Check After Pairing:**
- `client.Store.ID == nil` → needs pairing
- `client.Store.ID != nil` → already paired, just call `ConnectContext(ctx)`
- Session is auto-persisted by whatsmeow's sqlstore — no manual save needed
- `Disconnect()` closes WebSocket but preserves session
- `Logout()` sends unlink IQ + deletes local session

**Auto-reconnect behavior:**
- Enabled by default with exponential backoff (N * 2 seconds)
- Keepalive pings every 20-30 seconds with 10-second response deadline
- Force reconnect after 3 minutes of keepalive failures
- Does NOT auto-reconnect after: explicit Disconnect(), Logout(), or PermanentDisconnect events (ban, outdated, device removed)

---

### US-P3-004: Daemon Process Management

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

---

### US-P3-005: Auto-Start Daemon from CLI

> **⚠️ DEFERRED TO PHASE 3.1** — Auto-start adds complexity and edge cases (10s timeout, fallback chains, mode resolution). For v1, users run `gowa daemon start` manually. The daemon start message should clearly say: "Daemon started. It will auto-shutdown after 30min of inactivity."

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

---

### US-P3-006: Adapt Send Commands for Dual Mode

**As a developer, I want send commands to work in all three modes (daemon, on-demand, REST) transparently.**

**New interface:** `Messenger`

```go
// This interface can live in internal/service/messenger.go or cmd/messenger.go

type Messenger interface {
    SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error)
    SendImage(ctx context.Context, to, file, caption string) (*SendResult, error)
    SendFile(ctx context.Context, to, file string) (*SendResult, error)
    io.Closer  // Required for DirectMessenger disconnect and DaemonMessenger socket cleanup
}

// SendResult is the unified result struct
type SendResult struct {
    MessageID string `json:"message_id"`
    Timestamp int64  `json:"timestamp,omitempty"`
    Status    string `json:"status"`
}
```

**Three implementations:**

```go
// 1. DaemonMessenger - sends via Unix socket JSON-RPC
type DaemonMessenger struct {
    client *daemon.Client
}

// Sends JSON-RPC to daemon socket:
// {"jsonrpc": "2.0", "method": "send.text", "params": {"to": "...", "message": "..."}, "id": 1}
// Daemon handles rate limiting, audit logging, typing indicators internally

// 2. DirectMessenger - uses WaClient directly (on-demand mode)
type DirectMessenger struct {
    waClient *whatsapp.WaClient
}

// Connects whatsmeow on first call, disconnects on Close()
// Rate limiting enforced locally (safety.CheckAndRecordSend)
// Audit logging enforced locally (safety.LogSendOperation)
// Typing indicator sent before message if configured

// 3. RESTMessenger - existing HTTP client (backward compat)
type RESTMessenger struct {
    service *service.SendService  // existing Phase 2 SendService
}

// Wraps existing service.SendService with Messenger interface
// No changes to HTTP client behavior
```

**Factory function:**
```go
func NewMessenger(ctx *RunContext) Messenger {
    switch ctx.Mode {
    case ModeDaemon:
        return &DaemonMessenger{client: ctx.Daemon}
    case ModeOnDemand:
        return &DirectMessenger{waClient: ctx.WaClient}
    case ModeREST:
        return &RESTMessenger{service: service.NewSendService(ctx.Client)}
    }
}
```

**Changes to cmd/send.go:**

The `sendTextCmd.RunE`, `sendImageCmd.RunE`, and `sendFileCmd.RunE` functions change from:
```go
svc := service.NewSendService(runCtx.Client)
result, err := svc.Text(phone, message, reply)
```
to:
```go
messenger := NewMessenger(runCtx)
result, err := messenger.SendText(cmd.Context(), phone, message, reply)
```

**All existing features preserved:**
- `--dry-run` still validates without sending (before messenger dispatch)
- `--to-file` batch sending still works (loop over recipients with delay)
- Rate limiter enforced in all modes (daemon enforces internally, direct/REST use existing safety package)
- Audit log works in all modes
- Safety validations (phone, file path, file extension) run before mode dispatch
- Risk acknowledgment (`--accept-risk`) checked before mode dispatch

**Batch delay change:**
```go
// Phase 2: fixed 2s delay
const batchDelay = 2 * time.Second

// Phase 3: randomized delay (anti-ban measure)
// Uses config: batch_delay_min_ms (default 1000) and batch_delay_max_ms (default 5000)
func randomBatchDelay(cfg *config.Config) time.Duration {
    min := cfg.GetInt("batch_delay_min_ms")
    max := cfg.GetInt("batch_delay_max_ms")
    return time.Duration(min+rand.Intn(max-min)) * time.Millisecond
}
```

**Acceptance Criteria:**
- [ ] `gowa send text --to X "Hello"` works in daemon mode
- [ ] `gowa send text --to X "Hello"` works in on-demand mode
- [ ] `gowa send text --to X "Hello" --api-url http://server:3000` works in REST mode
- [ ] `gowa send image` and `gowa send file` work in all three modes
- [ ] `--dry-run` works in all three modes (no messenger involved)
- [ ] `--to-file` batch sending works with randomized delays
- [ ] Rate limiter enforced in all modes
- [ ] Audit log records in all modes
- [ ] Safety validations run before mode dispatch
- [ ] Error handling consistent across modes (CLIError types preserved)

---

### US-P3-007: Adapt Chat Commands for Local SQLite

> **⚠️ DEFERRED TO PHASE 3.1** — Chat enhancements (FTS5 search, `chat read`, `chat search`, unread tracking) are valuable but not MVP. For v1, existing `chat list` and `chat messages` commands work via the Messenger/daemon interface. Local SQLite queries for offline access come in Phase 3.1.

**As a user, I want to query my chat history from local storage so that I can see messages instantly without server round-trips.**

**New and modified subcommands:**

```bash
gowa chat list                              # List all chats (local SQLite)
gowa chat list --unread                     # Only chats with unread messages
gowa chat list --limit 20                   # Limit results
gowa chat list --search "john"              # Search by chat name

gowa chat messages <jid>                    # Messages from a chat
gowa chat messages <jid> --limit 50         # Limit messages
gowa chat messages <jid> --since 2026-03-19T00:00:00Z
gowa chat messages <jid> --until 2026-03-19T23:59:59Z
gowa chat messages <jid> --search "keyword" # Search within chat

gowa chat read <jid>                        # NEW: Mark chat as read
gowa chat search "keyword"                  # NEW: Full-text search across ALL chats
gowa chat search "keyword" --limit 20       # Limit search results
```

**Chat query abstraction** (similar to Messenger pattern):

```go
type MessageQuery struct {
    JID    string
    Limit  int
    Since  string
    Until  string
    Search string
}

type ChatQuerier interface {
    GetMessages(ctx context.Context, q MessageQuery) ([]*Message, error)
    GetChats(ctx context.Context, limit int, unreadOnly bool) ([]*Chat, error)
    SearchMessages(ctx context.Context, query string, limit int) ([]*Message, error)
}

// DaemonChatQuerier - queries daemon via socket
// DirectChatQuerier - queries local SQLite directly (on-demand mode)
// RESTChatQuerier   - existing HTTP client (backward compat)
```

**New subcommands to add:**

```go
// cmd/chat.go additions

var chatReadCmd = &cobra.Command{
    Use:   "read <jid>",
    Short: "Mark chat as read",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        querier := NewChatQuerier(runCtx)
        if err := querier.MarkRead(args[0]); err != nil {
            return err
        }
        return runCtx.Formatter.FormatSingle(map[string]string{
            "jid":    args[0],
            "status": "read",
        })
    },
}

var chatSearchCmd = &cobra.Command{
    Use:   "search <query>",
    Short: "Full-text search across all chats",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        limit, _ := cmd.Flags().GetInt("limit")
        querier := NewChatQuerier(runCtx)
        messages, err := querier.SearchMessages(args[0], limit)
        if err != nil {
            return err
        }
        return runCtx.Formatter.Format(messages, []output.Column{
            {Name: "CHAT", Field: "chat_jid"},
            {Name: "FROM", Field: "sender_jid"},
            {Name: "TEXT", Field: "text"},
            {Name: "TIME", Field: "timestamp"},
        })
    },
}
```

**Modify existing chatListCmd:**
- Add `--unread` flag
- In daemon/on-demand mode: query local SQLite
- In REST mode: use existing HTTP client (unchanged behavior)

**Output format for chat list (table mode):**
```
JID                          NAME            LAST MESSAGE         UNREAD  TIME
5511999999999@s.whatsapp.net John Smith      Hey, how are you?    3       2m ago
5511888888888@s.whatsapp.net Jane Doe        See you tomorrow     0       1h ago
120363...@g.us               Team Group      Meeting at 3pm       12      30m ago
```

**Output format for chat messages (table mode):**
```
ID       FROM          TYPE  TEXT                          TIME
ABC123   5511999...    text  Hello, how are you?           2026-03-19 10:30
DEF456   me            text  I'm good, thanks!             2026-03-19 10:31
GHI789   5511999...    image [Image] Check this out         2026-03-19 10:32
```

**Acceptance Criteria:**
- [ ] `gowa chat list` shows chats with name, last message, unread count, relative timestamp
- [ ] `gowa chat list --unread` filters to chats with unread > 0
- [ ] `gowa chat messages <jid>` shows messages with sender, type, text, timestamp
- [ ] `gowa chat read <jid>` marks chat as read locally AND on WhatsApp (via daemon)
- [ ] `gowa chat search "keyword"` performs FTS5 search across all chats
- [ ] FTS5 fallback to LIKE when unavailable
- [ ] All commands support `--json` and `--quiet` output
- [ ] Works offline (queries local SQLite even when WhatsApp is disconnected)
- [ ] REST mode falls back to existing HTTP behavior
- [ ] Relative timestamps in table mode (2m ago, 1h ago, yesterday, 2026-03-18)

---

### US-P3-008: Safety - Anti-Ban Measures

**As a user, I want built-in safety measures to minimize the risk of WhatsApp account bans.**

**Context:** WhatsApp detects automation through several signals: rapid connection/disconnection, no typing indicators, fixed-interval messaging, parallel sessions. Phase 3 must actively mitigate these risks.

**Measure 1: Single-instance file lock**
```go
// internal/daemon/lock.go
// Prevents concurrent whatsmeow sessions (multiple sessions = device kick = ban risk)
// Uses gofrs/flock on ~/.config/gowa/daemon.lock
// Lock acquired by daemon on start, held until shutdown
// gowa pair also acquires lock (stops daemon first if running)
// On-demand mode acquires lock for duration of operation
```

**Measure 2: Typing indicators**
```go
// Before sending text messages, send "composing" presence
// Duration: configurable (default 1500ms, config key: typing_delay_ms)
// Only for text messages (not images/files — WhatsApp doesn't show typing for media)
// Configurable: typing_indicator: true/false (default true)

func (d *DaemonMessenger) SendText(ctx context.Context, to, message, replyTo string) (*SendResult, error) {
    if cfg.GetBool("typing_indicator") {
        d.waClient.SendPresence(ctx, to, true)  // composing=true
        delay := cfg.GetDuration("typing_delay_ms")
        time.Sleep(delay)
        d.waClient.SendPresence(ctx, to, false) // composing=false
    }
    return d.waClient.SendText(ctx, to, message, replyTo)
}
```

**Measure 3: Randomized batch delays**
```go
// Batch sends (--to-file) use random delay between messages
// Default: 1000-5000ms (config: batch_delay_min_ms, batch_delay_max_ms)
// Replaces fixed 2s delay from Phase 2
```

**Measure 4: Exponential backoff on connection failure**
```go
// internal/whatsapp/client.go
// On disconnect/connection failure:
//   attempt 1: wait 2s
//   attempt 2: wait 5s
//   attempt 3: wait 15s
//   attempt 4: wait 30s
//   attempt 5: wait 60s
//   attempt 6+: wait 5min (max)
// Add 0-20% jitter to each wait
// Config: reconnect_max_attempts (default 10), reconnect_backoff_max (default 5m)
```

**Measure 5: Circuit breaker**
```go
// After 5 consecutive connection failures within 30 minutes:
//   - Stop reconnection attempts
//   - Log warning: "Circuit breaker triggered: too many connection failures"
//   - Wait 30 minutes before next attempt
//   - Expose status via daemon.status RPC
// This prevents aggressive reconnection loops that WhatsApp interprets as abuse
```

**Measure 6: Session health monitoring**
```go
// Monitor for events that indicate account risk:
//   - events.StreamError (especially "conflict" = another device connected)
//   - events.TemporaryBan (WhatsApp explicitly warns about rate limiting)
//   - Unexpected disconnects in rapid succession
// On detection:
//   - Log warning to daemon.log
//   - Include in daemon.status output
//   - Optionally emit to stderr on next CLI command
```

**Measure 7: Preserve existing rate limiter**
```go
// Keep 3/min, 30/hr, 200/day from Phase 2
// In daemon mode: rate limit check happens inside daemon server before dispatching send
// In on-demand mode: rate limit check happens in DirectMessenger
// In REST mode: existing behavior (check in HTTP client.do())
```

**Machine-parseable rate limit errors:**
Rate limit error responses MUST include a numeric `retry_after_seconds` field:
```json
{
  "type": "rate_limit",
  "code": 6,
  "message": "Rate limit exceeded (30/hour). Wait 45 seconds.",
  "recovery": "Wait 45 seconds before sending again, or check limits with: gowa send text --dry-run",
  "retry_after_seconds": 45
}
```
This allows AI agents to programmatically wait the correct duration instead of parsing human-readable text.

**Measure 8: Never auto-reconnect aggressively**
```go
// When WhatsApp sends a disconnect signal:
//   - If code 503 (service unavailable): backoff + retry
//   - If code 408 (timeout): immediate retry once, then backoff
//   - If code 401 (unauthorized): session expired, stop and alert user
//   - If code 409 (conflict): another device took over, stop and alert
// Never retry more than reconnect_max_attempts per session
```

**New config keys:**
```yaml
# ~/.config/gowa/config.yaml
daemon_idle_timeout: 30m       # auto-shutdown after no CLI activity (0 = never)
typing_indicator: true          # send "typing..." before text messages
typing_delay_ms: 1500           # duration of typing indicator (ms)
batch_delay_min_ms: 1000        # minimum delay between batch messages (ms)
batch_delay_max_ms: 5000        # maximum delay between batch messages (ms)
reconnect_max_attempts: 10      # max consecutive reconnection attempts
reconnect_backoff_max: 5m       # max backoff duration between reconnects
```

All config keys also available as environment variables with `GOWA_` prefix:
- `GOWA_DAEMON_IDLE_TIMEOUT=30m`
- `GOWA_TYPING_INDICATOR=true`
- `GOWA_TYPING_DELAY_MS=1500`
- `GOWA_BATCH_DELAY_MIN_MS=1000`
- `GOWA_BATCH_DELAY_MAX_MS=5000`
- `GOWA_RECONNECT_MAX_ATTEMPTS=10`
- `GOWA_RECONNECT_BACKOFF_MAX=5m`

**Community-Validated Anti-Ban Intelligence (from whatsmeow discussions/issues):**

**Key insight: Ban detection is BEHAVIORAL, not volume-based.** One user sent 1,000 messages to themselves without any ban. Another got banned sending 30 messages to non-contacts with 30-second delays. The distinction is WHO you message, not HOW MANY.

**Validated ban triggers (ranked by risk):**

| Trigger | Risk | Source |
|---------|------|--------|
| Messaging numbers NOT in recipient's contacts | CRITICAL | Discussion #199 |
| Same message body to many recipients | HIGH | Discussion #199, issue #810 |
| Creating groups with non-contacts | HIGH | TempBanReason code 103 |
| Being blocked by multiple recipients | HIGH | TempBanReason code 102 |
| Using VoIP/virtual numbers | HIGH | Issue #14 |
| Just being connected idle (no sends) | LOW but reported | Issue #810 |

**Validated safe patterns:**
1. **Only respond to incoming messages** — never initiate to non-contacts
2. **Let the other party message first** — dramatically reduces ban risk
3. **Meta Verified** on business accounts reportedly stops warnings
4. **Single known recipient** at high volume is safe (internal use case)

**TLS Fingerprinting Risk (discussion #1088):**
Go's `crypto/tls` produces a detectable "Go signature" in TLS handshakes. Community is discussing using uTLS to impersonate Chrome's TLS fingerprint. Not yet implemented in mainline whatsmeow. **Monitor this discussion** — if WhatsApp starts fingerprinting TLS, this becomes a critical issue.

**tctoken Monitoring (issue #1081):**
whatsmeow's tctoken (privacy token) implementation is incomplete. Issue #1081 implements full lifecycle (bucket expiration, proactive fetch, issuance). Without this fix, Error 463 can silently prevent message delivery to specific contacts. **Upgrade whatsmeow immediately when #1081 merges.**

**Additional anti-ban measure for daemon:**
```go
// On daemon connect, set presence to "unavailable" to avoid detection
// as an always-online bot and to preserve phone notifications
client.SendPresence(types.PresenceUnavailable)
```

**Acceptance Criteria:**
- [ ] File lock prevents concurrent whatsmeow instances
- [ ] Typing indicator sent before text messages (configurable)
- [ ] Batch sends use randomized delay (not fixed 2s)
- [ ] Connection failures trigger exponential backoff with jitter
- [ ] Circuit breaker activates after 5 consecutive failures
- [ ] Session health events logged and reported
- [ ] Existing rate limiter (3/min, 30/hr, 200/day) enforced in all modes
- [ ] All config options work via config.yaml and GOWA_ env vars
- [ ] `gowa daemon status` shows circuit breaker state and health warnings
- [ ] On-demand mode acquires and releases file lock per operation

---

## Implementation Phases

### Phase A: Foundation (sequential, ~4-6 hours)

Execute in order (each step depends on the previous):

| Step | Story | Task | Description |
|------|-------|------|-------------|
| A1 | US-P3-001 | Add dependencies | `go get go.mau.fi/whatsmeow modernc.org/sqlite github.com/mdp/qrterminal/v3 github.com/skip2/go-qrcode` |
| A2 | US-P3-001 | Create `internal/whatsapp/` | client.go, session.go - NewWaClient, Connect, Disconnect, Send* |
| A3 | US-P3-002 | Create `internal/msgstore/` | store.go, schema.sql, messages.go, chats.go, contacts.go |
| A4 | US-P3-001 | Create `internal/whatsapp/events.go` | Event handler wiring message events to msgstore |
| A5 | US-P3-003 | Create `internal/whatsapp/qr.go` | QR terminal display, PNG export, PairPhone |
| A6 | US-P3-003 | Create `cmd/pair.go` | gowa pair command with QR + phone pairing |
| A7 | - | Manual test | `gowa pair` + on-demand send via direct whatsmeow |

**Milestone A:** Can pair WhatsApp and send a message directly via whatsmeow (no daemon yet).

### Phase B: Daemon (sequential, ~4-5 hours)

| Step | Story | Task | Description |
|------|-------|------|-------------|
| B1 | US-P3-004 | Create `internal/daemon/lock.go` | Single-instance file lock |
| B2 | US-P3-004 | Create `internal/daemon/server.go` | Unix socket JSON-RPC 2.0 server |
| B3 | US-P3-004 | Create `internal/daemon/client.go` | Unix socket client |
| B4 | US-P3-004 | Create `internal/daemon/daemon.go` | Start/Stop/Status/IsRunning |
| B5 | US-P3-004 | Create `cmd/daemon.go` | gowa daemon start/stop/status/logs |
| B6 | US-P3-004 | Wire event handler to msgstore | Daemon saves incoming messages |
| B7 | - | Manual test | `gowa daemon start` + send via socket + query chat |

**Milestone B:** Daemon starts, connects to WhatsApp, receives messages, responds to CLI via socket.

### Phase C: Integration (can parallelize some tasks, ~3-4 hours)

> **Note:** US-P3-005 and US-P3-007 deferred to Phase 3.1

| Step | Story | Task | Description |
|------|-------|------|-------------|
| C1 | US-P3-005 | Modify `cmd/root.go` | Mode selection, --direct flag, RunContext changes |
| C2 | US-P3-006 | Create Messenger interface | DaemonMessenger, DirectMessenger, RESTMessenger |
| C3 | US-P3-006 | Modify `cmd/send.go` | Use Messenger interface, randomized batch delays |
| C4 | US-P3-007 | Modify `cmd/chat.go` | ChatQuerier interface, new subcommands (read, search) |
| C5 | US-P3-007 | Modify `cmd/device.go` | Dual-mode device status |
| C6 | US-P3-008 | Anti-ban measures | Typing indicators, backoff, circuit breaker |
| C7 | US-P3-008 | Modify `internal/config/config.go` | New config keys with defaults |
| C8 | - | Tests | Unit tests for msgstore, daemon client, Messenger implementations |
| C9 | - | Update docs | Update CLI help text, CLAUDE.md, API-REFERENCE.md |

**Milestone C:** All three modes work transparently. Full backward compatibility with REST API.

**MVP Scope (v1):** 6 stories — US-P3-001, 002, 003, 004, 006, 008
**Deferred (Phase 3.1):** US-P3-005 (auto-start), US-P3-007 (chat enhancements, FTS5)
**Total estimated effort:** 14-18 hours

---

## Non-Goals (Phase 3 does NOT include)

These are explicitly out of scope for this phase:

- **Media downloading/storage** - messages.media_path will remain empty; media content is not downloaded
- **Group management commands** - No create/join/leave/invite group commands
- **Status/stories** - No viewing or posting WhatsApp status updates
- **Voice/video calls** - Not supported by whatsmeow
- **End-to-end encrypted backup** - No backup/restore of message database
- **Multi-account support** - Single WhatsApp account per gowa installation
- **Web UI for QR** - QR only in terminal or PNG file, no web server
- **Message reactions/polls** - Not in scope for this phase
- **Contact sync from phone** - Contacts populated from incoming messages and history sync only
- **Windows support for Unix sockets** - Documented non-goal; Unix/macOS only in v1
- **FTS5 full-text search** - Deferred to Phase 3.1, use LIKE queries in v1
- **Auto-start daemon from CLI commands** - Deferred to Phase 3.1, manual `gowa daemon start` in v1
- **HTTP health endpoint for external monitoring** - Consider for Phase 3.1
- **Encryption at rest for messages.db** - Consider for Phase 3.1; session.db encryption is P0

---

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| WhatsApp account ban | **HIGH** | HIGH | Anti-ban measures (US-P3-008), rate limiter, typing indicators. **Note:** Risk is identical to Phase 2 — Evolution API also uses whatsmeow internally. Phase 3 does not increase ban risk. See `whatsapp-ban-risk-guide.md` for detailed analysis. Evidence: whatsmeow issue #810, Baileys issue #1869 (March 2026). |
| whatsmeow breaking changes | MEDIUM | MEDIUM | Pin to specific commit hash, test upgrades in isolation. whatsmeow uses pseudo-versions, not semver. |
| WhatsApp protocol changes | LOW | HIGH | whatsmeow maintainer (tulir) tracks protocol changes actively. Mautrix/Matrix ecosystem depends on it. |
| Session expiry during idle | MEDIUM | LOW | Daemon keeps persistent connection. Sessions last 7-20 days without activity. Auto-reconnect handles transient drops. |
| Binary size increase | LOW | LOW | Estimated 35-45MB raw (whatsmeow + protobuf + modernc.org/sqlite). 20-25MB stripped, 15-18MB with UPX. Acceptable for CLI distribution. |
| Single-maintainer risk (tulir) | LOW | HIGH | whatsmeow is used by the entire Mautrix/Matrix bridge ecosystem. Community incentive to maintain. 5,600+ stars, 290+ importers. |
| Platform risk (WhatsApp blocks all unofficial clients) | LOW | CRITICAL | **No true Plan B exists.** Both Phase 2 (GOWA server) and Phase 3 (embedded) depend on whatsmeow. Only escape: official WhatsApp Business Cloud API (paid, requires Meta business registration). Document as accepted risk. |

### Security Considerations (NEW)

**Session data protection:**
- `session.db` contains WhatsApp device keys and encryption tokens in plaintext SQLite
- File permissions: `0600` (owner-only read/write) — REQUIRED
- **P0 recommendation:** Consider SQLCipher or application-level AES-256 encryption for session.db
- If disk is compromised without encryption at rest, attacker gains full WhatsApp account access

**Unix socket security:**
- Socket file permissions: `0600` — only the owning user can connect
- **P0 recommendation:** Add shared-secret authentication: daemon writes random token to `~/.config/gowa/daemon.token` (0600), CLI sends token as first JSON-RPC field. This prevents other same-user processes from controlling WhatsApp
- Alternative: use `SO_PEERCRED` to verify connecting process UID/PID (Linux only)

**Daemon input validation:**
- **CRITICAL:** The daemon server MUST re-validate ALL inputs independently of the CLI
- Phone numbers, file paths, message lengths must be validated using `internal/safety/` package
- Never trust the socket client — treat it as an untrusted boundary

**Data retention:**
- `messages.db` grows indefinitely with no cleanup
- Recommendation: configurable `message_retention_days` (default: 90)
- Auto-delete messages older than threshold via periodic cleanup
- Future: `gowa data purge` command for manual cleanup

**Log content policy:**
- NEVER log message text content or cryptographic keys in `daemon.log`
- Log: operation types, JIDs, error codes, latencies, connection events
- Audit log (`audit.log`) already handles send operation recording

---

## Success Metrics

| Metric | Target | How to Verify |
|--------|--------|---------------|
| Zero external dependencies | No Docker, no server needed | `gowa pair && gowa send text` works on fresh machine with just the binary |
| Single binary | One file, no sidecar processes needed pre-deploy | `ls -la gowa` shows single file; `gowa daemon start` self-manages |
| First command latency (daemon auto-start) | < 5s | Time `gowa send text` when daemon is not running |
| Subsequent command latency (daemon running) | < 100ms | Time `gowa send text` with daemon running |
| All existing tests pass | 100% pass rate | `go test ./...` on Phase 3 branch |
| Backward compatible | `--api-url` still works | `gowa send text --api-url http://gowa:3000 --to X "test"` succeeds |
| Message storage works | Messages queryable offline | Send messages, stop daemon, `gowa chat messages` still works |
| Session stability | Daemon maintains connection for 24h+ without unexpected disconnects | Run daemon for 24h, check logs for disconnect/reconnect events |
| Agent zero-intervention workflow | `gowa pair` (one-time) then all commands work without human input | Script: pair once, then send 10 messages over 2 hours via agent |
| Ban rate | 0 bans during development and testing | Monitor WhatsApp for "account at risk" warnings during test phase |

---

## Testing Strategy

### Unit Tests

| Package | Test File | What to Test |
|---------|-----------|-------------|
| `internal/msgstore/` | `store_test.go` | CRUD operations, FTS5 search, FTS5 fallback, concurrent access, migrations |
| `internal/daemon/` | `client_test.go` | JSON-RPC serialization/deserialization, socket client |
| `internal/daemon/` | `lock_test.go` | File lock acquisition, stale PID detection |
| `internal/whatsapp/` | `client_test.go` | JID parsing, SendResult conversion (no live WhatsApp) |
| `cmd/` | `send_test.go` | Messenger interface mock, mode selection |

### Integration Tests (manual, with real WhatsApp)

| Test | Steps | Expected |
|------|-------|----------|
| Pair via QR | `gowa pair` | QR displays, scan works, session saved |
| Daemon lifecycle | `start → status → stop → status` | Running → stopped |
| Auto-start | `gowa send text` (no daemon) | Daemon starts, message sent |
| Batch send | `gowa send text --to-file list.txt "msg"` | Random delays between messages |
| Chat query | `gowa chat list --unread` | Shows chats with unread count |
| Backward compat | `gowa send text --api-url http://gowa:3000 --to X "msg"` | Uses REST API |

---

## Migration Guide (Phase 2 to Phase 3)

For users upgrading from Phase 2:

1. **No action required** if using `--api-url` - REST mode is fully backward compatible
2. **To switch to embedded mode:**
   - Stop GOWA Docker container: `docker stop gowa`
   - Run `gowa pair` to link WhatsApp directly
   - Remove `api_url` from `~/.config/gowa/config.yaml` (or set to default)
   - All commands work as before, but without Docker dependency
3. **New config keys** have sensible defaults; no configuration needed
4. **Breaking changes:** None. All existing commands, flags, and exit codes are preserved.

---

## Appendix A: whatsmeow Key Concepts

Reference for the development squad:

### Connection Flow
```
sqlstore.Container → whatsmeow.NewClient(deviceStore) → client.Connect() → WebSocket to WhatsApp
```

### Event System
```go
client.AddEventHandler(func(evt interface{}) {
    switch v := evt.(type) {
    case *events.Message:        // incoming message
    case *events.HistorySync:    // message history from phone
    case *events.PairSuccess:    // QR/phone pairing completed
    case *events.Connected:      // WebSocket connected
    case *events.Disconnected:   // WebSocket disconnected
    case *events.StreamReplaced: // another device took over
    case *events.TemporaryBan:   // rate limited by WhatsApp
    }
})
```

### Sending Messages
```go
// Text
msg := &waProto.Message{Conversation: proto.String("Hello")}
resp, err := client.SendMessage(ctx, recipientJID, msg)

// Image (requires upload first)
uploaded, err := client.Upload(ctx, imageBytes, whatsmeow.MediaImage)
msg := &waProto.Message{ImageMessage: &waProto.ImageMessage{
    URL:           proto.String(uploaded.URL),
    DirectPath:    proto.String(uploaded.DirectPath),
    MediaKey:      uploaded.MediaKey,
    FileEncSHA256: uploaded.FileEncSHA256,
    FileSHA256:    uploaded.FileSHA256,
    FileLength:    proto.Uint64(uint64(len(imageBytes))),
    Mimetype:      proto.String("image/jpeg"),
    Caption:       proto.String("caption"),
}}
resp, err := client.SendMessage(ctx, recipientJID, msg)

// Document (similar to image)
uploaded, err := client.Upload(ctx, fileBytes, whatsmeow.MediaDocument)
msg := &waProto.Message{DocumentMessage: &waProto.DocumentMessage{...}}
```

### QR Pairing
```go
qrChan, _ := cli.GetQRChannel(ctx)
err := cli.Connect()
for evt := range qrChan {
    if evt.Event == "code" {
        qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stderr)
    } else if evt.Event == "success" {
        break
    }
}
```

### Phone Pairing
```go
err := cli.Connect()
// Wait for QR event, then:
code, err := cli.PairPhone(phone, true, whatsmeow.PairClientChrome, "GOWA CLI")
fmt.Println("Code:", code) // User enters this on phone
// Wait for PairSuccess event
```

---

## Appendix B: JSON-RPC 2.0 Protocol Specification

All daemon IPC uses JSON-RPC 2.0 over Unix domain sockets.

### Request Format
```json
{
    "jsonrpc": "2.0",
    "method": "send.text",
    "params": {
        "to": "5511999999999",
        "message": "Hello World",
        "reply_to": ""
    },
    "id": 1
}
```

### Success Response
```json
{
    "jsonrpc": "2.0",
    "result": {
        "message_id": "3EB0ABC123456789",
        "timestamp": 1710849600,
        "status": "sent"
    },
    "id": 1
}
```

### Error Response
```json
{
    "jsonrpc": "2.0",
    "error": {
        "code": -32000,
        "message": "Rate limit exceeded: 3 messages sent in last minute",
        "data": {
            "type": "rate_limit",
            "exit_code": 6,
            "recovery": "Wait 45 seconds before sending again"
        }
    },
    "id": 1
}
```

### Error Codes

| Code | Meaning |
|------|---------|
| -32700 | Parse error (malformed JSON) |
| -32600 | Invalid request (missing required fields) |
| -32601 | Method not found |
| -32602 | Invalid params |
| -32603 | Internal error |
| -32000 | Application error (rate limit, auth, etc.) - see `data.type` for specifics |

### Connection Protocol
1. CLI opens Unix socket connection
2. CLI writes JSON-RPC request (one line, newline-terminated)
3. Daemon reads request, processes, writes JSON-RPC response (one line, newline-terminated)
4. Connection closed by both sides
5. No persistent connections, no multiplexing, no streaming

---

## Appendix C: File Permissions Summary

| File | Permissions | Contains |
|------|------------|----------|
| `~/.config/gowa/config.yaml` | 0600 | Config (no secrets in Phase 3) |
| `~/.config/gowa/session.db` | 0600 | WhatsApp session keys (SENSITIVE) |
| `~/.config/gowa/messages.db` | 0600 | Message history |
| `~/.config/gowa/state.json` | 0600 | Rate limit state |
| `~/.config/gowa/audit.log` | 0600 | Send operation audit log |
| `~/.config/gowa/gowa.sock` | 0600 | Unix socket (daemon IPC) |
| `~/.config/gowa/daemon.pid` | 0644 | Daemon PID |
| `~/.config/gowa/daemon.lock` | 0644 | File lock (flock) |
| `~/.config/gowa/daemon.log` | 0600 | Daemon logs |
| `~/.config/gowa/` (directory) | 0700 | All gowa data |

---

## Appendix D: New Commands Reference

### `gowa status`

**Purpose:** Single-screen diagnostic showing session, daemon, and config state with recommended next action.

```
$ gowa status --json
{
  "session": {"paired": true, "jid": "5511999999999@s.whatsapp.net", "expires_in": "12d"},
  "daemon": {"running": true, "pid": 12345, "uptime": "2h30m", "whatsapp_connected": true},
  "config": {"path": "~/.config/gowa/config.yaml", "mode": "daemon"},
  "next_action": null
}

$ gowa status  (when not paired)
  Session:  not paired
  Daemon:   not running
  Config:   ~/.config/gowa/config.yaml (defaults)

  → Next step: Run 'gowa pair' to link your WhatsApp account.
```

**Exit codes:** 0 = healthy, 1 = degraded (daemon down or session expiring), 7 = session expired

### `gowa config show`

**Purpose:** Display effective configuration (merged from file + env vars + defaults).

```
$ gowa config show --json
{
  "api_url": "http://localhost:3000",
  "mode": "daemon",
  "daemon_idle_timeout": "30m",
  "typing_indicator": true,
  "batch_delay_min": 1,
  "batch_delay_max": 3,
  "risk_accepted": false
}
```

---

## Appendix E: DX Quick Wins Checklist

These items require minimal effort (10-30 min each) and significantly improve developer/agent experience:

- [ ] `gowa status` command (~30 LOC, shows session + daemon + config + next action)
- [ ] Rename `--direct` to `--direct` (1 line change, better cognitive ergonomics)
- [ ] Add spinner during daemon auto-start wait (`fmt.Fprintf(os.Stderr, "Starting daemon...")`)
- [ ] Add confirmation prompt to `gowa pair --force` (skip if `--yes` or `--json` is set)
- [ ] `gowa config show` command (trivial with Viper `AllSettings()`)
- [ ] Terminal width check before QR rendering (if < 50 cols, suggest `--qr-file`)
- [ ] Add `Example` fields to all new Cobra commands (pair, daemon start/stop/status/logs)
- [ ] Update `rootCmd.Long` to detect mode and show appropriate getting-started guidance
- [ ] Add `--follow` / `-f` flag to `gowa daemon logs`
- [ ] Make `gowa pair` accept `--accept-risk` implicitly (user pairing = risk accepted)

---

## Appendix F: Agent Integration Patterns

### Recommended Agent Setup (one-time)

```bash
# 1. Pair WhatsApp (requires human to scan QR on phone — one-time only)
gowa pair

# 2. Start daemon (or rely on auto-start in Phase 3.1)
gowa daemon start

# 3. Verify everything works
gowa status --json

# 4. For long-running agent sessions, disable idle timeout:
export GOWA_DAEMON_IDLE_TIMEOUT=0
```

### Agent Workflow (automated, no human needed)

```bash
# Check health before operations
STATUS=$(gowa status --json)
# If exit code 7: session expired, alert human to re-pair

# Send message
gowa send text --to 5511999999999 "Hello from agent" --json --accept-risk

# Check for new messages (poll pattern)
gowa chat list --unread --json

# Read specific conversation
gowa chat messages 5511999999999@s.whatsapp.net --limit 10 --json
```

### Error Handling for Agents

| Exit Code | Meaning | Agent Action |
|-----------|---------|-------------|
| 0 | Success | Continue |
| 1 | General error | Log and retry once |
| 2 | Bad input | Fix input, do not retry |
| 3 | REST auth error | Check REST credentials |
| 4 | Not found | Resource doesn't exist |
| 5 | Server/connection error | Retry with backoff |
| 6 | Rate limited | Wait `retry_after_seconds` then retry |
| 7 | Session expired | Alert human to run `gowa pair` |

### Known Limitations for Agents

1. **QR pairing requires human interaction** — WhatsApp protocol limitation. Agent must pause and instruct user.
2. **No message streaming** — Agents must poll with `gowa chat list --unread`. No watch/stream command in v1.
3. **Daemon idle timeout** — Default 30min. Set `GOWA_DAEMON_IDLE_TIMEOUT=0` for long agent sessions.
4. **First command latency** — If daemon is not running, first command takes 5-10s (daemon startup + WhatsApp connect).

---

## Appendix G: Revision History

| Date | Version | Changes |
|------|---------|---------|
| 2026-03-19 | 1.0 | Initial PRD |
| 2026-03-21 | 2.0 | Major revision based on 17-agent research: viability validation, security hardening, DX improvements, scope optimization. Key changes: risk probability HIGH, estimativa 14-18h, composite PK fix, 2 stories deferred, socket authentication added, structured logging, exit code 7, prior art section, agent integration patterns. |
| 2026-03-21 | 2.1 | whatsmeow deep dive integration: Go 1.25 requirement, ConnectContext, presence management, goroutine safety, post-pairing warm-up, API mapping table, event handler classification, history sync details, community anti-ban intelligence, error→CLIError mapping, Appendix H reference. Based on 8 research agents analyzing whatsmeow source, issues, discussions. |

---

## Appendix H: whatsmeow Technical Reference

> This appendix summarizes findings from 8 deep-dive research agents that analyzed whatsmeow source code, issues, discussions, and API surface (March 2026).

### Key Import Paths

```go
import (
    "go.mau.fi/whatsmeow"                    // Client, SendMessage, Upload, Connect
    "go.mau.fi/whatsmeow/store/sqlstore"      // Session persistence (SQLite/Postgres)
    "go.mau.fi/whatsmeow/types"               // JID, MessageID, ChatPresence
    "go.mau.fi/whatsmeow/types/events"        // All event types
    "go.mau.fi/whatsmeow/proto/waE2E"         // Message protobuf (Conversation, ImageMessage, etc.)
    "go.mau.fi/whatsmeow/proto/waHistorySync" // HistorySync protobuf
    "google.golang.org/protobuf/proto"         // proto.String(), proto.Bool(), etc.
    _ "modernc.org/sqlite"                     // Pure Go SQLite driver (register "sqlite")
)
```

### Session Init with modernc.org/sqlite (confirmed working)

```go
container, err := sqlstore.New(ctx, "sqlite",
    "file:session.db?_foreign_keys=on&_pragma=busy_timeout=10000", nil)
device, err := container.GetFirstDevice(ctx)
client := whatsmeow.NewClient(device, nil)
```

- `sqlstore.New()` with dialect `"sqlite"` works because `dbutil.ParseDialect` uses `strings.HasPrefix(engine, "sqlite")`
- Community-confirmed in whatsmeow issue #70
- `GetFirstDevice()` creates a new device in-memory if none exists (auto-generates NoiseKey, IdentityKey, SignedPreKey)
- Schema auto-migrates via `container.Upgrade(ctx)` (called internally by `New()`)
- 13 tables managed by sqlstore (session, identities, pre-keys, sender-keys, contacts, etc.)

### Typing Indicator API

```go
// Start typing
client.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaText)
// Stop typing
client.SendChatPresence(ctx, jid, types.ChatPresencePaused, types.ChatPresenceMediaText)
// Recording audio
client.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaAudio)
```

### whatsmeow Error → CLIError Mapping

| whatsmeow Error | CLIError Type | Exit Code | Recovery |
|---|---|---|---|
| `ErrNotLoggedIn` | `auth_error` | 7 | "Run `gowa pair` to authenticate" |
| `ErrNotConnected` | `connection_error` | 5 | "Check daemon status: `gowa daemon status`" |
| `ErrMessageTimedOut` | `server_error` | 5 | "Message may or may not have been delivered. Retry." |
| `ErrNoSession` | `auth_error` | 7 | "Signal session lost, run `gowa pair` again" |
| `ErrQRStoreContainsID` | `usage_error` | 2 | "Already paired. Use `gowa pair --force` to re-pair" |
| `ErrBroadcastListUnsupported` | `usage_error` | 2 | "Broadcast lists not supported" |

### whatsmeow Features Available but NOT in PRD Scope

| Feature | API | Phase |
|---|---|---|
| Message reactions | `BuildReaction()` + `SendMessage()` | Future |
| Message editing | `BuildEdit()` + `SendMessage()` | Future |
| Message revocation | `RevokeMessage()` | Future |
| Phone number validation | `IsOnWhatsApp(ctx, []string)` | Consider for Phase 3 |
| Group management | `CreateGroup()`, `UpdateGroupParticipants()` | Future |
| Profile pictures | `GetProfilePictureInfo()` | Future |
| Newsletter/Channels | `sendNewsletter()` | Future |
| Media download | `DownloadAny()`, `DownloadMediaWithPath()` | Phase 3.1 |
| Clean logout | `Logout(ctx)` | Phase 3 (`gowa unpair`) |

### Documentation Created During Research

| Document | Location | Content |
|---|---|---|
| Connection Flow Reference | `docs/whatsmeow-connection-flow.md` | QR/PairPhone flow, auto-reconnect, session lifecycle |
| This PRD (Appendix H) | Inline | API mapping, error mapping, import paths |
