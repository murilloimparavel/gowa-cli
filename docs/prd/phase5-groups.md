# Phase 5 — Group Management

## Epic: `gowa group` Command Suite

**Version:** 0.6.0
**Author:** CLI Builder Squad (@cli-chief)
**Date:** 2026-03-23
**Status:** Draft (Rev 1 — post-review)
**Prerequisite:** Phase 4 complete (v0.5.0), daemon + send working
**Reviewers:** @cli-chief (NO-GO→fixes), @mislav-marohnic (FIX_FIRST→fixes), @carolyn-van-slyck (NEEDS_REVISION→fixes)

---

## 1. Objective

Add complete WhatsApp group management to gowa-cli, enabling AI agents and humans to list, inspect, create, manage, and message groups via CLI. This is prerequisite for Phase 6 (GTM — auto-join groups from YouTube scraper).

## 2. Command Surface

```
gowa group list                          # List all joined groups
gowa group info <jid>                    # Group details (name, desc, size, admins)
gowa group info <jid> --members          # List group members with roles
gowa group create <name> [--members ..] # Create group with initial members
gowa group leave <jid>                   # Leave a group
gowa group invite-link <jid>             # Get/reset invite link
gowa group join <link>                   # Join group via invite link

# Future (Phase 5.x):
# gowa group set <jid> --announce --lock --ephemeral
```

All commands support `--json`, `--quiet`, and standard gowa output modes.

> **Note:** `group send` was considered and rejected during review. Sending to groups is already supported via `gowa send text --to <group-jid@g.us> "message"`. Adding an alias would introduce inconsistency (positional args vs `--to` flag) and maintenance coupling. Story 5.8 (docs) explicitly documents group sending via `send text`.

## 3. Architecture (4 Layers)

```
Layer 1: cmd/group.go           → Cobra commands, flags, validation, output
Layer 2: daemon RPC handlers    → group.* methods registered in daemon.go
Layer 3: whatsapp/groups.go     → WaClient wrapper methods over whatsmeow
Layer 4: whatsmeow              → Raw WhatsApp protocol (already installed)
```

**Flow:** `cmd/group.go` → `daemon.Client.Call("group.*")` → `daemon handler` → `wa.GetJoinedGroups()` → whatsmeow → WhatsApp servers

## 4. whatsmeow API Mapping

| CLI Command | RPC Method | WaClient Method | whatsmeow Function | Timeout |
|-------------|-----------|-----------------|-------------------|---------|
| `group list` | `group.list` | `GetJoinedGroups(ctx)` | `Client.GetJoinedGroups(ctx)` | 15s |
| `group info` | `group.info` | `GetGroupInfo(ctx, jid)` | `Client.GetGroupInfo(jid)` | 15s |
| `group info --members` | `group.info` (reuse) | `GetGroupInfo(ctx, jid)` | → `.Participants` | 15s |
| `group create` | `group.create` | `CreateGroup(ctx, name, participants)` | `Client.CreateGroup(ctx, ReqCreateGroup{})` | 30s |
| `group leave` | `group.leave` | `LeaveGroup(ctx, jid)` | `Client.LeaveGroup(jid)` | 30s |
| `group invite-link` | `group.inviteLink` | `GetGroupInviteLink(ctx, jid, reset)` | `Client.GetGroupInviteLink(jid, reset)` | 15s (get) / 30s (reset) |
| `group join` | `group.join` | `JoinGroupWithLink(ctx, code)` | `Client.JoinGroupWithLink(code)` | 30s |

## 5. Data Types

### GroupSummary (output of `group list`)
```json
{
  "jid": "120363012345678901@g.us",
  "name": "Dev Team",
  "participant_count": 25,
  "last_activity": "2026-03-22T18:45:00Z"
}
```

> `last_activity` is resolved by cross-referencing `msgstore.GetChats()` for the group JID's `last_msg_timestamp`. If no local messages exist, field is `null`.

### GroupDetail (output of `group info`)
```json
{
  "jid": "120363012345678901@g.us",
  "name": "Dev Team",
  "description": "Engineering discussion",
  "created_at": "2025-01-15T10:30:00Z",
  "creator_jid": "5511999999999@s.whatsapp.net",
  "participant_count": 25,
  "is_locked": false,
  "is_announce": false,
  "is_ephemeral": false
}
```

