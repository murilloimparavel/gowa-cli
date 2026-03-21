# Migration Guide (Phase 2 to Phase 3)

For users upgrading from Phase 2:

1. **No action required** if using `--api-url` - REST mode is fully backward compatible
2. **To switch to embedded mode:**
   - Stop GOWA Docker container: `docker stop gowa`
   - Run `gowa pair` to link WhatsApp directly
   - Remove `api_url` from `~/.config/gowa/config.yaml` (or set to default)
   - All commands work as before, but without Docker dependency
3. **New config keys** have sensible defaults; no configuration needed
4. **Breaking changes:** None. All existing commands, flags, and exit codes are preserved.
