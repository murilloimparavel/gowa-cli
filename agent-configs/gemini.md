# GOWA CLI — WhatsApp Integration

GOWA (`gowa`) is a WhatsApp CLI with structured JSON output. Use it to send messages, search conversations, and manage contacts and groups.

## Requirements
- Daemon running: `gowa daemon start`
- Paired session: `gowa pair` (one-time setup, requires human interaction)

## Key commands

**Send messages:**
```bash
gowa send text --to <phone_or_jid> "<message>" --json --accept-risk
gowa send image --to <phone_or_jid> <file_path> --json --accept-risk
gowa send text --to <phone_or_jid> "<message>" --dry-run --json  # validate only
```

**Read data:**
```bash
gowa chat list --json                        # recent chats
gowa chat search "<query>" --json            # full-text search
gowa chat messages <jid> --json --limit 20   # conversation history
gowa contact search "<name>" --json          # find contact by name
gowa group list --json                       # list groups
```

**System:**
```bash
gowa context --json         # full system state (highly recommended)
gowa daemon status --json   # connection state
gowa device --json          # paired device info
```

## Output
- All commands support `--json` for structured output
- `--quiet` returns bare values (one per line)
- Piped output auto-switches to JSON

## Exit codes
0=success, 1=error, 2=bad input, 5=connection error, 6=rate limited, 7=session expired

## Safety
Automatic rate limiting (3/min, 30/hr, 200/day). Use `--dry-run` to validate before sending.