### GroupMember (output of `group info --members`)
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "display_name": "Joao Silva",
  "role": "admin"
}
```

> `role` is the canonical field — one of: `"superadmin"`, `"admin"`, `"member"`.

## 6. Safety & Rate Limiting

| Operation | Rate Limited? | Risk Gate? | Notes |
|-----------|:---:|:---:|-------|
| `group list` | No | No | Read-only, via whatsmeow |
| `group info` | No | No | Read-only |
| `group info --members` | No | No | Read-only |
| `group create` | **Yes** (5/hr, 20/day) | **Yes** | Creates visible group, anti-abuse |
| `group leave` | No | **Yes** | Irreversible action |
| `group invite-link` | No | No | Read-only (get) |
| `group invite-link --reset` | No | **Yes** | Admin-only, changes link for all members |
| `group join` | **Yes** (5/hr, 20/day) | **Yes** | Joins group, visible to members |

> Group sends via `send text --to <@g.us>` share the existing send rate limit counters (3/min, 30/hr, 200/day) — not separate group-send counters. WhatsApp's anti-spam system treats group and 1:1 sends equally.

## 7. Exit Codes

| Code | Meaning | CLIError Type | Trigger |
|------|---------|--------------|---------|
| 0 | Success | — | Any successful command |
| 2 | Usage error | `usage_error` | Invalid JID, missing required flags, bad input |
| 3 | Not found | `not_found` | Group does not exist or was deleted |
| 4 | Permission denied | `permission_error` | Not admin for admin-only ops (invite-link --reset) |
| 5 | Server/connection error | `whatsapp_error` | Not connected, timeout, group full |
| 6 | Rate limited | `rate_limit` | Exceeded group create/join limits |
| 7 | Session expired | `auth_error` | No session, need re-pair |

> Exit codes 3 and 4 are new to gowa-cli. Story 5.8 updates `gowa.tools.json` and `.claude/CLAUDE.md` with the global exit code table.

## 8. Validation Rules

- Group JID: must end with `@g.us` (enforced by `safety.ValidateGroupJID()`)
- Group name: 1-25 characters inclusive (WhatsApp limit, enforced by `safety.ValidateGroupName()`)
- Invite link: accept full URL (`https://chat.whatsapp.com/...`) or just the code (extracted by `safety.ParseInviteCode()`)
- Phone numbers for create: validated via existing `safety.ValidatePhone()`

## 9. Error Translation (whatsmeow → CLIError)

| whatsmeow Error | Scenario | CLIError Type | Exit Code | Recovery Message |
|----------------|----------|--------------|-----------|-----------------|
| 403 / "not authorized" | Non-admin tries `--reset` invite link | `permission_error` | 4 | "You must be a group admin for this operation" |
| 403 / "not admin" | Non-admin tries admin-only op | `permission_error` | 4 | "You must be a group admin for this operation" |
| 404 / group not found | Invalid or deleted group JID | `not_found` | 3 | "Group may have been deleted or JID is incorrect" |
| "group is full" | Create/join when group has 1024 members | `whatsapp_error` | 5 | "Group has reached maximum capacity (1024 members)" |
| Invite link expired/revoked | `group join` with bad link | `not_found` | 3 | "Invite link is expired or has been revoked" |
| Connection timeout | Any op when disconnected | `whatsapp_error` | 5 | "WhatsApp connection lost. Check daemon status" |

## 10. Edge Cases

| Scenario | Expected Behavior |
|----------|------------------|
| `group leave` on a group you've already left | Exit 3 (not_found) — whatsmeow returns error |
| `group info` on a group you're not a member of | Returns partial info if available, exit 3 if not |
| `group create` with 0 members (no `--members`) | Valid — creates group with just you (WhatsApp allows this) |
| `group create` with name > 25 chars | Exit 2 — validation catches before API call |
| `group create` with name exactly 25 chars | Valid — 25 is inclusive |
| `group join` with expired invite link | Exit 3 — "Invite link is expired or has been revoked" |
| `group invite-link --reset` when not admin | Exit 4 — "You must be a group admin" |
| `group list` when in 0 groups | Empty array `[]` in JSON, "No groups found" message in table |
| `group info --members` on group with 500+ members | Returns all members (no server-side pagination in whatsmeow) |
| `group create` duplicate name | Succeeds — WhatsApp allows duplicate group names (not idempotent, documented constraint) |

---

# Stories

## Story 5.1 — WhatsApp Group Wrapper + Validators (`internal/whatsapp/groups.go`)

