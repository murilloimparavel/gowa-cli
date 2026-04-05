package msgstore

import (
	"database/sql"
	"fmt"
)

// GetMessagesAsc returns messages for a chat in chronological order (ASC).
// Used for export where chronological ordering is needed.
// Supports cursor pagination via filter.After (set to last message timestamp to get next page).
func (s *MsgStore) GetMessagesAsc(chatJID string, limit int, filter MessageFilter) ([]*Message, error) {
	if limit <= 0 {
		limit = 500
	}

	query := `SELECT id, chat_jid, sender_jid, timestamp, type, text, media_type, media_path, is_from_me, is_read, reply_to, is_edited, is_revoked FROM messages WHERE chat_jid = ?`
	args := []interface{}{chatJID}

	if filter.After > 0 {
		query += ` AND timestamp > ?`
		args = append(args, filter.After)
	}
	if filter.Until > 0 {
		query += ` AND timestamp <= ?`
		args = append(args, filter.Until)
	}
	if filter.Search != "" {
		query += ` AND text LIKE ? ESCAPE '\'`
		args = append(args, "%"+escapeLike(filter.Search)+"%")
	}

	query += ` ORDER BY timestamp ASC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying messages for export: %w", err)
	}
	defer rows.Close()

	return scanMessages(rows)
}

// CountMessages returns the total number of messages matching the filter for a chat.
// Used for export metadata headers.
func (s *MsgStore) CountMessages(chatJID string, filter MessageFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM messages WHERE chat_jid = ?`
	args := []interface{}{chatJID}

	if filter.After > 0 {
		query += ` AND timestamp > ?`
		args = append(args, filter.After)
	}
	if filter.Until > 0 {
		query += ` AND timestamp <= ?`
		args = append(args, filter.Until)
	}

	var count int64
	err := s.db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting messages: %w", err)
	}
	return count, nil
}

// GetChatJIDs returns all chat JIDs ordered by last message timestamp DESC.
// Used for export-all to iterate over all chats.
func (s *MsgStore) GetChatJIDs() ([]string, error) {
	rows, err := s.db.Query(`SELECT jid FROM chats ORDER BY last_msg_timestamp DESC`)
	if err != nil {
		return nil, fmt.Errorf("querying chat JIDs: %w", err)
	}
	defer rows.Close()

	var jids []string
	for rows.Next() {
		var jid string
		if err := rows.Scan(&jid); err != nil {
			return nil, fmt.Errorf("scanning chat JID: %w", err)
		}
		jids = append(jids, jid)
	}
	return jids, rows.Err()
}

// GetChatByJID returns a single chat by JID, or nil if not found.
func (s *MsgStore) GetChatByJID(jid string) (*Chat, error) {
	var chat Chat
	var isGroup, archived, pinned int
	var name, lastMsgPreview sql.NullString
	var lastMsgTs, mutedUntil sql.NullInt64

	err := s.db.QueryRow(`
		SELECT jid, name, is_group, last_msg_timestamp, last_msg_preview, unread_count, archived, pinned, muted_until
		FROM chats WHERE jid = ?
	`, jid).Scan(
		&chat.JID, &name, &isGroup,
		&lastMsgTs, &lastMsgPreview,
		&chat.UnreadCount, &archived, &pinned, &mutedUntil,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting chat by JID: %w", err)
	}

	chat.Name = name.String
	chat.IsGroup = isGroup != 0
	chat.LastMsgTimestamp = lastMsgTs.Int64
	chat.LastMsgPreview = lastMsgPreview.String
	chat.Archived = archived != 0
	chat.Pinned = pinned != 0
	chat.MutedUntil = mutedUntil.Int64

	return &chat, nil
}

// GetMessageByID returns a single message by its ID and chat JID, or nil if not found.
func (s *MsgStore) GetMessageByID(chatJID, messageID string) (*Message, error) {
	rows, err := s.db.Query(
		`SELECT id, chat_jid, sender_jid, timestamp, type, text, media_type, media_path, is_from_me, is_read, reply_to, is_edited, is_revoked FROM messages WHERE id = ? AND chat_jid = ?`,
		messageID, chatJID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying message by ID: %w", err)
	}
	defer rows.Close()

	msgs, err := scanMessages(rows)
	if err != nil {
		return nil, err
	}
	if len(msgs) == 0 {
		return nil, nil
	}
	return msgs[0], nil
}

