#!/bin/bash
# =================================================================
# GOWA CLI — Ultimate End-to-End Test Battery v1.0.0
# =================================================================
# Prerequisitos:
#   1. Build: make build
#   2. Pair:  bin/gowa pair
#   3. Rodar: bash tests/e2e-test.sh [NUMERO_DESTINO]
# =================================================================

set -euo pipefail

GOWA="bin/gowa"
DEST="${1:-}"
PASS=0
FAIL=0
SKIP=0
RESULTS=()

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
NC='\033[0m'

# ─────────────────────────────────────────────
# Helpers
# ─────────────────────────────────────────────

test_pass() {
  PASS=$((PASS + 1))
  RESULTS+=("${GREEN}PASS${NC} $1")
  echo -e "  ${GREEN}✓${NC} $1"
}

test_fail() {
  FAIL=$((FAIL + 1))
  RESULTS+=("${RED}FAIL${NC} $1 — $2")
  echo -e "  ${RED}✗${NC} $1 — $2"
}

test_skip() {
  SKIP=$((SKIP + 1))
  RESULTS+=("${YELLOW}SKIP${NC} $1 — $2")
  echo -e "  ${YELLOW}○${NC} $1 — $2"
}

run_test() {
  local name="$1"
  local cmd="$2"
  local expect_exit="${3:-0}"

  local output
  local exit_code=0
  output=$(eval "$cmd" 2>&1) || exit_code=$?

  if [[ "$exit_code" -eq "$expect_exit" ]]; then
    test_pass "$name"
  else
    test_fail "$name" "exit=$exit_code (expected $expect_exit): $(echo "$output" | head -3)"
  fi
}

run_test_json() {
  local name="$1"
  local cmd="$2"

  local output
  local exit_code=0
  output=$(eval "$cmd" 2>&1) || exit_code=$?

  if [[ "$exit_code" -ne 0 ]]; then
    test_fail "$name" "exit=$exit_code"
    return
  fi

  if echo "$output" | jq empty 2>/dev/null; then
    test_pass "$name"
  else
    test_fail "$name" "output is not valid JSON"
  fi
}

# ─────────────────────────────────────────────
# Pre-flight
# ─────────────────────────────────────────────