**Goal:** Create clean Go wrapper methods over whatsmeow group APIs, with group-specific validation helpers and error translation.

### Acceptance Criteria
- [ ] New file `internal/whatsapp/groups.go` with methods:
  - `GetJoinedGroups(ctx) ([]GroupSummary, error)`
  - `GetGroupInfo(ctx, jid string) (*GroupDetail, error)`
  - `CreateGroup(ctx, name string, participants []string) (*GroupDetail, error)`
  - `LeaveGroup(ctx, jid string) error`
  - `GetGroupInviteLink(ctx, jid string, reset bool) (string, error)`
  - `JoinGroupWithLink(ctx, code string) (string, error)` — returns joined group JID
  - `GetGroupInfoFromLink(ctx, code string) (*GroupDetail, error)` — for dry-run join preview
- [ ] New `GroupManager` interface in `groups.go` (separate from `Messenger`) that `WaClient` satisfies — follows Go interface segregation for testability
- [ ] Clean return types (`GroupSummary`, `GroupDetail`, `GroupMember`) — not raw whatsmeow types
- [ ] Error translation: map whatsmeow 403 → `permission_error` (exit 4), 404 → `not_found` (exit 3), group-full → `whatsapp_error` (exit 5) — see Section 9
- [ ] Add `"not_found"` and `"permission_error"` as new CLIError types in `clierr/errors.go`
- [ ] Validation helpers in `internal/safety/validate.go`:
  - `ValidateGroupJID(jid string) error` — validates JID ends with `@g.us`
  - `ValidateGroupName(name string) error` — validates 1-25 chars inclusive
  - `ParseInviteCode(input string) string` — extracts code from URL or returns raw code
- [ ] Unit tests in `internal/whatsapp/groups_test.go`:
  - Type validation and JID parsing
  - Error wrapping for each method (403, 404, group-full scenarios)
  - Context timeout/cancellation handling
  - Nil/empty response handling from whatsmeow
- [ ] Unit tests for validators in `internal/safety/validate_test.go`

### Files
- `internal/whatsapp/groups.go` (new)
- `internal/whatsapp/groups_test.go` (new)
- `internal/clierr/errors.go` (edit — add new error types)
- `internal/safety/validate.go` (edit — add group validators)
- `internal/safety/validate_test.go` (edit — add tests)

### Dependencies
None — leaf layer.

---

## Story 5.2 — Daemon RPC Handlers (`group.*`)

**Goal:** Register group RPC methods in the daemon so CLI commands can call them.

### Acceptance Criteria
- [ ] New RPC methods registered in `registerHandlers()`:
  - `group.list` → `wa.GetJoinedGroups(ctx)` — timeout 15s
  - `group.info` → `wa.GetGroupInfo(ctx, jid)` (params: `{jid}`) — timeout 15s
  - `group.create` → `wa.CreateGroup(ctx, name, participants)` (params: `{name, participants}`) — timeout 30s
  - `group.leave` → `wa.LeaveGroup(ctx, jid)` (params: `{jid}`) — timeout 30s
  - `group.inviteLink` → `wa.GetGroupInviteLink(ctx, jid, reset)` (params: `{jid, reset}`) — timeout 15s (get) / 30s (reset)
  - `group.join` → `wa.JoinGroupWithLink(ctx, code)` (params: `{code}`) — timeout 30s
- [ ] `group.create` and `group.join` go through group rate limiter (`safety.CheckAndRecordGroupOp`)
- [ ] All handlers follow existing pattern (json.Unmarshal params, validate required fields, ctx with timeout)

### Files
- `internal/daemon/daemon.go` (edit — add to `registerHandlers()`)

### Dependencies
- Story 5.1 (wrapper methods)
- Story 5.6 (group rate limiter)

---

## Story 5.3 — Read Commands: `group list`, `group info`

**Goal:** Implement the read-only group CLI commands.

### Acceptance Criteria
- [ ] New file `cmd/group.go` with:
  - `gowa group list` — table output: JID, NAME, MEMBERS, LAST_ACTIVITY
    - `--name <substring>` flag for client-side filtering by group name
    - `--limit` flag (default 50) — applies to table/quiet output only; `--json` always returns all groups
    - `last_activity` resolved by cross-referencing msgstore chat data for each group JID
  - `gowa group info <jid>` — single object: all GroupDetail fields
    - `--members` flag switches output to member table: JID, NAME, ROLE
    - `--members --role admin` flag filters members by role (optional, only with --members)