// GetMessageRawJSON returns the raw proto bytes for a message.
func (s *MsgStore) GetMessageRawJSON(chatJID, messageID string) (string, error) {
	var rawJSON sql.NullString
	err := s.db.QueryRow(
		`SELECT raw_json FROM messages WHERE id = ? AND chat_jid = ?`,
		messageID, chatJID,
	).Scan(&rawJSON)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("message not found: %s in %s", messageID, chatJID)
	}
	if err != nil {
		return "", fmt.Errorf("querying raw_json: %w", err)
	}
	if rawJSON.String == "" {
		return "", fmt.Errorf("no raw proto stored for message %s (received before proto serialization was enabled)", messageID)
	}
	return rawJSON.String, nil
}

// GetSyncStats returns message and chat counts for sync status display.
func (s *MsgStore) GetSyncStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var totalMessages int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&totalMessages); err != nil {
		return nil, fmt.Errorf("counting messages: %w", err)
	}
	stats["total_messages"] = totalMessages

	var totalChats int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM chats`).Scan(&totalChats); err != nil {
		return nil, fmt.Errorf("counting chats: %w", err)
	}
	stats["total_chats"] = totalChats

	var totalContacts int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM contacts`).Scan(&totalContacts); err != nil {
		return nil, fmt.Errorf("counting contacts: %w", err)
	}
	stats["total_contacts"] = totalContacts

	// Oldest and newest message timestamps
	var oldest, newest sql.NullInt64
	_ = s.db.QueryRow(`SELECT MIN(timestamp) FROM messages`).Scan(&oldest)
	_ = s.db.QueryRow(`SELECT MAX(timestamp) FROM messages`).Scan(&newest)
	stats["oldest_message_ts"] = oldest.Int64
	stats["newest_message_ts"] = newest.Int64

	return stats, nil
}

// GetMediaMessages returns all messages with media types (image, video, audio, document, sticker)
// for a chat, ordered by timestamp ASC. Includes raw_json for proto retrieval.
func (s *MsgStore) GetMediaMessages(chatJID string) ([]*Message, error) {
	rows, err := s.db.Query(`
		SELECT id, chat_jid, sender_jid, timestamp, type, text, media_type, media_path, is_from_me, is_read, reply_to, is_edited, is_revoked
		FROM messages
		WHERE chat_jid = ? AND type IN ('image', 'video', 'audio', 'document', 'sticker')
		ORDER BY timestamp ASC
	`, chatJID)
	if err != nil {
		return nil, fmt.Errorf("querying media messages: %w", err)
	}
	defer rows.Close()

	msgs, err := scanMessages(rows)
	if err != nil {
		return nil, err
	}

	// Load raw_json for each message (needed for proto deserialization)
	for _, m := range msgs {
		var rawJSON sql.NullString
		_ = s.db.QueryRow(`SELECT raw_json FROM messages WHERE id = ? AND chat_jid = ?`, m.ID, m.ChatJID).Scan(&rawJSON)
		m.RawJSON = rawJSON.String
	}

	return msgs, nil
}

// GetLastMessage returns the most recent message in a chat, or nil if empty.
func (s *MsgStore) GetLastMessage(chatJID string) (*Message, error) {
	msgs, err := s.GetMessages(chatJID, 1, MessageFilter{})
	if err != nil {
		return nil, err
	}
	if len(msgs) == 0 {
		return nil, nil
	}
	return msgs[0], nil
}

// GetContactName resolves the display name for a JID.
// Returns push_name, full_name, business_name, or the JID itself as fallback.
func (s *MsgStore) GetContactName(jid string) string {
	var pushName, fullName, businessName sql.NullString
	err := s.db.QueryRow(
		`SELECT push_name, full_name, business_name FROM contacts WHERE jid = ?`, jid,
	).Scan(&pushName, &fullName, &businessName)
	if err != nil {
		return jid
	}
	if pushName.String != "" {
		return pushName.String
	}
	if fullName.String != "" {
		return fullName.String
	}
	if businessName.String != "" {
		return businessName.String
	}
	return jid
}
