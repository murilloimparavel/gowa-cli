# Appendix F: Agent Integration Patterns

## Recommended Agent Setup (one-time)

```bash
# 1. Pair WhatsApp (requires human to scan QR on phone — one-time only)
gowa pair

# 2. Start daemon (or rely on auto-start in Phase 3.1)
gowa daemon start

# 3. Verify everything works
gowa status --json

# 4. For long-running agent sessions, disable idle timeout:
export GOWA_DAEMON_IDLE_TIMEOUT=0
```

## Agent Workflow (automated, no human needed)

```bash
# Check health before operations
STATUS=$(gowa status --json)
# If exit code 7: session expired, alert human to re-pair

# Send message
gowa send text --to 5511999999999 "Hello from agent" --json --accept-risk

# Check for new messages (poll pattern)
gowa chat list --unread --json

# Read specific conversation
gowa chat messages 5511999999999@s.whatsapp.net --limit 10 --json
```

## Error Handling for Agents

| Exit Code | Meaning | Agent Action |
|-----------|---------|-------------|
| 0 | Success | Continue |
| 1 | General error | Log and retry once |
| 2 | Bad input | Fix input, do not retry |
| 3 | REST auth error | Check REST credentials |
| 4 | Not found | Resource doesn't exist |
| 5 | Server/connection error | Retry with backoff |
| 6 | Rate limited | Wait `retry_after_seconds` then retry |
| 7 | Session expired | Alert human to run `gowa pair` |

## Known Limitations for Agents

1. **QR pairing requires human interaction** — WhatsApp protocol limitation. Agent must pause and instruct user.
2. **No message streaming** — Agents must poll with `gowa chat list --unread`. No watch/stream command in v1.
3. **Daemon idle timeout** — Default 30min. Set `GOWA_DAEMON_IDLE_TIMEOUT=0` for long agent sessions.
4. **First command latency** — If daemon is not running, first command takes 5-10s (daemon startup + WhatsApp connect).