- [ ] `--json` and `--quiet` modes work for all commands
- [ ] `group info` validates JID ends with `@g.us`
- [ ] Commands use daemon RPC pattern (`runCtx.DaemonClient.Call(...)`)
- [ ] Cobra parent `PersistentPreRunE` chains to root correctly
- [ ] Each command has an `Example:` block showing at least 2 real-world usage patterns

### Files
- `cmd/group.go` (new)

### Dependencies
- Story 5.2 (RPC handlers)

---

## Story 5.4 — Write Commands: `group create`, `group leave`

**Goal:** Implement group creation and leave commands with safety gates.

### Acceptance Criteria
- [ ] `gowa group create <name> [--members phone1,phone2,...]`
  - Validates name length (1-25 chars) via `safety.ValidateGroupName()`
  - Validates all phone numbers via `safety.ValidatePhone()`
  - Requires `--accept-risk`
  - Outputs created group info (JID, name, participant_count)
  - Supports `--dry-run`
  - Example block in Cobra definition
- [ ] `gowa group leave <jid>`
  - Validates group JID (@g.us) via `safety.ValidateGroupJID()`
  - Requires `--accept-risk` (consistent with all write ops — no separate `--confirm`)
  - Outputs `{status: "left", jid: "..."}`
  - Supports `--dry-run`
  - Example block in Cobra definition

### Files
- `cmd/group.go` (edit — add create/leave subcommands)

### Dependencies
- Story 5.3 (group.go base file exists)

---

## Story 5.5 — Link Commands: `group invite-link`, `group join`

**Goal:** Implement invite link retrieval and group join via link.

### Acceptance Criteria
- [ ] `gowa group invite-link <jid>`
  - Outputs invite link URL
  - `--reset` flag generates new link (requires `--accept-risk`, admin-only)
  - `--quiet` outputs just the URL string
  - Non-admin + `--reset` returns exit 4 with "You must be a group admin" recovery
  - Example block in Cobra definition
- [ ] `gowa group join <link-or-code>`
  - Accepts full URL (`https://chat.whatsapp.com/AbCdEf`) or just the code (`AbCdEf`)
  - Parses code from URL automatically via `safety.ParseInviteCode()`
  - Requires `--accept-risk`
  - Outputs joined group info (JID, name, participant_count)
  - Supports `--dry-run` (calls `GetGroupInfoFromLink` to preview without joining)
  - Example block in Cobra definition

### Files
- `cmd/group.go` (edit — add invite-link/join subcommands)

### Dependencies
- Story 5.3 (group.go base file exists)

---

## Story 5.6 — Group Rate Limiter & Safety

**Goal:** Add separate rate limiting for group create/join operations.

### Acceptance Criteria
- [ ] New rate limit counters in `internal/safety/`:
  - `group_create`: 5/hour, 20/day
  - `group_join`: 5/hour, 20/day
- [ ] `CheckAndRecordGroupOp(statePath, opType string) error` function
- [ ] State persisted in existing `state.json` (new fields: `group_create_timestamps`, `group_join_timestamps`)
- [ ] `CleanExpiredEntries()` updated to also clean group timestamp arrays
- [ ] `safety.rate-status` RPC includes group counters in response
- [ ] Unit tests for group rate limiting

### Files
- `internal/safety/ratelimit.go` (edit — add group counters)
- `internal/safety/state.go` (edit — add fields + update cleanup)
- `internal/safety/ratelimit_test.go` (edit — add tests)

### Dependencies
None — can be developed in parallel with Stories 5.1-5.2.

---

## Story 5.7 — Tools & Docs Update

**Goal:** Update agent-facing documentation, tools.json, and global exit code table.

### Acceptance Criteria
- [ ] `gowa.tools.json` updated with all `group` commands and their flags
- [ ] `gowa.tools.json` exit_codes table updated with codes 3 (not_found) and 4 (permission_error)
- [ ] `.claude/CLAUDE.md` exit codes table updated with codes 3 and 4
- [ ] `docs/API-REFERENCE.md` updated with group RPC methods
- [ ] `docs/architecture-map.md` updated (RPC registry: +6 methods, package map: groups.go)
- [ ] `CHANGELOG.md` updated with v0.6.0 section
- [ ] `README.md` updated with group command examples
- [ ] Document that `send text --to <@g.us>` is the way to send to groups (no separate `group send`)

