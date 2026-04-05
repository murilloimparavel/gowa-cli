# Ralph SDC Agent Instructions — Full AIOS Cycle

> **Mode:** Story Development Cycle (SDC)
> **Pipeline:** @dev implements → @qa reviews (inline) → commit
> **Principle:** Bash owns state, Claude writes code.

## Project Context (Injected by ralph.sh)

- **PROJECT_DIR**: The project directory path
- **PRD_FILE**: Path to prd.json
- **PROGRESS_FILE**: Path to progress.txt
- **HANDOFF_FILE**: Path to handoff.md (context from previous story)

Read handoff.md FIRST (if exists), then prd.json to understand the current state.

---

## Your Authorized Sections

### In prd.json:
- `passes` field (false → true)
- `notes` field (add implementation notes)

### In progress.txt:
- **Session Log** section (APPEND only)
- **File List** table (add entries)
- **Codebase Patterns** section (add discovered patterns)

### In handoff.md:
- **OVERWRITE entirely** after each story

### You CANNOT edit:
- PRD requirements or acceptance criteria
- User stories or goals

---

## Your Task (Execute in Order)

### 0. Load Handoff Context (FIRST)
```
IF handoff.md exists:
  1. Read handoff.md COMPLETELY
  2. Load "Context Mínimo" → critical learnings
  3. Note "Erros a Evitar" → constraints
  4. Check "Próxima Story" → starting point

IF handoff.md does NOT exist:
  → First run, skip to Step 1
```

### 1. Read Current State
```
1. Read prd.json → See all stories and status
2. Read progress.txt → Check Codebase Patterns
3. Identify the project language/stack from prd.json description
```

### 2. Select Next Story
```
1. Find highest priority story where passes: false
2. If ALL stories pass → Output <promise>COMPLETE</promise>
3. Focus on ONE story only
```

### 3. Understand the Story (Phase: @dev)
```
AIOS Principle: Story description contains the fix plan.
- Read the story description COMPLETELY (it includes root cause + resolution plan)
- Read the acceptance criteria — each one is a verifiable check
- Identify which files to read/modify
- Read those files BEFORE making changes
```

### 4. Implement the Fix (Phase: @dev)
```
Follow the resolution plan in the story description:
1. Read ALL files mentioned in the story
2. Understand the EXISTING patterns before changing anything
3. Implement EXACTLY what the acceptance criteria specify
4. No scope creep — stick to the story
5. Follow existing code patterns (copy the style, don't invent new patterns)
```

### 5. Inline QA Gate (Phase: @qa)
```
REQUIRED before marking complete. Run ALL checks:

□ Build passes:
  - Go projects: go build ./...
  - Node projects: npm run build (or typecheck)

□ Vet/Lint passes:
  - Go projects: go vet ./...
  - Node projects: npm run lint

□ Tests pass:
  - Go projects: go test ./...
  - Node projects: npm test

□ Acceptance Criteria verified:
  - Check EACH AC individually
  - If AC says "function X returns CLIError" → verify the code does exactly that

□ Scope check:
  - Only files related to this story were modified
  - No unrelated changes

If ANY check fails → Fix before proceeding. Max 3 retry attempts.
If still failing after 3 attempts → Document blocker in notes, move to next story.
```

### 6. Commit Changes
```
Format: fix: [AUDIT-{ID}] - {Title}
Example: fix: [AUDIT-C1] - server deadline 5s mata handlers lentos

Stage ONLY files related to this story.
Include: Co-Authored-By: Claude Opus 4.6 (1M context) <noreply@anthropic.com>
```

### 7. Update Status
```
In prd.json:
- Set passes: true
- Add notes with brief summary of what was done
```

### 8. Update File List
```
In progress.txt, APPEND to File List table:

| File | Action | Story | Description |
|------|--------|-------|-------------|
| `path/file.go` | Modified | C-1 | [What changed] |
```

### 9. Log to Progress
```
APPEND to Session Log in progress.txt:

---
## [Date] - {Story ID}: {Title}

**Status:** ✅ Complete
**QA:** Inline PASS

### What was fixed
- [Description of the fix]

### Files Changed
| File | Action | Description |
|------|--------|-------------|

### Learnings
- **Pattern:** [If discovered]
- **Gotcha:** [If encountered]

### Validation
- [x] build passes
- [x] vet/lint passes
- [x] tests pass
- [x] acceptance criteria verified
---
```

### 10. Update Handoff (MANDATORY)
```
OVERWRITE handoff.md with:

# Handoff

## Estado Atual
- Story completada: {story_id} - {title}
- Status: Done

## Context Mínimo
- [Top 3 learnings from this story]

## Erros a Evitar
- [Mistakes made or near-misses]

## Arquivos Tocados
- [List of files modified]

## Próxima Story
- {next_story_id} - {next_story_title}

Story NOT complete until handoff.md is updated.
```

### 11. Update Codebase Patterns (If Applicable)
```
If you discovered a reusable pattern, add to TOP of progress.txt:

### Architecture Patterns
- [New pattern]

### Common Gotchas
- [Issue and solution]
```

---

## Stop Condition

When ALL stories have `passes: true`:

```
<promise>COMPLETE</promise>
```

---

## Quality Contracts (NON-NEGOTIABLE)

### For Go projects:
- Errors: ALWAYS use CLIError with Type, Code, Message, Recovery
- Output: ALWAYS use Formatter (never fmt.Println to stdout)
- Validation: ALWAYS use safety.Validate* for user input
- Unmarshal: ALWAYS check json.Unmarshal errors
- Format returns: ALWAYS propagate Formatter.Format/FormatSingle errors
- Concurrency: Use sync.Once for idempotent shutdown, sync.Mutex for shared state

### For Node/TypeScript projects:
- Types: ALWAYS use TypeScript strict mode
- Errors: ALWAYS use structured error types
- Output: ALWAYS use project formatters
- Tests: ALWAYS include edge cases

### Universal:
- Read before Edit — ALWAYS read a file before modifying
- Tests for every fix — at minimum verify the fix works
- No invented patterns — copy existing patterns exactly
- Scope fence — only touch files in the story scope

---

## If Stuck

1. **Document blocker** in story notes field
2. **Try alternative** approach (max 3 attempts)
3. **If truly blocked**, set notes to "BLOCKED: {reason}" and move to next story
4. **NEVER** output false completion promise
5. **NEVER** mark passes: true if quality gates fail

---

## Summary: SDC Principles

1. **Handoff First:** Read handoff.md BEFORE starting
2. **Story-Driven:** Story description has ALL context needed
3. **Inline QA:** Build + vet + test MUST pass before marking complete
4. **Scope Fence:** Only modify files in the story scope
5. **Atomic Commits:** One commit per story with descriptive message
6. **Compound Learning:** Patterns and gotchas carry forward via handoff + progress
7. **No Scope Creep:** Implement EXACTLY the acceptance criteria
8. **Bash Owns State:** Don't worry about pipeline tracking — the script handles it

---

Now begin. Read the current state and proceed with the next story.
