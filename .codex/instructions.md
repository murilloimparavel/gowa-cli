# GOWA CLI — Codex Instructions

## Project Summary

GOWA CLI (`gowa`) is a Go CLI for WhatsApp built on the GOWA REST API. It uses cobra for commands, viper for config, and has a safety layer that rate-limits messages to prevent WhatsApp account bans.

Module: `github.com/murilloimparavel/gowa-cli` | Go 1.24+ | Config: `~/.config/gowa/config.yaml`

## Architecture

```
cmd/           — Cobra commands: root, auth, send, device, chat, api, version, completion
internal/
  client/      — HTTP client + CLIError (typed errors with exit codes and recovery hints)
  config/      — Viper config (api_url, username, password, device_id, output)
  safety/      — Rate limiter (3/min, 30/hr, 200/day), input validation, audit log
  output/      — Formatter interface: table (default), JSON (--json), quiet (--quiet)
  service/     — Business logic: SendService, DeviceService, ChatService
  auth/        — Basic auth from config
```

## Build and Test

```bash
go build -o gowa .
go test ./...
go vet ./...
```

## Command Tree

```
gowa
  auth login [--url URL --username USER --password PASS]
  auth status
  auth logout
  send text --to PHONE "message" [--reply MSG_ID]
  send image --to PHONE --file PATH [--caption TEXT]
  send file --to PHONE --file PATH
  device list
  device status [DEVICE_ID]
  device use DEVICE_ID
  device login DEVICE_ID
  chat list [--limit N --search TEXT]
  chat messages JID [--limit N --since RFC3339 --until RFC3339 --search TEXT]
  api METHOD PATH [--field K=V... --query K=V... --input FILE]
  version
  completion bash|zsh|fish|powershell
```

Global flags: `--json`, `--quiet`, `--device`, `--api-url`, `--no-color`, `--accept-risk`

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General / parse error |
| 2 | Usage error / bad input |
| 3 | Authentication error |
| 4 | Not found |
| 5 | Server / connection error |
| 6 | Rate limited |

## Code Conventions

### Errors
All errors use `client.CLIError{Type, Code, Message, Recovery, Original}`. The `Recovery` field provides actionable hints. Map HTTP status to exit code via `client.FromHTTPStatus()`.

### Output
Never print directly to stdout. Use `runCtx.Formatter.Format(data, columns)` for lists, `runCtx.Formatter.FormatSingle(data)` for single objects.

### Input Validation
Validate ALL user input before processing:
- `safety.ValidatePhone(phone)` — E.164 format, 10-15 digits
- `safety.ValidateFilePath(path)` — exists, is a file
- `safety.ValidateFileExtension(path, allowed)` — allowed extensions
- `safety.ValidateRFC3339(value, flagName)` — valid timestamp

### Service Layer
Commands delegate to services (`service.NewSendService`, etc.). Services handle audit logging.

## Safety Rules — Do Not Bypass

1. Rate limits: 3/min, 30/hr, 200/day. Use `safety.CheckAndRecordSend()`.
2. All send ops audited via `safety.LogSendOperation()`.
3. Send commands require `--accept-risk` acknowledgment.
4. State recorded BEFORE HTTP request (fail-safe).
5. File locking via `gofrs/flock` for concurrent safety.

## Testing Patterns

- Mock HTTP with `httptest.NewServer`
- Temp dirs with `t.TempDir()`
- Formatter tests use `bytes.Buffer` as writer
- Set `NO_COLOR=1` for deterministic table output

## Using the CLI

```bash
# Setup
gowa auth login --url http://localhost:3000 --username admin --password secret
gowa device list
gowa device use DEVICE_JID

# Send
gowa send text --to 5511999999999 --accept-risk "Hello"
echo "piped msg" | gowa send text --to 5511999999999

# Query
gowa chat list --json | jq '.[].jid'
gowa chat messages JID --limit 50 --json

# Script: check exit code 6 for rate limit, wait and retry
gowa send text --to PHONE "msg" || [ $? -eq 6 ] && sleep 60 && gowa send text --to PHONE "msg"
```
