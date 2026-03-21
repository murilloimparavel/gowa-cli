# Success Metrics

| Metric | Target | How to Verify |
|--------|--------|---------------|
| Zero external dependencies | No Docker, no server needed | `gowa pair && gowa send text` works on fresh machine with just the binary |
| Single binary | One file, no sidecar processes needed pre-deploy | `ls -la gowa` shows single file; `gowa daemon start` self-manages |
| First command latency (daemon auto-start) | < 5s | Time `gowa send text` when daemon is not running |
| Subsequent command latency (daemon running) | < 100ms | Time `gowa send text` with daemon running |
| All existing tests pass | 100% pass rate | `go test ./...` on Phase 3 branch |
| Backward compatible | `--api-url` still works | `gowa send text --api-url http://gowa:3000 --to X "test"` succeeds |
| Message storage works | Messages queryable offline | Send messages, stop daemon, `gowa chat messages` still works |
| Session stability | Daemon maintains connection for 24h+ without unexpected disconnects | Run daemon for 24h, check logs for disconnect/reconnect events |
| Agent zero-intervention workflow | `gowa pair` (one-time) then all commands work without human input | Script: pair once, then send 10 messages over 2 hours via agent |
| Ban rate | 0 bans during development and testing | Monitor WhatsApp for "account at risk" warnings during test phase |
