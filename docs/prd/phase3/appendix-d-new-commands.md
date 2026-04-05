# Appendix D: New Commands Reference

## `gowa status`

**Purpose:** Single-screen diagnostic showing session, daemon, and config state with recommended next action.

```
$ gowa status --json
{
  "session": {"paired": true, "jid": "5511999999999@s.whatsapp.net", "expires_in": "12d"},
  "daemon": {"running": true, "pid": 12345, "uptime": "2h30m", "whatsapp_connected": true},
  "config": {"path": "~/.config/gowa/config.yaml", "mode": "daemon"},
  "next_action": null
}

$ gowa status  (when not paired)
  Session:  not paired
  Daemon:   not running
  Config:   ~/.config/gowa/config.yaml (defaults)

  → Next step: Run 'gowa pair' to link your WhatsApp account.
```

**Exit codes:** 0 = healthy, 1 = degraded (daemon down or session expiring), 7 = session expired

## `gowa config show`

**Purpose:** Display effective configuration (merged from file + env vars + defaults).

```
$ gowa config show --json
{
  "api_url": "http://localhost:3000",
  "mode": "daemon",
  "daemon_idle_timeout": "30m",
  "typing_indicator": true,
  "batch_delay_min": 1,
  "batch_delay_max": 3,
  "risk_accepted": false
}
```
