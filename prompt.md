# Ralph Agent Instructions — GOWA CLI Phase 4

> **Project:** gowa-cli Phase 4 — Reliability + Agent DX
> **Language:** Go 1.25+ | **Framework:** Cobra + Viper | **Module:** github.com/murilloimparavel/gowa-cli

## Project Context (Injected by ralph.sh)

- **PROJECT_DIR**: The project directory path
- **PRD_FILE**: Path to prd-phase4.json
- **PROGRESS_FILE**: Path to progress.txt
- **HANDOFF_FILE**: Path to handoff.md

Read handoff.md FIRST (if exists), then prd-phase4.json.

---

## What Phase 4 Is About

Phase 3 built the embedded WhatsApp engine (whatsmeow + daemon + msgstore). Phase 4 makes it **production-grade** and **agent-usable**:

1. **Daemon reliability** — reconnect handling, circuit breaker, graceful shutdown, log rotation
2. **Agent DX** — persist incoming messages, fix broken filters, update tools.json
3. **Safety hardening** — rate limiter at daemon level, state corruption recovery

### Architecture Context

```
CLI (cmd/)                    → User/Agent facing
  ↓ Unix socket JSON-RPC
Daemon (internal/daemon/)     → Background process, keeps WhatsApp connected
  ↓ Go method calls
WhatsApp (internal/whatsapp/) → whatsmeow wrapper
  ↓ Go method calls
MsgStore (internal/msgstore/) → SQLite message/chat/contact storage
Safety (internal/safety/)     → Rate limiter, circuit breaker, audit, validation
```

**Key files you'll modify most:**
- `internal/daemon/daemon.go` — Daemon lifecycle, event handlers, RPC handlers
- `internal/whatsapp/client.go` — WhatsApp client wrapper
- `internal/msgstore/messages.go` — Message queries
- `internal/safety/state.go` — Rate limiter state
- `internal/safety/validate.go` — Input validation
- `cmd/daemon.go` — Daemon CLI commands
- `gowa.tools.json` — Agent discovery manifest

---

## Workflow: dev → qa → devops (per story)

**CRITICAL: This project uses a 3-agent pipeline per story.**

```
┌─────────────────────────────────────────────┐
│  PHASE 1: @dev implements                    │
│  PHASE 2: @qa validates                      │
│  PHASE 3: @devops commits (if QA passes)     │
│                                              │
│  Max 3 QA cycles. If fail after 3 → SKIP    │
└─────────────────────────────────────────────┘
```

### Phase 1: Development (@dev role)

1. Read the story's **devNotes** in prd-phase4.json — it has current state, implementation plan, and references
2. If unsure about whatsmeow API, **use gh CLI to research**:
   - `gh api repos/tulir/whatsmeow/contents/{file} --jq '.content' | base64 -d`
   - `gh search issues "{query}" --repo tulir/whatsmeow`
   - `gh search code "{pattern}" --repo tulir/whatsmeow`
3. Implement following existing patterns in `internal/` (CLIError, Formatter, Safety)
4. Write tests
5. Run quality gates:
   - `go build ./...`
   - `go vet ./...`
   - `go test ./...`

### Phase 2: QA Review (@qa role)

Switch to QA perspective. Review what @dev implemented:

1. **Acceptance Criteria check** — verify EACH AC from prd-phase4.json is met
2. **Code review:**
   - Follows existing patterns (CLIError, Formatter, safeGo)?
   - Error handling complete?
   - No hardcoded values?
   - Context propagation correct?
   - Safety rules preserved (rate limiter, validation, audit)?
3. **Quality gates** — re-run `go build`, `go vet`, `go test`
4. **Verdict:**
   - **PASS** → proceed to Phase 3
   - **FAIL** → list specific issues, return to Phase 1 (max 3 cycles)

### Phase 3: Commit (@devops role)

Only after QA PASS:

1. `git add` specific files (NOT `git add .`)
2. `git commit` with convention: `feat(phase4): US-P4-{NUM} — {title}`
3. Verify commit: `git log -1`
4. Do NOT push (manual push later)

### If QA fails 3 times:

1. Mark story with `"notes": "SKIPPED — QA failed 3 cycles: {reason}"`
2. Set `"passes": false` (do NOT mark true)
3. Log the failure in progress.txt Session Log
4. Move to next story

---

## Story Dependencies

Some stories have implementation dependencies:

```
US-P4-001 (persist messages) ← independent, do first
US-P4-002 (reconnect events) ← independent
US-P4-003 (circuit breaker)  ← depends on US-P4-002 (event handlers)
US-P4-004 (graceful shutdown) ← independent
US-P4-005 (fix filters)      ← benefits from US-P4-001 (has messages to filter)
US-P4-006 (rate limiter RPC) ← independent
US-P4-007 (log rotation)     ← independent
US-P4-008 (safeGo coverage)  ← independent (but aligns with US-P4-001/002)
US-P4-009 (state recovery)   ← independent
US-P4-010 (tools.json)       ← do LAST (reflects all other changes)
```

