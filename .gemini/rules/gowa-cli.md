# GOWA CLI — Gemini Rules

## Project Identity

GOWA CLI (`gowa`) is a Go command-line interface for WhatsApp, wrapping the GOWA REST API (go-whatsapp-web-multidevice) into scriptable, agent-friendly commands.

- Language: Go 1.24+
- CLI framework: cobra (commands) + viper (config)
- Module path: `github.com/murilloimparavel/gowa-cli`
- Config path: `~/.config/gowa/config.yaml`
- State path: `~/.config/gowa/state.json`
- Audit path: `~/.config/gowa/audit.log`

## Architecture

```
cmd/                 Cobra command definitions (root, auth, send, device, chat, api, version, completion)
internal/client/     HTTP client + CLIError type (typed errors with exit codes + recovery hints)
internal/config/     Viper config management (api_url, username, password, device_id, output)
internal/safety/     Safety layer: rate limiter, input validators, audit logger
internal/output/     Output formatters: table (default), JSON (--json), quiet (--quiet)
internal/service/    Business logic: SendService, DeviceService, ChatService
internal/auth/       Basic auth credentials from config
```

## Build, Test, Run

```bash
go build -o gowa .
go test ./...
go vet ./...
go run . version
```

## Commands

| Command | Description |
|---------|-------------|
| `gowa auth login` | Authenticate with GOWA server |
| `gowa auth status` | Show auth status |
| `gowa auth logout` | Remove stored credentials |
| `gowa send text --to PHONE "msg"` | Send text message |
| `gowa send image --to PHONE --file PATH` | Send image |
| `gowa send file --to PHONE --file PATH` | Send file/document |
| `gowa device list` | List registered devices |
| `gowa device status [ID]` | Check device connection |
| `gowa device use ID` | Set default device |
| `gowa device login ID` | Login device via QR |
| `gowa chat list` | List chats |
| `gowa chat messages JID` | Get messages from chat |
| `gowa api METHOD PATH` | Raw API access |
| `gowa version` | Show version |
| `gowa completion SHELL` | Generate shell completions |

Global flags: `--json`, `--quiet`, `--device`, `--api-url`, `--no-color`, `--accept-risk`

## Exit Codes

| Code | Meaning | When |
|------|---------|------|
| 0 | Success | Command completed |
| 1 | General error | Parse error, unexpected failure |
| 2 | Usage error | Bad input, missing flags, conflict |
| 3 | Auth error | HTTP 401/403, invalid credentials |
| 4 | Not found | HTTP 404, resource does not exist |
| 5 | Server error | HTTP 5xx, connection refused |
| 6 | Rate limited | HTTP 429 or local rate limit exceeded |

## Code Conventions

### Error Handling
All errors returned to users MUST be `*client.CLIError` with Type, Code, Message, and Recovery fields. Use `client.FromHTTPStatus()` to map HTTP responses.

### Output
Never write to stdout directly. Always use `runCtx.Formatter`:
- `Format(data, columns)` for tabular lists
- `FormatSingle(data)` for single objects

### Input Validation
All user-provided values MUST be validated using `safety.Validate*` functions before processing:
- `ValidatePhone(phone)` — E.164 format (10-15 digits, optional JID suffix)
- `ValidateFilePath(path)` — file exists and is not a directory
- `ValidateFileExtension(path, allowed)` — file type is in allowed list
- `ValidateRFC3339(value, flagName)` — valid RFC3339 timestamp

### Service Layer
Commands call services, services call client. Services handle audit logging for send operations.

## Safety Rules — NON-NEGOTIABLE

These protect WhatsApp accounts from being banned. Never weaken or bypass them.

1. **Rate Limits:** 3 messages/minute, 30/hour, 200/day. Enforced via `safety.CheckAndRecordSend()` with atomic file locking.
2. **Input Validation:** All phone numbers, file paths, and dates validated before use.
3. **Audit Logging:** Every send operation logged to `~/.config/gowa/audit.log` (JSONL format, 1MB rotation).
4. **Risk Acknowledgment:** Send commands require `--accept-risk` or `risk_accepted: true` in config.
5. **Fail-Safe:** Rate limit state recorded BEFORE the HTTP send request.
6. **Concurrency Safety:** File locking via `gofrs/flock` on state and audit files.

## Testing Patterns

- HTTP mocking: `httptest.NewServer` for API simulation
- Temporary state: `t.TempDir()` for config and state files
- Output testing: `bytes.Buffer` as `io.Writer` for formatters
- Deterministic tables: set `NO_COLOR=1` environment variable

## Using the CLI (for agents)

```bash
# Authenticate
gowa auth login --url http://localhost:3000 --username admin --password secret

# List devices and set default
gowa device list --json | jq -r '.[0].id'
gowa device use DEVICE_JID

# Send message (first time needs --accept-risk)
gowa send text --to 5511999999999 --accept-risk "Hello"

# Pipe message
echo "Server status: OK" | gowa send text --to 5511999999999

# Parse JSON output
MSG_ID=$(gowa send text --to 5511999999999 "test" --json | jq -r '.message_id')

# Handle rate limits (exit code 6)
gowa send text --to PHONE "msg"
if [ $? -eq 6 ]; then sleep 60; gowa send text --to PHONE "msg"; fi

# Batch: respect 3/min limit (sleep 21s between sends)
for phone in 5511111111111 5522222222222 5533333333333; do
  gowa send text --to "$phone" "Batch message"
  sleep 21
done
```

## Environment Variables

All config keys available as `GOWA_` prefixed env vars:
- `GOWA_API_URL` — Server URL (default: http://localhost:3000)
- `GOWA_USERNAME` — Auth username
- `GOWA_PASSWORD` — Auth password
- `GOWA_DEVICE_ID` — Default device JID
