# US-P3-002: Message Store (SQLite)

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

## Referências de Implementação

### Fontes para consulta

| O que | Onde | Comando gh |
|-------|------|------------|
| Schema do whatsapp-cli (referência) | `internal/store/store.go` | `gh api repos/vicentereig/whatsapp-cli/contents/internal/store/store.go --jq '.content' \| base64 -d` |
| SQLite WAL best practices | whatsmeow discussion #976 | `gh issue view 976 --repo tulir/whatsmeow` |
| History sync event structure | `types/events/` no whatsmeow | `gh search code "HistorySync" --repo tulir/whatsmeow --json path` |
| ParseWebMessage (history → Message) | `client.go` no whatsmeow | `gh search code "ParseWebMessage" --repo tulir/whatsmeow` |
| Message protobuf types | `proto/waE2E/` | `gh search code "GetImageMessage\|GetDocumentMessage" --repo tulir/whatsmeow` |
| modernc.org/sqlite docs | pkg.go.dev | Web: `pkg.go.dev/modernc.org/sqlite` |

### Patterns a seguir

- **Dual DB architecture:** session.db (whatsmeow sqlstore) separado de messages.db (app). Nunca misturar
- **UPSERT com COALESCE:** Dados chegam incrementalmente — history sync traz parcial, real-time completa. COALESCE preserva non-empty values
- **Smart chat name UPSERT:** Evitar overwrite de friendly name com raw JID — usar CASE expression
- **Composite PK `(id, chat_jid)`:** Message IDs do WhatsApp só são únicos dentro de um chat
- **Consumer-defined MessageStore interface:** Definir no pacote consumidor, não no provider
- **Schema migration via PRAGMA user_version:** Leve, sem framework. Checar version, aplicar ALTER TABLEs incrementais
- **go:embed para schema.sql:** DDL embeddado no binário, não inline strings

### Gotchas e armadilhas

1. **WAL mode é obrigatório** — Sem WAL, daemon (writer) bloqueia CLI (reader) e vice-versa
2. **busy_timeout=5000** — Sem isso, SQLite retorna SQLITE_BUSY imediatamente em vez de esperar
3. **MaxOpenConns(1)** — SQLite é single-writer. Mais de 1 conn aberta causa locks
4. **foreign_keys=ON na connection string** — sqlstore do whatsmeow exige, messages.db também deve ter
5. **Media keys expiram** — URLs de media do WhatsApp são temporárias. Download ASAP durante history sync ou retorna 404 depois
6. **History sync chega em chunks** — ChunkOrder para sequência, Progress (0-100) para tracking. Não assumir que vem tudo de uma vez
7. **Full sync NÃO é re-requestable** — Só acontece no primeiro pairing. Depois, só on-demand per-chat (BuildHistorySyncRequest, max 50 msgs)
8. **ParseWebMessage()** — Usar para converter WebMessageInfo (history) em events.Message (formato uniforme)
9. **Buffer de 32** — historySyncNotifications channel tem buffer 32. Processing não pode bloquear ou perde mensagens
10. **Testes com :memory:** — Usar SQLite in-memory para testes (zero I/O, rápido)

## Decisões Técnicas

| Decisão | Escolha | Razão |
|---------|---------|-------|
| Primary Key messages | `PRIMARY KEY (id, chat_jid)` | WhatsApp message IDs só são únicos dentro de um chat |
| SQLite driver | modernc.org/sqlite (pure Go) | Zero CGO, mesmo driver do session.db |
| Journal mode | WAL | 1 writer (daemon) + N readers (CLI) simultâneos |
| busy_timeout | 5000ms | Evita SQLITE_BUSY durante history sync pesado |
| Migration strategy | `PRAGMA user_version` + embedded SQL | Leve, sem framework de migrations |
| UPSERT strategy | `ON CONFLICT DO UPDATE` + `COALESCE` | Dados chegam incrementalmente (history sync parcial + real-time completo) |
| Chat name UPSERT | CASE para evitar overwrite com JID | Friendly name > raw JID |
| FTS5 | **Deferred para Phase 3.1** | LIKE queries suficientes para v1 |
| MaxOpenConns | 1 | SQLite single-writer guarantee |
| DB path | `~/.config/gowa/messages.db` | Separado do session.db (isolamento) |

## Checklist de Implementação

- [ ] `internal/msgstore/schema.sql` — DDL com `PRIMARY KEY (id, chat_jid)` + indexes
- [ ] `internal/msgstore/store.go` — OpenMessageDB + WAL + pragmas + Migrate()
- [ ] `internal/msgstore/store.go` — `//go:embed schema.sql`
- [ ] `internal/msgstore/messages.go` — UpsertMessage com COALESCE
- [ ] `internal/msgstore/messages.go` — GetMessages(ctx, query MessageQuery)
- [ ] `internal/msgstore/messages.go` — extractMessageRecord (10 message types)
- [ ] `internal/msgstore/chats.go` — UpsertChat com smart name logic
- [ ] `internal/msgstore/chats.go` — GetChats(ctx, limit, unreadOnly)
- [ ] `internal/msgstore/contacts.go` — UpsertContact, GetContacts
- [ ] `internal/msgstore/store.go` — Close() para io.Closer
- [ ] MessageStore interface (consumer-defined, em `internal/service/` ou `cmd/`)
- [ ] Testes com `:memory:` SQLite (zero I/O)
- [ ] `go build ./...` compila
- [ ] `go vet ./...` sem warnings
- [ ] `go test ./internal/msgstore/...` passa
