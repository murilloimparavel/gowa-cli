# US-P3-008: Safety - Anti-Ban Measures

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

## Referências de Implementação

| O que | Onde | Comando gh |
|-------|------|------------|
| Ban discussion principal | whatsmeow discussion #199 | `gh api repos/tulir/whatsmeow/discussions/199` |
| Account risk warning | whatsmeow issue #810 | `gh issue view 810 --repo tulir/whatsmeow` |
| TempBanReason codes | events package | `gh search code "TempBanReason" --repo tulir/whatsmeow` |
| tctoken lifecycle (fix 463) | whatsmeow issue #1081 | `gh issue view 1081 --repo tulir/whatsmeow` |
| TLS fingerprinting risk | whatsmeow discussion #1088 | `gh api repos/tulir/whatsmeow/discussions/1088` |
| Rate limiter existente | `internal/safety/ratelimit.go` | Local: ler arquivo existente |
| Audit log existente | `internal/safety/audit.go` | Local: ler arquivo existente |

## Gotchas e Armadilhas

1. **Ban é BEHAVIORAL, não volume** — 1000 msgs para si mesmo = ok. 30 msgs para não-contatos = ban
2. **Presence "unavailable"** — Bot always-online é detectável. Setar unavailable no connect
3. **Typing indicators reduzem risco** — Simular comportamento humano antes de enviar
4. **Delays aleatórios, não fixos** — Intervalos fixos são detectáveis. Usar jitter
5. **Primeiro outbound após pair pode falhar** — Warm-up period recomendado
6. **VoIP/virtual numbers = alto risco** — Documentar como contraindicado
7. **tctoken issue (#1081)** — Pode causar Error 463 silencioso. Monitorar PR e upgrade quando merger
8. **TLS fingerprinting** — Go produz fingerprint detectável. Monitor discussion #1088 para uTLS
9. **Circuit breaker** — Após 5 falhas consecutivas em 30min, pausar reconexão por 30min
10. **Rate limits existentes são bons** — 3/min, 30/hr, 200/day já estão implementados no Phase 2. Preservar

## Decisões Técnicas

| Decisão | Escolha | Razão |
|---------|---------|-------|
| Rate limiter location | Daemon server (não CLI) em daemon mode | Centralizado, impossível de bypass |
| Typing indicator | Configurável via `typing_indicator: true` | Default on, user pode desligar |
| Batch delays | 1-5s aleatório (config: batch_delay_min/max) | Jitter para parecer humano |
| Circuit breaker | 5 falhas / 30min → pausa 30min | Evita reconnect storm |
| retry_after_seconds | Campo numérico no error JSON | Agents parsam programaticamente |
| Audit scope | Expandir para ALL socket RPCs (não só sends) | Segurança: detectar uso indevido |

## Checklist de Implementação

- [ ] Typing indicator antes de cada send (configurável)
- [ ] Delays aleatórios em batch send (config min/max)
- [ ] Circuit breaker (5 falhas → pausa 30min)
- [ ] Exponential backoff no reconnect
- [ ] Presence "unavailable" no daemon connect
- [ ] retry_after_seconds no rate limit error JSON
- [ ] Audit logging para TODOS os RPCs do socket
- [ ] Warm-up warning após fresh pair
- [ ] Documentar VoIP numbers como alto risco
- [ ] Testes para circuit breaker state machine
