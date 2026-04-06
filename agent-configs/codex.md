# GOWA CLI — WhatsApp Tool

Use the `gowa` command-line tool to interact with WhatsApp.

## Setup
The gowa daemon must be running. Check full system state (daemon, config, rates, etc.) with:
```bash
gowa context --json
```

If not running, start it:
```bash
gowa daemon start
```

## Sending messages
```bash
# Text
gowa send text --to 5511999999999 "Hello" --json --accept-risk

# Image
gowa send image --to 5511999999999 ./image.png --json --accept-risk

# File
gowa send file --to 5511999999999 ./doc.pdf --json --accept-risk

# Dry-run (validate without sending)
gowa send text --to 5511999999999 "test" --dry-run --json
```

## Reading data
```bash
gowa chat list --json                           # list chats
gowa chat search "keyword" --json               # search messages
gowa chat messages <jid> --json --limit 20      # chat history
gowa contact list --json                        # all contacts
gowa contact search "name" --json               # find contact
gowa group list --json                          # all groups
```

## Exit codes
- 0: Success — parse JSON output
- 1: Error / daemon not running — check daemon
- 2: Bad input — fix command
- 6: Rate limited — wait and retry
- 7: Session expired — user must run `gowa pair`

## Safety
Rate limits are enforced automatically. Use `--dry-run` to validate first.
