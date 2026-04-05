package msgstore

import "fmt"

// Reaction represents a stored message reaction.
type Reaction struct {
	MessageID string `json:"message_id"`
	ChatJID   string `json:"chat_jid"`
	SenderJID string `json:"sender_jid"`
	Emoji     string `json:"emoji"`
	Timestamp int64  `json:"timestamp"`
}

// SaveReaction upserts a reaction. Empty emoji removes the reaction.
func (s *MsgStore) SaveReaction(r *Reaction) error {
	if r.Emoji == "" {
		// Remove reaction
		_, err := s.db.Exec(
			`DELETE FROM reactions WHERE message_id = ? AND chat_jid = ? AND sender_jid = ?`,
			r.MessageID, r.ChatJID, r.SenderJID,
		)
		if err != nil {
			return fmt.Errorf("removing reaction: %w", err)
		}
		return nil
	}

	_, err := s.db.Exec(`
		INSERT INTO reactions (message_id, chat_jid, sender_jid, emoji, timestamp)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(message_id, chat_jid, sender_jid) DO UPDATE SET
			emoji = excluded.emoji,
			timestamp = excluded.timestamp
	`, r.MessageID, r.ChatJID, r.SenderJID, r.Emoji, r.Timestamp)
	if err != nil {
		return fmt.Errorf("saving reaction: %w", err)
	}
	return nil
}

// GetReactions returns reactions for a message.
func (s *MsgStore) GetReactions(messageID, chatJID string) ([]*Reaction, error) {
	rows, err := s.db.Query(
		`SELECT message_id, chat_jid, sender_jid, emoji, timestamp FROM reactions WHERE message_id = ? AND chat_jid = ? ORDER BY timestamp`,
		messageID, chatJID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying reactions: %w", err)
	}
	defer rows.Close()

	var reactions []*Reaction
	for rows.Next() {
		var r Reaction
		if err := rows.Scan(&r.MessageID, &r.ChatJID, &r.SenderJID, &r.Emoji, &r.Timestamp); err != nil {
			return nil, fmt.Errorf("scanning reaction: %w", err)
		}
		reactions = append(reactions, &r)
	}
	return reactions, rows.Err()
}

// SearchReactionsByEmoji searches reactions by emoji across all chats.
func (s *MsgStore) SearchReactionsByEmoji(emoji string, limit int) ([]*Reaction, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT message_id, chat_jid, sender_jid, emoji, timestamp FROM reactions WHERE emoji = ? ORDER BY timestamp DESC LIMIT ?`,
		emoji, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("searching reactions by emoji: %w", err)
	}
	defer rows.Close()

	var reactions []*Reaction
	for rows.Next() {
		var r Reaction
		if err := rows.Scan(&r.MessageID, &r.ChatJID, &r.SenderJID, &r.Emoji, &r.Timestamp); err != nil {
			return nil, fmt.Errorf("scanning reaction: %w", err)
		}
		reactions = append(reactions, &r)
	}
	return reactions, rows.Err()
}
