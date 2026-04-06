#!/usr/bin/env bash
# install-skill.sh — Install gowa-cli and configure it for your AI coding agent
# Usage: curl -fsSL https://raw.githubusercontent.com/murilloimparavel/gowa-cli/main/install-skill.sh | bash
#
# Supports: Claude Code, Codex, Cursor, Gemini Code Assist, GitHub Copilot, Windsurf, OpenCode
# Idempotent: safe to run multiple times

set -euo pipefail

REPO="murilloimparavel/gowa-cli"
BINARY="gowa"
VERSION="${GOWA_VERSION:-latest}"

# --- Colors (disabled if NO_COLOR or non-TTY) ---
if [[ -t 1 ]] && [[ -z "${NO_COLOR:-}" ]]; then
  GREEN='\033[0;32m'; YELLOW='\033[1;33m'; BLUE='\033[0;34m'; RED='\033[0;31m'; RESET='\033[0m'
else
  GREEN=''; YELLOW=''; BLUE=''; RED=''; RESET=''
fi

info()  { echo -e "${BLUE}[info]${RESET}  $*"; }
ok()    { echo -e "${GREEN}[ok]${RESET}    $*"; }
warn()  { echo -e "${YELLOW}[warn]${RESET}  $*"; }
fail()  { echo -e "${RED}[error]${RESET} $*" >&2; exit 1; }

# --- Detect OS and Architecture ---
detect_platform() {
  local os arch

  case "$(uname -s)" in
    Linux*)   os="Linux" ;;
    Darwin*)  os="Darwin" ;;
    MINGW*|MSYS*|CYGWIN*) os="Windows" ;;
    *)        fail "Unsupported OS: $(uname -s)" ;;
  esac

  case "$(uname -m)" in
    x86_64|amd64)   arch="x86_64" ;;
    aarch64|arm64)   arch="arm64" ;;
    *)               fail "Unsupported architecture: $(uname -m)" ;;
  esac

  echo "${os}_${arch}"
}

# --- Install Binary ---
install_binary() {
  if command -v gowa &>/dev/null; then
    local current
    current=$(gowa version --quiet 2>/dev/null || echo "unknown")
    ok "gowa already installed (version: ${current})"
    return 0
  fi

  info "Installing gowa-cli..."
  local platform
  platform=$(detect_platform)

  local install_dir="${GOWA_INSTALL_DIR:-/usr/local/bin}"
  if [[ ! -w "$install_dir" ]]; then
    install_dir="${HOME}/.local/bin"
    mkdir -p "$install_dir"
  fi

  if [[ "$VERSION" == "latest" ]]; then
    local url="https://github.com/${REPO}/releases/latest/download/gowa_${platform}.tar.gz"
  else
    local url="https://github.com/${REPO}/releases/download/${VERSION}/gowa_${platform}.tar.gz"
  fi

  local tmp
  tmp=$(mktemp -d)
  trap "rm -rf '$tmp'" EXIT

  if command -v curl &>/dev/null; then
    curl -fsSL "$url" | tar xz -C "$tmp"
  elif command -v wget &>/dev/null; then
    wget -qO- "$url" | tar xz -C "$tmp"
  else
    # Fallback to go install
    if command -v go &>/dev/null; then
      warn "No curl/wget found, using 'go install'"
      go install "github.com/${REPO}@${VERSION}"
      ok "Installed via go install"
      return 0
    fi
    fail "No curl, wget, or go found. Install one of them first."
  fi

  mv "$tmp/gowa" "$install_dir/gowa"
  chmod +x "$install_dir/gowa"
  ok "Installed gowa to ${install_dir}/gowa"

  # Check if install_dir is in PATH
  if ! echo "$PATH" | tr ':' '\n' | grep -qx "$install_dir"; then
    warn "${install_dir} is not in your PATH. Add it:"
    warn "  export PATH=\"${install_dir}:\$PATH\""
  fi
}

# --- Agent Configuration ---
AGENT_CONFIGS_URL="https://raw.githubusercontent.com/${REPO}/main/agent-configs"

install_agent_config() {
  local agent="$1"
  local target_dir="$2"
  local target_file="$3"
  local source_file="$4"

  mkdir -p "$target_dir"

  if [[ -f "$target_file" ]]; then
    ok "${agent}: config already exists at ${target_file}"
    return 0
  fi

  # Try local copy first (if running from repo), then remote
  local local_path
  local_path="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/agent-configs/${source_file}"

  if [[ -f "$local_path" ]]; then
    cp "$local_path" "$target_file"
  elif command -v curl &>/dev/null; then
    curl -fsSL "${AGENT_CONFIGS_URL}/${source_file}" -o "$target_file"
  elif command -v wget &>/dev/null; then
    wget -q "${AGENT_CONFIGS_URL}/${source_file}" -O "$target_file"
  else
    warn "${agent}: could not download config (no curl/wget)"
    return 1
  fi

  ok "${agent}: installed config to ${target_file}"
}

configure_agents() {
  info "Detecting AI coding agents..."
  local found=0

  # Claude Code
  if [[ -d ".claude" ]] || command -v claude &>/dev/null; then
    install_agent_config "Claude Code" \
      ".claude/skills" \
      ".claude/skills/gowa.md" \
      "claude-code.md"
    found=$((found + 1))
  fi

  # Codex (OpenAI)
  if [[ -d ".codex" ]] || command -v codex &>/dev/null; then
    install_agent_config "Codex" \
      "." \
      "codex.md" \
      "codex.md"
    found=$((found + 1))
  fi

  # Cursor
  if [[ -d ".cursor" ]]; then
    install_agent_config "Cursor" \
      ".cursor/rules" \
      ".cursor/rules/gowa.mdc" \
      "cursor.mdc"
    found=$((found + 1))
  fi

  # Gemini Code Assist
  if [[ -f ".gemini/settings.json" ]] || [[ -d ".gemini" ]]; then
    install_agent_config "Gemini" \
      ".gemini/skills" \
      ".gemini/skills/gowa.md" \
      "gemini.md"
    found=$((found + 1))
  fi

  # GitHub Copilot
  if [[ -d ".github/copilot" ]] || [[ -f ".github/copilot-instructions.md" ]]; then
    install_agent_config "Copilot" \
      ".github" \
      ".github/copilot-instructions-gowa.md" \
      "copilot.md"
    found=$((found + 1))
  fi

  # Windsurf
  if [[ -d ".windsurf" ]] || [[ -f ".windsurfrules" ]]; then
    install_agent_config "Windsurf" \
      ".windsurf" \
      ".windsurf/gowa.md" \
      "windsurf.md"
    found=$((found + 1))
  fi

  # OpenCode
  if [[ -f ".opencode.json" ]] || command -v opencode &>/dev/null; then
    install_agent_config "OpenCode" \
      "." \
      ".opencode-gowa.md" \
      "opencode.md"
    found=$((found + 1))
  fi

  if [[ $found -eq 0 ]]; then
    warn "No AI coding agents detected in this directory."
    info "Supported agents: Claude Code, Codex, Cursor, Gemini, Copilot, Windsurf, OpenCode"
    info "Run this script from a project directory where your agent is configured."
  else
    ok "Configured ${found} agent(s)"
  fi
}

# --- Main ---
main() {
  echo ""
  echo "  gowa-cli skill installer"
  echo "  ========================"
  echo ""

  install_binary
  configure_agents

  echo ""
  ok "Done! Next steps:"
  info "  1. Pair your WhatsApp:  gowa pair"
  info "  2. Start the daemon:   gowa daemon start"
  info "  3. Test connection:    gowa daemon status --json"
  echo ""
}

main "$@"
