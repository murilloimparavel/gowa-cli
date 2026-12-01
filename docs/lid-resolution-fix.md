# Correção de Resolução de LID e Atualização do whatsmeow

**Data:** 2026-11-30  
**Repositório:** `murilloimparavel/gowa-cli`

## Problema identificado
1. O `whatsmeow` estava desatualizado (`v0.0.0-20260322133016-ce4daa5e5a86`), fazendo o servidor do WhatsApp derrubar o daemon com erro `Client outdated (405)`.
2. O método `SendText` em `internal/whatsapp/client.go` chamava `w.client.SendMessage` diretamente, sem validação prévia de registro no WhatsApp (`IsOnWhatsApp`) nem retry para falhas transitórias de sincronização de LID (`no LID found`).

## Alterações realizadas
- **`internal/whatsapp/client.go`**:
  - Adicionado o helper `sendMessageWithLIDRetry(ctx, jid, msg)` utilizado por `SendText`.
  - Quando ocorre erro `no LID found`, valida o número via `IsOnWhatsApp` para JIDs `@s.whatsapp.net`, aplica fallback automático do 9º dígito para números brasileiros (`brazilianWithoutNinthDigit`, 13 dígitos → 12 dígitos) e realiza até 2 tentativas com backoff (2s e 4s).
- **`go.mod` / `go.sum`**:
  - Atualizado `go.mau.fi/whatsmeow` para `v0.0.0-20261130145216-f669d7f55764` (e dependências associadas).

## Validação
- `go test ./internal/whatsapp/...` — passou (`ok`).
- `go install ./cmd/gowa` — compilado e instalado com sucesso.
- `gowa daemon start` + `gowa daemon status` — daemon conectou normalmente (`Connection: connected`).
