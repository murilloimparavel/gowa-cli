# Appendix C: File Permissions Summary

| File | Permissions | Contains |
|------|------------|----------|
| `~/.config/gowa/config.yaml` | 0600 | Config (no secrets in Phase 3) |
| `~/.config/gowa/session.db` | 0600 | WhatsApp session keys (SENSITIVE) |
| `~/.config/gowa/messages.db` | 0600 | Message history |
| `~/.config/gowa/state.json` | 0600 | Rate limit state |
| `~/.config/gowa/audit.log` | 0600 | Send operation audit log |
| `~/.config/gowa/gowa.sock` | 0600 | Unix socket (daemon IPC) |
| `~/.config/gowa/daemon.pid` | 0644 | Daemon PID |
| `~/.config/gowa/daemon.lock` | 0644 | File lock (flock) |
| `~/.config/gowa/daemon.log` | 0600 | Daemon logs |
| `~/.config/gowa/` (directory) | 0700 | All gowa data |
