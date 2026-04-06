# GOWA CLI — WhatsApp Integration Rules

## Tool: gowa
WhatsApp CLI with JSON output, semantic exit codes, and built-in safety.

## Setup check
```bash
gowa context --json    # full system state (daemon, config, rates, etc.)
gowa daemon status --json
```
If daemon is not running: `gowa daemon start`

## Commands

### Send messages
```bash
gowa send text --to <jid> "<message>" --json --accept-risk
gowa send image --to <jid> <file> --json --accept-risk
gowa send file --to <jid> <file> --json --accept-risk
```

### Read data
```bash
gowa chat list --json
gowa chat search "<query>" --json
gowa chat messages <jid> --json --limit 20
gowa contact search "<name>" --json
gowa contact list --json
gowa group list --json
```

### Validate
```bash
gowa send text --to <jid> "<msg>" --dry-run --json
```

## Exit codes
| Code | Action |
|------|--------|
| 0 | Success — parse output |
| 1 | Check daemon |
| 2 | Fix input |
| 6 | Rate limited — wait |
| 7 | Session expired — user re-pairs |

## Safety
- Rate limits enforced: 3/min, 30/hr, 200/day
- `--accept-risk` required for sends
- `--dry-run` validates without side effects