### Files
- `gowa.tools.json` (edit)
- `.claude/CLAUDE.md` (edit)
- `docs/API-REFERENCE.md` (edit)
- `docs/architecture-map.md` (edit)
- `CHANGELOG.md` (edit)
- `README.md` (edit)

### Dependencies
- All other stories complete.

---

## Execution Order (Critical Path)

```
Parallel Track A (safety):     5.6 ─────────────────────────────────┐
Parallel Track B (core):       5.1 → 5.2 → 5.3 → 5.4 + 5.5 ──────├→ 5.7
                                                                     │
                               Merge safety into daemon handlers ────┘
```

**Stories:** 7 (was 9 — merged 5.8 validators into 5.1, dropped group send 5.6, renumbered)
**New files:** 3 (`groups.go`, `groups_test.go`, `cmd/group.go`)
**Modified files:** ~10

---

## 11. Agent-Friendly Design Checklist

- [x] `--json` flag on every command
- [x] Semantic exit codes (0, 2, 3, 4, 5, 6, 7)
- [x] Idempotent reads (list, info)
- [x] `--help` as agent discovery with `Example:` blocks
- [x] Noun-verb: `group list`, `group info`, `group create`
- [x] Non-interactive: `--accept-risk`, `--dry-run`, no prompts
- [x] Actionable errors (CLIError with type, code, message, recovery)
- [x] Unix composability: `--quiet` outputs bare values, `--json` returns all (no truncation)
- [ ] `group create` is NOT idempotent (WhatsApp allows duplicate group names — documented constraint)

## 12. Constraints & Known Issues

1. **LID Migration:** `group info --members` may return LID JIDs instead of phone numbers — output both JID and display_name
2. **Group name:** Max 25 chars inclusive (WhatsApp server rejects longer)
3. **Group create not idempotent:** Creating same name twice creates two groups — WhatsApp behavior, not a bug
4. **Group photo:** JPEG only — out of scope for Phase 5 (can add in Phase 5.x)
5. **Communities:** Out of scope — separate Phase 5.x if needed
6. **Newsletters/Channels:** Out of scope — separate epic
7. **Group settings** (lock, announce, disappearing): Out of scope for MVP — future `group set` subcommand

---

## Review Resolution Log

| Issue | Source | Resolution |
|-------|--------|-----------|
| Missing `--search` on `group list` | @cli-chief 2.1 | Added as `--name` filter flag (Story 5.3) |
| `group send` positional vs `--to` inconsistency | @cli-chief 2.4, @carolyn T-1 | Dropped `group send` entirely — `send text --to @g.us` already works |
| GroupSummary vs GroupDetail not distinct | @cli-chief 3.2 | Separated schemas in Section 5 |
| Missing `last_activity` field | @cli-chief 3.3, @mislav 6.2 | Added to GroupSummary, resolved via msgstore cross-ref |
| Exit code 3/4 not in global table | @cli-chief 4.2, @mislav 4.2, @carolyn Q-2 | Added codes 3+4 to Section 7, Story 5.7 updates global tables |
| No group error mapping in wrapError | @mislav 4.1 (CRITICAL) | Added Section 9 error translation table + Story 5.1 AC |
| Messenger interface not updated | @mislav 6.1 | New `GroupManager` interface in Story 5.1 |
| RPC timeout not specified | @mislav 2.2 | Added timeout column to Section 4 mapping table |
| `--limit` truncates JSON silently | @mislav 3.1 | `--json` returns all, `--limit` only for table (Story 5.3) |
| `CleanExpiredEntries` not updated | @mislav 6.3 | Added to Story 5.6 AC |
| `group members` redundant | @carolyn T-1 | Merged into `group info --members` flag |
| `--confirm` inconsistent | @carolyn P-1 | Dropped — `--accept-risk` is sole safety gate |
| Edge cases not specified | @carolyn Q-1 (HIGH) | Added Section 10 edge cases table |
| Story 5.1 test scope narrow | @carolyn Q-3 | Expanded test AC (error wrapping, nil handling, context) |
| Story 5.8 undersized | @carolyn | Merged validators into Story 5.1 |
| No `Example:` blocks specified | @carolyn F-1 | Added AC requiring examples on all commands |
| `invite-link` hyphen in RPC | @mislav 2.1 | Renamed to `group.inviteLink` (camelCase) |
| Group sends share send counters | @carolyn | Documented in Section 6 note |
