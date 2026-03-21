# US-P3-006: Adapt Send Commands for Dual Mode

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

## Referências de Implementação

| O que | Onde |
|-------|------|
| Messenger interface pattern | Definido em US-P3-001 (WhatsAppClient interface) |
| Existing send commands | `cmd/send.go` no gowa-cli atual |
| Existing service layer | `internal/service/send.go` no gowa-cli atual |
| CLIError pattern | `internal/client/errors.go` no gowa-cli atual |

## Gotchas e Armadilhas

1. **Messenger interface precisa de io.Closer** — DirectMessenger disconnect, DaemonMessenger socket cleanup
2. **Mode selection simplificada para v1** — Sem auto-start (deferred). Só: daemon running? Use daemon. --api-url set? Use REST. Senão, erro com mensagem clara
3. **Rate limiter location** — Em daemon mode, rate limit check acontece no daemon server. Em REST mode, no CLI. Não duplicar
4. **--accept-risk** permanece obrigatório — Independente do mode
5. **--dry-run** deve funcionar em todos os modes — Validar inputs sem enviar
6. **Backward compatibility total** — Nenhum flag/command existente deve quebrar

## Checklist de Implementação

- [ ] `internal/service/messenger.go` — Messenger interface (SendText, SendImage, SendFile, Close)
- [ ] `internal/service/messenger.go` — DaemonMessenger (via socket client)
- [ ] `internal/service/messenger.go` — RESTMessenger (wrapper do client HTTP existente)
- [ ] `cmd/root.go` — Mode selection em PersistentPreRunE (simplificada, sem auto-start)
- [ ] `cmd/send.go` — Refactor para usar Messenger interface
- [ ] Testes para cada Messenger implementation
- [ ] Teste de backward compatibility (REST mode unchanged)
