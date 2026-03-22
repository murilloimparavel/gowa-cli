# Appendix E: DX Quick Wins Checklist

These items require minimal effort (10-30 min each) and significantly improve developer/agent experience:

- [ ] `gowa status` command (~30 LOC, shows session + daemon + config + next action)
- [ ] Rename `--direct` to `--direct` (1 line change, better cognitive ergonomics)
- [ ] Add spinner during daemon auto-start wait (`fmt.Fprintf(os.Stderr, "Starting daemon...")`)
- [ ] Add confirmation prompt to `gowa pair --force` (skip if `--yes` or `--json` is set)
- [ ] `gowa config show` command (trivial with Viper `AllSettings()`)
- [ ] Terminal width check before QR rendering (if < 50 cols, suggest `--qr-file`)
- [ ] Add `Example` fields to all new Cobra commands (pair, daemon start/stop/status/logs)
- [ ] Update `rootCmd.Long` to detect mode and show appropriate getting-started guidance
- [ ] Add `--follow` / `-f` flag to `gowa daemon logs`
- [ ] Make `gowa pair` accept `--accept-risk` implicitly (user pairing = risk accepted)
