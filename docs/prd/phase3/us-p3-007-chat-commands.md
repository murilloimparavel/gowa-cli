# US-P3-007: Adapt Chat Commands for Local SQLite

> **DEFERRED TO PHASE 3.1** — Chat enhancements (FTS5 search, `chat read`, `chat search`, unread tracking) are valuable but not MVP. For v1, existing `chat list` and `chat messages` commands work via the Messenger/daemon interface. Local SQLite queries for offline access come in Phase 3.1.

**As a user, I want to query my chat history from local storage so that I can see messages instantly without server round-trips.**

**New and modified subcommands:**

```bash
gowa chat list                              # List all chats (local SQLite)
gowa chat list --unread                     # Only chats with unread messages
gowa chat list --limit 20                   # Limit results
gowa chat list --search "john"              # Search by chat name

gowa chat messages <jid>                    # Messages from a chat
gowa chat messages <jid> --limit 50         # Limit messages
gowa chat messages <jid> --since 2026-03-19T00:00:00Z
gowa chat messages <jid> --until 2026-03-19T23:59:59Z
gowa chat messages <jid> --search "keyword" # Search within chat

gowa chat read <jid>                        # NEW: Mark chat as read
gowa chat search "keyword"                  # NEW: Full-text search across ALL chats
gowa chat search "keyword" --limit 20       # Limit search results
```

**Chat query abstraction** (similar to Messenger pattern):

```go
type MessageQuery struct {
    JID    string
    Limit  int
    Since  string
    Until  string
    Search string
}

type ChatQuerier interface {
    GetMessages(ctx context.Context, q MessageQuery) ([]*Message, error)
    GetChats(ctx context.Context, limit int, unreadOnly bool) ([]*Chat, error)
    SearchMessages(ctx context.Context, query string, limit int) ([]*Message, error)
}

// DaemonChatQuerier - queries daemon via socket
// DirectChatQuerier - queries local SQLite directly (on-demand mode)
// RESTChatQuerier   - existing HTTP client (backward compat)
```

**New subcommands to add:**

```go
// cmd/chat.go additions

var chatReadCmd = &cobra.Command{
    Use:   "read <jid>",
    Short: "Mark chat as read",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        querier := NewChatQuerier(runCtx)
        if err := querier.MarkRead(args[0]); err != nil {
            return err
        }
        return runCtx.Formatter.FormatSingle(map[string]string{
            "jid":    args[0],
            "status": "read",
        })
    },
}

var chatSearchCmd = &cobra.Command{
    Use:   "search <query>",
    Short: "Full-text search across all chats",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        limit, _ := cmd.Flags().GetInt("limit")
        querier := NewChatQuerier(runCtx)
        messages, err := querier.SearchMessages(args[0], limit)
        if err != nil {
            return err
        }
        return runCtx.Formatter.Format(messages, []output.Column{
            {Name: "CHAT", Field: "chat_jid"},
            {Name: "FROM", Field: "sender_jid"},
            {Name: "TEXT", Field: "text"},
            {Name: "TIME", Field: "timestamp"},
        })
    },
}
```

**Modify existing chatListCmd:**
- Add `--unread` flag
- In daemon/on-demand mode: query local SQLite
- In REST mode: use existing HTTP client (unchanged behavior)

**Output format for chat list (table mode):**
```
JID                          NAME            LAST MESSAGE         UNREAD  TIME
5511999999999@s.whatsapp.net John Smith      Hey, how are you?    3       2m ago
5511888888888@s.whatsapp.net Jane Doe        See you tomorrow     0       1h ago
120363...@g.us               Team Group      Meeting at 3pm       12      30m ago
```

**Output format for chat messages (table mode):**
```
ID       FROM          TYPE  TEXT                          TIME
ABC123   5511999...    text  Hello, how are you?           2026-03-19 10:30
DEF456   me            text  I'm good, thanks!             2026-03-19 10:31
GHI789   5511999...    image [Image] Check this out         2026-03-19 10:32
```

**Acceptance Criteria:**
- [ ] `gowa chat list` shows chats with name, last message, unread count, relative timestamp
- [ ] `gowa chat list --unread` filters to chats with unread > 0
- [ ] `gowa chat messages <jid>` shows messages with sender, type, text, timestamp
- [ ] `gowa chat read <jid>` marks chat as read locally AND on WhatsApp (via daemon)
- [ ] `gowa chat search "keyword"` performs FTS5 search across all chats
- [ ] FTS5 fallback to LIKE when unavailable
- [ ] All commands support `--json` and `--quiet` output
- [ ] Works offline (queries local SQLite even when WhatsApp is disconnected)
- [ ] REST mode falls back to existing HTTP behavior
- [ ] Relative timestamps in table mode (2m ago, 1h ago, yesterday, 2026-03-18)

## Nota: Deferred para Phase 3.1

Esta story está deferred. Para v1, os comandos `chat list` e `chat messages` existentes funcionam via REST mode. Queries locais ao SQLite vêm na Phase 3.1.

## Referências para implementação futura

| O que | Onde |
|-------|------|
| Schema messages.db | Definido em US-P3-002 |
| ChatQuerier interface | Definido em US-P3-002 (com context + MessageQuery) |
| whatsapp-cli search implementation | `internal/store/store.go` (ListMessages, SearchContacts) |
| FTS5 docs (Phase 3.1) | Web: sqlite.org/fts5.html |
