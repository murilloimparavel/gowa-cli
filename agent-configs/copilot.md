# GOWA CLI — WhatsApp Tool Instructions

When the user needs to interact with WhatsApp, use the `gowa` CLI tool.

## Prerequisites
1. Daemon must be running: `gowa daemon start`
2. Session must be paired: `gowa pair` (one-time, interactive)

## Usage patterns

### Sending
```bash
gowa send text --to <jid> "<message>" --json --accept-risk
gowa send image --to <jid> <path> --caption "<text>" --json --accept-risk
gowa send file --to <jid> <path> --json --accept-risk
```

### Reading
```bash
gowa chat list --json
gowa chat search "<query>" --json
gowa chat messages <jid> --json --limit 20
gowa contact search "<name>" --json
gowa group list --json
gowa group info <group_jid> --json
```

### Validation
```bash
gowa send text --to <jid> "<msg>" --dry-run --json  # no side effects
```

### System
```bash
gowa context --json    # full system state (daemon, config, rates, etc.)
gowa daemon status --json
gowa device --json
```

## Important
- Always use `--json` for parseable output
- `--accept-risk` is required for send commands
- Rate limits are automatic: 3/min, 30/hr, 200/day
- Exit code 6 means rate limited — wait and retry
- Exit code 7 means session expired — user must re-pair
- Use `--dry-run` before batch operations