echo ""
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  GOWA CLI — E2E Test Battery v1.0.0${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo ""

if [[ ! -x "$GOWA" ]]; then
  echo -e "${RED}ERROR: $GOWA not found or not executable${NC}"
  echo "  Run: make build"
  exit 1
fi

# ─────────────────────────────────────────────
# 1. CORE CLI & AGENT EXPERIENCE (AX)
# ─────────────────────────────────────────────

echo -e "${CYAN}[1/9] Core CLI & AX${NC}"

run_test "version" "$GOWA version"
run_test_json "version --json" "$GOWA version --json"
run_test "context (default)" "$GOWA context"
run_test_json "context --json" "$GOWA context --json"

# Validate context keys
CONTEXT_OUT=$($GOWA context --json)
if echo "$CONTEXT_OUT" | jq -e 'has("daemon") and has("config") and has("rate_limit")' >/dev/null; then
  test_pass "context JSON schema"
else
  test_fail "context JSON schema" "missing expected top-level keys"
fi

echo ""

# ─────────────────────────────────────────────
# 2. DAEMON MANAGEMENT
# ─────────────────────────────────────────────

echo -e "${CYAN}[2/9] Daemon Management${NC}"

# Force clean start for reliability
echo -e "  Cleaning up previous daemons..."
$GOWA daemon stop 2>/dev/null || true
pkill gowa 2>/dev/null || true
sleep 1

echo -e "  Starting daemon..."
$GOWA daemon start 2>/dev/null || true

# Wait for daemon to be ready AND connected
DAEMON_READY=false
for i in {1..10}; do
  if $GOWA daemon status --json 2>/dev/null | jq -e '.running == true' >/dev/null; then
    DAEMON_READY=true
    break
  fi
  sleep 1
done

if $DAEMON_READY; then
  test_pass "daemon start & ready"
  run_test_json "daemon status --json" "$GOWA daemon status --json"
  run_test "daemon logs" "$GOWA daemon logs"
else
  test_fail "daemon start" "failed to reach 'running' state after 10s"
fi

echo ""

# ─────────────────────────────────────────────
# 3. ACCOUNT & ALIAS
# ─────────────────────────────────────────────

echo -e "${CYAN}[3/9] Account & Alias${NC}"

run_test "account list" "$GOWA account list"
run_test_json "account list --json" "$GOWA account list --json"
run_test "alias list" "$GOWA alias list"
run_test_json "alias list --json" "$GOWA alias list --json"

echo ""

# ─────────────────────────────────────────────
# 4. PRIVACY
# ─────────────────────────────────────────────

echo -e "${CYAN}[4/9] Privacy${NC}"

run_test "privacy list" "$GOWA privacy list"
run_test_json "privacy list --json" "$GOWA privacy list --json"
run_test "privacy check (dummy)" "$GOWA privacy check 123@s.whatsapp.net"

echo ""

# ─────────────────────────────────────────────
# 5. CHATS & CONTACTS
# ─────────────────────────────────────────────

echo -e "${CYAN}[5/9] Chats & Contacts${NC}"

if $DAEMON_READY; then
  run_test "contact list" "$GOWA contact list --limit 2"
  run_test "chat list" "$GOWA chat list --limit 2"
  run_test "chat unread" "$GOWA chat unread"
  run_test "chat search" "$GOWA chat search test"
else
  test_skip "chats/contacts" "daemon not ready"
fi

echo ""

# ─────────────────────────────────────────────
# 6. OUTPUT FORMATS & FIELDS
# ─────────────────────────────────────────────

echo -e "${CYAN}[6/9] Output Formats & Fields${NC}"

run_test "format: csv" "$GOWA account list --output csv | grep -q ','"
run_test "format: tsv" "$GOWA account list --output tsv | grep -q $'\t'"
run_test "format: jsonl" "$GOWA account list --output jsonl | head -n 1 | jq empty"

# Fields selection
FIELDS_OUT=$($GOWA account list --fields name --output json 2>/dev/null || echo "[]")
if echo "$FIELDS_OUT" | jq -e '.[0] | has("name") and (keys | length == 1)' >/dev/null; then
  test_pass "fields selection (--fields name)"
else
  test_fail "fields selection" "output has incorrect fields or more than requested"
fi

echo ""

# ─────────────────────────────────────────────
# 7. SECURITY GATES
# ─────────────────────────────────────────────

echo -e "${CYAN}[7/9] Security Gates${NC}"

# Read-only mode should block send even with --accept-risk
run_test "read-only blocks send" "$GOWA send text --to 12345 --accept-risk --read-only 'test'" 2

echo ""

# ─────────────────────────────────────────────
# 8. ADVANCED SEND (DRY RUN)
# ─────────────────────────────────────────────

echo -e "${CYAN}[8/9] Advanced Send (Dry Run)${NC}"

if $DAEMON_READY; then
  run_test "send reaction (dry-run)" "$GOWA send reaction --to 5511999999999@s.whatsapp.net --message-id TEST --dry-run 👍"
  run_test "send edit (dry-run)" "$GOWA send edit --to 5511999999999@s.whatsapp.net --message-id TEST --dry-run 'edited'"
  run_test "send delete (dry-run)" "$GOWA send delete --to 5511999999999@s.whatsapp.net --message-id TEST --dry-run"
else
  test_skip "advanced send" "daemon not ready"
fi

echo ""

# ─────────────────────────────────────────────
# 9. REAL WORLD SEND (Conditional)
# ─────────────────────────────────────────────

echo -e "${CYAN}[9/9] Real World Send${NC}"

if [[ -n "$DEST" ]] && $DAEMON_READY; then
  TIMESTAMP=$(date +%H:%M:%S)
  run_test "real send text" "$GOWA send text --to $DEST --accept-risk 'E2E Battery v1.0.0 — $TIMESTAMP'"
else
  test_skip "real send" "DEST not provided or daemon not running"
fi

echo ""

# ─────────────────────────────────────────────
# SUMMARY
# ─────────────────────────────────────────────

TOTAL=$((PASS + FAIL + SKIP))

echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  RESULTS${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo ""

for r in "${RESULTS[@]}"; do
  echo -e "  $r"
done

echo ""
echo -e "${CYAN}───────────────────────────────────────────────${NC}"
echo -e "  ${GREEN}PASS: $PASS${NC}  ${RED}FAIL: $FAIL${NC}  ${YELLOW}SKIP: $SKIP${NC}  TOTAL: $TOTAL"
echo -e "${CYAN}───────────────────────────────────────────────${NC}"

if [[ $FAIL -gt 0 ]]; then
  echo ""
  echo -e "  ${RED}⚠ Some tests failed!${NC}"
  exit 1
else
  echo ""
  echo -e "  ${GREEN}All tests passed!${NC}"
  exit 0
fi
