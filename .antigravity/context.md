# GOWA CLI — Antigravity Context

## What is this project?

GOWA CLI (`gowa`) is a Go command-line interface for WhatsApp. It wraps the GOWA REST API (go-whatsapp-web-multidevice) into scriptable, agent-friendly commands with structured output. Designed for automation, CI/CD notifications, and AI agent integration.

## Tech Stack

- **Language:** Go 1.24+
- **CLI Framework:** cobra (commands) + viper (config)
- **Module:** `github.com/murilloimparavel/gowa-cli`
- **Dependencies:** fatih/color (output), mattn/go-isatty (TTY detection), gofrs/flock (file locking)
- **API Backend:** GOWA REST API (go-whatsapp-web-multidevice, typically via Docker)

## Architecture

```
cmd/                 Cobra command files (root, auth, send, device, chat, api, version, completion)
internal/
  client/            HTTP client + CLIError (typed errors with exit codes + recovery hints)
  config/            Viper-based config (~/.config/gowa/config.yaml)
  safety/            Safety layer: rate limiter, input validation, audit log
  output/            Output formatters: table, JSON, quiet
  service/           Business logic layer (SendService, DeviceService, ChatService)
  auth/              Basic auth credentials management
```

### Key Design Decisions

1. **Safety-first:** A dedicated `internal/safety/` package enforces rate limits (3/min, 30/hr, 200/day), validates all input, and audits all send operations. This protects WhatsApp accounts from bans.
2. **CLIError pattern:** All errors are `*client.CLIError` with structured Type, Code, Message, and Recovery fields. Exit codes map deterministically to error categories.
3. **Formatter abstraction:** All output goes through a `Formatter` interface (table/JSON/quiet), never directly to stdout.
4. **Service layer:** Commands delegate to services; services handle audit logging and call the HTTP client.
5. **Atomic operations:** Rate limit check + record uses file locking (`gofrs/flock`) to prevent TOCTOU races.

## Build and Test

```bash
go build -o gowa .
go test ./...
go vet ./...

# Build with version info
go build -ldflags "-X cmd.cliVersion=1.0.0 -X cmd.cliCommit=$(git rev-parse --short HEAD) -X cmd.cliDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o gowa .
```

## Command Reference

```
gowa auth login [--url URL --username USER --password PASS]
gowa auth status
gowa auth logout
gowa send text --to PHONE "message" [--reply MSG_ID]
gowa send image --to PHONE --file PATH [--caption TEXT]
gowa send file --to PHONE --file PATH
gowa device list
gowa device status [DEVICE_ID]
gowa device use DEVICE_ID
gowa device login DEVICE_ID
gowa chat list [--limit N --search TEXT]
gowa chat messages JID [--limit N --since RFC3339 --until RFC3339 --search TEXT]
gowa api METHOD PATH [--field K=V --query K=V --input FILE]
gowa version
gowa completion bash|zsh|fish|powershell
```

Global flags: `--json`, `--quiet`, `--device`, `--api-url`, `--no-color`, `--accept-risk`

## Exit Codes

| Code | Meaning | CLIError Type |
|------|---------|---------------|
| 0 | Success | — |
| 1 | General / parse error | general, parse_error |
| 2 | Usage error / bad input | usage_error, conflict |
| 3 | Auth error | auth_error |
| 4 | Not found | not_found |
| 5 | Server / connection error | server_error |
| 6 | Rate limited | rate_limit |

## Code Conventions

### All errors use CLIError
```go
return &client.CLIError{
    Type:     "usage_error",
    Code:     2,
    Message:  "Human-readable description",
    Recovery: "Actionable fix suggestion",
}
```

### All output uses Formatter
```go
runCtx.Formatter.Format(data, columns)    // lists
runCtx.Formatter.FormatSingle(data)       // single objects
```

### All input validated via safety package
```go
safety.ValidatePhone(phone)                          // E.164, 10-15 digits
safety.ValidateFilePath(path)                        // exists, is file
safety.ValidateFileExtension(path, []string{".jpg"}) // allowed extensions
safety.ValidateRFC3339(value, "since")               // valid RFC3339
```

### Service layer pattern
Commands create services, services call HTTP client and handle audit:
```go
svc := service.NewSendService(runCtx.Client)
result, err := svc.Text(to, message, reply)
```

## Safety Rules — NON-NEGOTIABLE

1. **Rate Limits:** 3/min, 30/hr, 200/day. Never weaken. Use `safety.CheckAndRecordSend()`.
2. **Input Validation:** All phone numbers, file paths, dates validated before processing.
3. **Audit Log:** Every send operation logged to `~/.config/gowa/audit.log` (JSONL, 1MB rotation).
4. **Risk Acknowledgment:** Send commands require `--accept-risk` flag or config `risk_accepted: true`.
5. **Fail-Safe Recording:** State recorded BEFORE HTTP request.
6. **File Locking:** `gofrs/flock` on state.json and audit.log for concurrent safety.

## Testing Patterns

- Mock GOWA API with `httptest.NewServer`
- Temp state files with `t.TempDir()`
- Formatter tests use `bytes.Buffer` as `io.Writer`
- Set `NO_COLOR=1` for deterministic table output in tests

## Config and Environment

Config file: `~/.config/gowa/config.yaml`

| Key | Env Variable | Default |
|-----|-------------|---------|
| api_url | GOWA_API_URL | http://localhost:3000 |
| username | GOWA_USERNAME | — |
| password | GOWA_PASSWORD | — |
| device_id | GOWA_DEVICE_ID | — |
| output | GOWA_OUTPUT | table |
| risk_accepted | — | false |

## Using the CLI (agent patterns)

```bash
# Setup
gowa auth login --url http://localhost:3000 --username admin --password secret
gowa device use $(gowa device list --json | jq -r '.[0].id')

# Send
gowa send text --to 5511999999999 --accept-risk "Hello"
echo "piped message" | gowa send text --to 5511999999999

# Parse JSON
MSG_ID=$(gowa send text --to PHONE "msg" --json | jq -r '.message_id')
gowa chat list --json | jq -r '.[].jid'

# Rate limit handling
gowa send text --to PHONE "msg"
[ $? -eq 6 ] && sleep 60 && gowa send text --to PHONE "msg"

# Batch (respect 3/min: sleep 21s between sends)
while IFS=, read -r phone msg; do
  gowa send text --to "$phone" "$msg"
  sleep 21
done < contacts.csv
```
