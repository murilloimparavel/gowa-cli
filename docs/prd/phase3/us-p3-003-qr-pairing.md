# US-P3-003: QR Pairing + Phone Pairing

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

## Referências de Implementação

| O que | Onde | Comando gh |
|-------|------|------------|
| QR channel flow | `qrchan.go` no whatsmeow | `gh api repos/tulir/whatsmeow/contents/qrchan.go --jq '.content' \| base64 -d` |
| PairPhone implementation | `pair-code.go` | `gh api repos/tulir/whatsmeow/contents/pair-code.go --jq '.content' \| base64 -d` |
| QR terminal rendering | mdp/qrterminal | `gh repo view mdp/qrterminal` |
| whatsapp-cli QR flow | `internal/client/client.go` | `gh api repos/vicentereig/whatsapp-cli/contents/internal/client/client.go --jq '.content' \| base64 -d` |
| iOS first-pair bug | whatsmeow issue #1039 | `gh issue view 1039 --repo tulir/whatsmeow` |

## Gotchas e Armadilhas

1. **GetQRChannel() ANTES de Connect()** — Ordem invertida = QR nunca aparece
2. **Primeiro QR = 60s, depois 20s cada** — ~6 QRs = 160s total antes de timeout
3. **PairPhone precisa 4 params extras** — `(ctx, phone, true, PairClientChrome, "Chrome (Linux)")`
4. **PairPhone DEPOIS de Connect()** — E depois do primeiro QR event chegar
5. **iOS: primeiro attempt sempre falha** — Issue #1039. Implementar retry automático
6. **Terminal estreito quebra QR** — Checar largura (< 50 cols → sugerir --qr-file)
7. **Session auto-persistida** — Não precisa salvar manualmente. sqlstore cuida disso no PairSuccess
8. **Store.ID == nil → needs pair** — Check simples, não precisa de método especial
9. **Disconnect() preserva sessão, Logout() apaga** — Não confundir os dois

## Checklist de Implementação

- [ ] `cmd/pair.go` — Cobra command com flags --phone e --qr-file
- [ ] `internal/whatsapp/qr.go` — QR terminal rendering (GenerateHalfBlock para stderr)
- [ ] `internal/whatsapp/qr.go` — QR PNG export (go-qrcode para --qr-file)
- [ ] `internal/whatsapp/qr.go` — PairPhone wrapper com defaults Chrome
- [ ] Retry automático no primeiro attempt iOS
- [ ] Terminal width check antes de render QR
- [ ] Timeout handling (160s total, feedback ao user)
- [ ] `--json` output com evento type para agents parsearem
- [ ] `go test` para QR flow (mock GetQRChannel)