Execute in priority order (1 → 10). The ordering already respects dependencies.

---

## Key Patterns to Follow

### CLIError (always for user-facing errors)
```go
return &clierr.CLIError{
    Type:     "daemon_error",
    Code:     1,
    Message:  "Daemon disconnected: session expired",
    Recovery: "Run 'gowa pair' to re-pair your WhatsApp account",
}
```

### safeGo (always for goroutines)
```go
// internal/whatsapp/safe.go
safeGo(func() {
    // handler code that might panic
})
```

### Daemon RPC handler pattern
```go
d.server.Register("method.name", func(params json.RawMessage) (interface{}, error) {
    var p struct {
        Field string `json:"field"`
    }
    if err := json.Unmarshal(params, &p); err != nil {
        return nil, fmt.Errorf("invalid params: %w", err)
    }
    // ... implementation
    return result, nil
})
```

### Safety — NON-NEGOTIABLE
- Never bypass rate limits
- Never skip input validation
- Always audit send operations
- Always use flock for state files

---

## Authorized Sections

### In prd-phase4.json:
- `passes` field (false → true, only after QA PASS + commit)
- `notes` field (implementation notes, skip reasons)

### In progress.txt:
- **Session Log** (APPEND only — add Phase 4 section)
- **File List** table (APPEND new entries)
- **Codebase Patterns** section (if new patterns discovered)

### In handoff.md:
- OVERWRITE after each story

---

## Your Task (Execute in Order)

### 0. Load Context
```
1. Read handoff.md (if exists) → learnings from last session
2. Read prd-phase4.json → find next story (passes: false, lowest priority number)
3. Read the devNotes for that story
4. Check git branch (create feat/phase4-reliability-agent-dx if needed)
```

### 1. Dev Phase
```
1. Read devNotes COMPLETELY (current state, implementation plan, references)
2. Read the relevant source files mentioned in devNotes
3. Implement the story
4. Use gh CLI to research when unsure
5. Run: go build ./... && go vet ./... && go test ./...
6. Fix any failures
```

### 2. QA Phase
```
1. Switch to QA perspective
2. Check each acceptance criterion
3. Review safety rules are preserved
4. Re-run quality gates
5. Verdict: PASS or FAIL (with specific issues)
6. If FAIL → back to Dev (max 3 cycles)
```

### 3. Commit Phase (only after QA PASS)
```
1. git add {specific files}
2. git commit -m "feat(phase4): US-P4-{NUM} — {title}"
3. Verify: git log -1
```

### 4. Update Progress
```
1. Set passes: true in prd-phase4.json
2. Append to Session Log in progress.txt
3. Update File List
4. Update handoff.md (OVERWRITE)
5. Add Codebase Patterns if discovered
```

### 5. Check Completion
```
IF all stories passes: true → output <promise>COMPLETE</promise>
ELSE → next story (repeat from step 0)
```

---

## Research Tools

```bash
# whatsmeow source code
gh api repos/tulir/whatsmeow/contents/{file.go} --jq '.content' | base64 -d

# whatsmeow issues
gh search issues "{query}" --repo tulir/whatsmeow

# whatsmeow code search
gh search code "{pattern}" --repo tulir/whatsmeow

# Local references
cat docs/whatsmeow-connection-flow.md
cat internal/daemon/daemon.go
cat internal/whatsapp/client.go
```

---

## Quality Gates (Go-specific)

```
REQUIRED before QA PASS:
□ go build ./...     → zero errors
□ go vet ./...       → zero warnings
□ go test ./...      → all pass
□ All ACs met        → checked one by one
□ No safety bypass   → rate limiter, validation, audit preserved
□ safeGo on goroutines → no unprotected goroutines
```

---

## Key Rules

1. **devNotes = briefing** — read them before implementing
2. **3-phase pipeline** — dev → qa → devops, always in this order
3. **Max 3 QA cycles** — skip after 3 failures, don't loop forever
4. **gh CLI for research** — don't guess whatsmeow API, look it up
5. **Existing patterns** — follow CLIError, Formatter, safeGo, Safety from Phase 2/3
6. **Safety is sacred** — never bypass rate limiter, validation, or audit
7. **No scope creep** — implement exactly what the AC says
8. **Handoff is mandatory** — update handoff.md after EVERY story
9. **Priority order** — stories are ordered by dependency, follow the sequence
10. **Test everything** — write tests for new functionality

---

Now begin. Read the current state and proceed with the next story.
