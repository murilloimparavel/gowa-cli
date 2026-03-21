# US-P3-001: WhatsApp Client Wrapper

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

## Referências de Implementação

### Fontes para consulta durante desenvolvimento

| O que | Onde encontrar | Comando gh |
|-------|---------------|------------|
| SendMessage API | `send.go` no whatsmeow | `gh api repos/tulir/whatsmeow/contents/send.go --jq '.content' \| base64 -d` |
| Upload API (image/file) | `upload.go` no whatsmeow | `gh api repos/tulir/whatsmeow/contents/upload.go --jq '.content' \| base64 -d` |
| Tipos JID | `types/jid.go` | `gh api repos/tulir/whatsmeow/contents/types/jid.go --jq '.content' \| base64 -d` |
| Session store | `store/sqlstore/store.go` | `gh api repos/tulir/whatsmeow/contents/store/sqlstore/store.go --jq '.content' \| base64 -d` |
| Protobuf Message | `proto/waE2E/` | `gh search code "ImageMessage" --repo tulir/whatsmeow` |
| Presence API | `presence.go` | `gh api repos/tulir/whatsmeow/contents/presence.go --jq '.content' \| base64 -d` |
| Error sentinels | `errors.go` | `gh api repos/tulir/whatsmeow/contents/errors.go --jq '.content' \| base64 -d` |
| Projeto referência | vicentereig/whatsapp-cli | `gh repo view vicentereig/whatsapp-cli` |
| Connection flow doc | Local | `docs/whatsmeow-connection-flow.md` |

### Patterns a seguir

- **Consumer-defined interface:** Definir `WhatsAppClient` interface no pacote consumidor (não no provider). Pattern do whatsapp-cli `internal/commands/interfaces.go`
- **Function-field mocks:** Mocks com campos de função settable, sem framework de mocking. Pattern do whatsapp-cli `internal/commands/mocks_test.go`
- **2-step media send:** Upload primeiro (`client.Upload`), depois SendMessage com o protobuf construído do UploadResponse
- **JID como string na interface pública, types.JID internamente:** Converter na fronteira do adapter
- **io.Closer obrigatório:** Messenger interface deve incluir Close() para cleanup de conexões

### Gotchas e armadilhas

1. **`Connect()` vs `ConnectContext(ctx)`** — Usar ConnectContext. Connect() ignora o ctx
2. **Presence "unavailable" no connect** — Sem isso, o phone do user para de receber notificações (discussion #1070)
3. **recover() em todas goroutines** — Panic no SenderChainKey crasha o processo inteiro (issue #964)
4. **First outbound após pair pode não chegar** — Signal session precisa de inbound para sync do ratchet (issue #1095)
5. **Go 1.25+ obrigatório** — whatsmeow bumped mínimo em fev/2026
6. **sqlstore dialect "sqlite"** — modernc registra como "sqlite", não "sqlite3". Ambos aceitos pelo dbutil
7. **PairPhone precisa 4 params** — `(ctx, phone, true, PairClientChrome, "Chrome (Linux)")`, não só phone
8. **MIME type obrigatório** — ImageMessage e DocumentMessage exigem Mimetype field
9. **Error 463 silencioso** — tctoken issue (#1081) pode impedir delivery sem erro visível. Monitorar PR
10. **Delivery receipts não são confiáveis** — Mensagem pode aparecer "entregue" mas primary device não recebeu (issue #1027)

## Checklist de Implementação

- [ ] `internal/whatsapp/client.go` — WaClient struct + WhatsAppClient interface
- [ ] `internal/whatsapp/client.go` — `NewWaClient(dbPath, log)` com sqlstore.New("sqlite", ...)
- [ ] `internal/whatsapp/client.go` — `ConnectContext(ctx)` (NÃO `Connect()`)
- [ ] `internal/whatsapp/client.go` — `SendPresence(PresenceUnavailable)` no connect
- [ ] `internal/whatsapp/client.go` — SendText, SendImage, SendFile adapters
- [ ] `internal/whatsapp/client.go` — SendTyping (composing/paused)
- [ ] `internal/whatsapp/client.go` — `Close()` para io.Closer (disconnect + container.Close)
- [ ] `internal/whatsapp/client.go` — `IsAuthenticated()` via Store.ID != nil
- [ ] `internal/whatsapp/client.go` — `NeedsPairing()` via Store.ID == nil
- [ ] `internal/whatsapp/errors.go` — wrapError (whatsmeow → CLIError)
- [ ] `internal/whatsapp/jid.go` — parseJID (string → types.JID)
- [ ] `internal/whatsapp/safe.go` — safeGo helper com recover()
- [ ] Testes com mock (WhatsAppClient interface + function-field mocks)
- [ ] `go build ./...` compila
- [ ] `go vet ./...` sem warnings
- [ ] `go test ./internal/whatsapp/...` passa

## Decisões Técnicas Já Tomadas

| Decisão | Escolha | Razão |
|---------|---------|-------|
| SQLite driver | `modernc.org/sqlite` (pure Go) | Zero CGO, cross-compilation, confirmed working com sqlstore |
| sqlstore dialect | `"sqlite"` (não `"sqlite3"`) | modernc registra como "sqlite", dbutil.ParseDialect aceita ambos |
| Connection string | `?_foreign_keys=on&_pragma=busy_timeout=10000` | Foreign keys obrigatórios pelo sqlstore, busy_timeout evita SQLITE_BUSY |
| Connect method | `ConnectContext(ctx)` | `Connect()` usa background ctx — sem propagação de cancelamento |
| Presence on connect | `PresenceUnavailable` | Preserva notificações do phone (discussion #1070) |
| Go version | **1.25+** | whatsmeow bumped em fev/2026 (commit 6bd7aa00) |
| PairPhone disguise | `PairClientChrome, "Chrome (Linux)"` | Aparece como "Chrome" nos linked devices |
| Error wrapping | whatsmeow errors → CLIError | Mantém padrão Phase 2, agents parsam structured errors |
