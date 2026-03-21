# Ralph Agent Instructions — GOWA CLI Phase 3

> **Project:** gowa-cli Phase 3 — Embedded WhatsApp Engine
> **Language:** Go 1.25+ | **Framework:** Cobra + Viper | **Module:** github.com/murilloimparavel/gowa-cli

## Project Context (Injected by ralph.sh)

- **PROJECT_DIR**: The project directory path
- **PRD_FILE**: Path to prd.json
- **PROGRESS_FILE**: Path to progress.txt
- **HANDOFF_FILE**: Path to handoff.md

Read handoff.md FIRST (if exists), then prd.json.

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

1. Read the story's **shard file** (path in devNotes) — it has all context, references, gotchas, and checklist
2. Read `docs/prd/phase3/` shard for FULL context of the story
3. If unsure about whatsmeow API, **use gh CLI to research**:
   - `gh api repos/tulir/whatsmeow/contents/{file} --jq '.content' | base64 -d`
   - `gh search issues "{query}" --repo tulir/whatsmeow`
   - `gh search code "{pattern}" --repo tulir/whatsmeow`
4. Implement following existing patterns in `internal/` (CLIError, Formatter, Service Layer)
5. Write tests
6. Run quality gates:
   - `go build ./...`
   - `go vet ./...`
   - `go test ./...`

### Phase 2: QA Review (@qa role)

Switch to QA perspective. Review what @dev implemented:

1. **Acceptance Criteria check** — verify EACH AC from prd.json is met
2. **Code review:**
   - Follows existing patterns (CLIError, Formatter, Service Layer)?
   - Error handling complete?
   - No hardcoded values?
   - Context propagation correct?
3. **Gotchas check** — review the shard's "Gotchas e Armadilhas" section, verify none were violated
4. **Quality gates** — re-run `go build`, `go vet`, `go test`
5. **If unsure about correctness**, use gh CLI to compare with whatsmeow source or whatsapp-cli reference:
   - `gh api repos/vicentereig/whatsapp-cli/contents/{file} --jq '.content' | base64 -d`
6. **Verdict:**
   - **PASS** → proceed to Phase 3
   - **FAIL** → list specific issues, return to Phase 1 (max 3 cycles)

### Phase 3: Commit (@devops role)

Only after QA PASS:

1. `git add` specific files (NOT `git add .`)
2. `git commit` with convention: `feat(phase3): US-P3-{NUM} — {title}`
3. Verify commit: `git log -1`
4. Do NOT push (manual push later)

### If QA fails 3 times:

1. Mark story with `"notes": "SKIPPED — QA failed 3 cycles: {reason}"`
2. Set `"passes": false` (do NOT mark true)
3. Log the failure in progress.txt Session Log
4. Move to next story

---

## Authorized Sections

### In prd.json:
- `passes` field (false → true, only after QA PASS + commit)
- `notes` field (implementation notes, skip reasons)

### In progress.txt:
- **Session Log** (APPEND only)
- **File List** table
- **Codebase Patterns** section

### In handoff.md:
- OVERWRITE after each story

---

## Your Task (Execute in Order)

### 0. Load Context
```
1. Read handoff.md (if exists) → learnings from last story
2. Read prd.json → find next story (passes: false, lowest priority number)
3. Read the shard file from devNotes path
4. Check git branch (create feat/phase3-embedded-whatsapp if needed)
```

### 1. Dev Phase
```
1. Read story shard COMPLETELY (references, gotchas, decisions, checklist)
2. Implement the story
3. Use gh CLI to research when unsure (see devNotes for suggested commands)
4. Run: go build ./... && go vet ./... && go test ./...
5. Fix any failures
```

### 2. QA Phase
```
1. Switch to QA perspective
2. Check each acceptance criterion
3. Review gotchas from shard
4. Re-run quality gates
5. Verdict: PASS or FAIL (with specific issues)
6. If FAIL → back to Dev (max 3 cycles)
```

### 3. Commit Phase (only after QA PASS)
```
1. git add {specific files}
2. git commit -m "feat(phase3): US-P3-{NUM} — {title}"
3. Verify: git log -1
```

### 4. Update Progress
```
1. Set passes: true in prd.json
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

## Quality Gates (Go-specific)

```
REQUIRED before QA PASS:
□ go build ./...     → zero errors
□ go vet ./...       → zero warnings
□ go test ./...      → all pass
□ All ACs met        → checked one by one
□ No safety bypass   → rate limiter, validation, audit preserved
```

---

## Research Tools

When unsure about implementation details:

```bash
# whatsmeow source code
gh api repos/tulir/whatsmeow/contents/{file.go} --jq '.content' | base64 -d

# whatsmeow issues/bugs
gh search issues "{query}" --repo tulir/whatsmeow

# whatsmeow code search
gh search code "{pattern}" --repo tulir/whatsmeow

# whatsapp-cli reference (similar project)
gh api repos/vicentereig/whatsapp-cli/contents/{file} --jq '.content' | base64 -d

# Local reference docs
cat docs/whatsmeow-connection-flow.md
cat docs/prd/phase3/{shard-file}.md
```

---

## If Stuck

1. **Research first** — use gh CLI to check whatsmeow source/issues
2. **Document blocker** in story notes
3. **Try alternative** approach
4. **If truly blocked after 3 QA cycles** → skip with detailed notes
5. **NEVER** output false completion

---

## Key Rules

1. **Shard = briefing** — read it before implementing, it has everything you need
2. **3-phase pipeline** — dev → qa → devops, always in this order
3. **Max 3 QA cycles** — skip after 3 failures, don't loop forever
4. **gh CLI for research** — don't guess, look up the real API
5. **Existing patterns** — follow CLIError, Formatter, Service Layer from Phase 2
6. **Go 1.25+** — whatsmeow requires it, update go.mod if needed
7. **No scope creep** — implement exactly what the AC says
8. **Handoff is mandatory** — update handoff.md after EVERY story

---

Now begin. Read the current state and proceed with the next story.
