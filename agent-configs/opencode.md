# GOWA CLI — WhatsApp Tool

## Overview
`gowa` is a WhatsApp CLI with structured JSON output for AI agent integration.

## Requirements
- Daemon: `gowa daemon start` (must be running)
- Session: `gowa pair` (one-time setup, interactive)

## Commands

### Send
```bash
gowa send text --to <jid> "<message>" --json --accept-risk
gowa send image --to <jid> <path> --json --accept-risk
gowa send file --to <jid> <path> --json --accept-risk
gowa send text --to <jid> "<msg>" --dry-run --json  # validate only
```

### Read
```bash
gowa chat list --json
gowa chat search "<query>" --json
gowa chat messages <jid> --json --limit 20
gowa contact search "<name>" --json
gowa group list --json
```

### System
```bash
gowa context --json    # full system state (daemon, config, rates, etc.)
gowa daemon status --json
gowa device --json
```

## Exit codes
- 0: Success
- 1: General error / daemon offline
- 2: Bad input
- 6: Rate limited (wait, retry)
- 7: Session expired (user must re-pair)

## Notes
- Always use `--json` flag for parseable output
- `--accept-risk` required for all send operations
- Rate limits automatic: 3/min, 30/hr, 200/day
- Full schema: `gowa.tools.json` in repo root
