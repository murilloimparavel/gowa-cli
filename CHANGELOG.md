# Changelog

All notable changes to GOWA CLI will be documented in this file.

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
adhering to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-03-19

### Added
- Rate limiter with persistent state (3/min, 30/hr, 200/day)
- `--accept-risk` gate for send operations
- Input validation: phone (E.164/JID), file path, file extension, RFC3339 dates
- Audit log at `~/.config/gowa/audit.log` (JSON Lines, 1MB rotation)
- Shell completions: `gowa completion bash|zsh|fish|powershell`
- Stdin pipe support: `echo "msg" | gowa send text --to NUMBER`
- Exit code 6 for rate limits (local + HTTP 429)
- Unit tests for client, output, and safety modules (76.5% coverage)

### Fixed
- Defer leak in HTTP client retry loop (connection leak)
- Duplicate flag definitions in send command
- `json.Unmarshal` errors silently ignored in auth and device commands

### Changed
- Unified output via Formatter in all commands (consistent --json/--quiet)
- POST `/send/*` operations no longer retry (prevents duplicate messages)

## [0.1.0] - 2026-03-18

### Added
- `gowa auth login|status|logout` — authentication management
- `gowa device list|use|login` — WhatsApp device management
- `gowa send text|image|file` — message sending
- `gowa chat messages` — chat history with date filters
- `gowa api` — raw API escape hatch
- `gowa version` — version information
- Configuration via `~/.config/gowa/config.yaml`
- HTTP client with retry and exponential backoff
- Output formatters: JSON, table, quiet
- Colored terminal output with `--no-color` option

[Unreleased]: https://github.com/murilloimparavel/gowa-cli/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/murilloimparavel/gowa-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/murilloimparavel/gowa-cli/releases/tag/v0.1.0
