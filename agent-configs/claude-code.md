# gowa — WhatsApp CLI

Use the `gowa` CLI to interact with WhatsApp. The daemon must be running (`gowa daemon start`).

## Common workflows

### Check full system state
```bash
gowa context --json
```

### Check daemon status
```bash
gowa daemon status --json
```
...
### Send a text message
```bash
gowa send text --to <JID_OR_PHONE> "<message>" --json --accept-risk
```

### Search messages
```bash
gowa chat search "<query>" --json
```

### List recent chats
```bash
gowa chat list --json --limit 10
```

### Get chat messages
```bash
gowa chat messages <JID> --json --limit 20
```

### Find a contact
```bash
gowa contact search "<name>" --json
```

### Validate before sending (dry-run)
```bash
gowa send text --to <JID_OR_PHONE> "<message>" --dry-run --json
```

## Safety notes
- Rate limits are enforced automatically (3/min, 30/hr, 200/day)
- Always use `--dry-run` first when unsure
- Exit code 6 = rate limited, wait and retry
- Exit code 7 = session expired, user must run `gowa pair`
- Full tool manifest: `gowa.tools.json` in the repo root
