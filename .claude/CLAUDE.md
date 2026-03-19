# GOWA CLI — Claude Code Instructions

## Project Overview

GOWA CLI (`gowa`) is a Go command-line interface for WhatsApp, powered by the GOWA REST API (go-whatsapp-web-multidevice). It wraps the GOWA HTTP API into agent-friendly, scriptable CLI commands with structured output (table, JSON, quiet modes).

- **Language:** Go 1.24+
- **CLI framework:** cobra + viper
- **Module:** `github.com/murilloimparavel/gowa-cli`
- **Config:** `~/.config/gowa/config.yaml` (YAML, viper-managed)
- **State:** `~/.config/gowa/state.json` (rate limit tracking)
- **Audit:** `~/.config/gowa/audit.log` (JSONL, send operation log)

## Architecture

```
cmd/                    # Cobra command definitions (one file per command group)
  root.go               # Root command, RunContext, global flags (--json, --quiet, --device, --api-url, --timeout)
  auth.go               # auth login | status | logout
  send.go               # send text | image | file (requires --accept-risk; supports --dry-run, --to-file)
  device.go             # device list | status | use | login
  chat.go               # chat list | messages
  api.go                # api <METHOD> <PATH> (escape hatch for raw API calls)
  version.go            # version
  completion.go         # completion bash|zsh|fish|powershell

internal/
  client/               # HTTP client for GOWA REST API
    client.go           # Client struct (Get, Post, PostMultipart, Do)
    errors.go           # CLIError type, FromHTTPStatus(), ConnectionError()
  config/
    config.go           # Viper-based config (api_url, username, password, device_id, output)
  safety/               # Safety layer (CRITICAL — protects WhatsApp accounts)
    validate.go         # ValidatePhone, ValidateFilePath, ValidateFileExtension, ValidateRFC3339
    ratelimit.go        # CheckRateLimit, CheckAndRecordSend, RecordSend (deprecated)
    audit.go            # AuditEntry, LogSendOperation, LogSendOperationTo
    state.go            # State persistence (JSON file with file locking via gofrs/flock)
  output/               # Output formatting (table, JSON, quiet)
    table.go            # TableFormatter — human-readable tabular output
    quiet.go            # QuietFormatter — bare values for scripting
    formatter.go        # Formatter interface, JSONFormatter, New() factory, AutoDetect()
    json.go             # FilterFields() for output field filtering
  service/              # Business logic layer between commands and client
    send.go             # SendService (Text, Image, File) — audit-integrated
    device.go           # DeviceService (List, Status, Login)
    chat.go             # ChatService (List, Messages)
  auth/                 # Auth module (basic auth from config)
```

## Development Commands

```bash
# Build
go build -o gowa .

# Run directly
go run . send text --to 5511999999999 "Hello"

# Test all packages
go test ./...

# Test specific package
go test ./internal/safety/...
go test ./internal/output/...

# Vet
go vet ./...

# Build with version info (release)
go build -ldflags "-X cmd.cliVersion=1.0.0 -X cmd.cliCommit=$(git rev-parse --short HEAD) -X cmd.cliDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o gowa .
```

## Code Conventions

### Error Handling — CLIError is mandatory
All user-facing errors MUST use `client.CLIError` with:
- `Type`: error category (usage_error, auth_error, server_error, rate_limit, etc.)
- `Code`: exit code (see Exit Codes below)
- `Message`: human-readable message
- `Recovery`: actionable hint for the user

When `--json` is active, CLIError is serialized as structured JSON to stderr (not stdout), so agents can parse errors programmatically.

```go
return &client.CLIError{
    Type:     "usage_error",
    Code:     2,
    Message:  "Bad request: invalid phone number",
    Recovery: "Use E.164 format: 5511999999999",
}
```

### Output — Always use Formatter
Never write directly to stdout in commands. Always use `runCtx.Formatter`:
- `Format(data, columns)` for lists/tables
- `FormatSingle(data)` for single objects
- `FilterFields(data, fields)` for selecting specific output fields (e.g., `--fields id,name`)

### Input Validation — Always use safety package
All user input MUST be validated before use:
- Phone numbers: `safety.ValidatePhone(phone)`
- File paths: `safety.ValidateFilePath(path)`
- File extensions: `safety.ValidateFileExtension(path, allowed)`
- Date strings: `safety.ValidateRFC3339(value, flagName)`

### Service Layer Pattern
Commands delegate to service layer (`internal/service/`), never call client directly:
```go
svc := service.NewSendService(runCtx.Client)
result, err := svc.Text(to, message, reply)
```

### Cobra Command Structure
- One file per command group in `cmd/`
- Parent `PersistentPreRunE` must be called explicitly (Cobra does not chain them)
- Global flags defined in `root.go init()`
- Subcommand flags defined in their own `init()`

## Safety Rules — NON-NEGOTIABLE

These rules protect users from WhatsApp account bans. Never bypass them.

1. **Rate Limiter:** Never bypass or weaken rate limits (3/min, 30/hr, 200/day). Use `safety.CheckAndRecordSend()` for atomic check+record.
2. **Input Validation:** Always validate phone numbers, file paths, and dates before processing.
3. **Audit Log:** All send operations MUST be logged via `safety.LogSendOperation()`. The service layer handles this.
4. **Risk Acknowledgment:** Send operations require `--accept-risk` flag or `risk_accepted: true` in config. In CI/CD, set `GOWA_RISK_ACCEPTED=true`.
5. **Fail-Safe Recording:** Rate limit state is recorded BEFORE the HTTP request (fail-safe principle).
6. **File Locking:** State and audit files use `gofrs/flock` for concurrent access safety.
7. **Dry Run:** The `--dry-run` flag skips the actual HTTP send but still validates all inputs. It does NOT record to rate limiter or audit log.

## Exit Codes

| Code | Meaning | CLIError Type |
|------|---------|---------------|
| 0 | Success | — |
| 1 | General error / parse error | general, parse_error |
| 2 | Usage error / bad input | usage_error, conflict |
| 3 | Authentication error | auth_error |
| 4 | Resource not found | not_found |
| 5 | Server error / connection error | server_error |
| 6 | Rate limited (server-side 429) | rate_limit |

## Testing Patterns

- Use `httptest.NewServer` to mock GOWA API responses
- Use `t.TempDir()` for temporary state/config files
- Use `bytes.Buffer` as writer for formatter tests
- Set `NO_COLOR=1` in table formatter tests for deterministic output
- Test both success and error paths for all commands

## Config and Environment Variables

Config file: `~/.config/gowa/config.yaml`

| Key | Env Var | Default | Description |
|-----|---------|---------|-------------|
| api_url | GOWA_API_URL | http://localhost:3000 | GOWA server URL |
| username | GOWA_USERNAME | — | Basic auth username |
| password | GOWA_PASSWORD | — | Basic auth password |
| device_id | GOWA_DEVICE_ID | — | Default device JID |
| output | GOWA_OUTPUT | table | Default output format |
| risk_accepted | GOWA_RISK_ACCEPTED | false | Skip risk warning for send |
| timeout | GOWA_TIMEOUT | 30s | HTTP request timeout |

## Common Tasks

### Adding a new command
1. Create `cmd/<group>.go` with cobra command definition
2. Add flags in `init()`
3. Call parent `PersistentPreRunE` if the parent has one
4. Create service in `internal/service/` for business logic
5. Use `safety.Validate*` for all user input
6. Use `runCtx.Formatter` for all output
7. Return `*client.CLIError` for all error cases
8. Add tests

### Adding a new API endpoint wrapper
1. Add method to appropriate service in `internal/service/`
2. Use `client.Get/Post/PostMultipart/Do` for HTTP calls
3. Add audit logging for any send/write operations
4. Parse response into typed struct

### Adding input validation
1. Add validator function to `internal/safety/validate.go`
2. Return descriptive error with expected format example
3. Call from command before any processing
