package whatsapp

import (
	"context"
	"strings"

	"go.mau.fi/whatsmeow"
)

// ChannelSummary is a lightweight representation of a subscribed WhatsApp channel.
type ChannelSummary struct {
	JID             string `json:"jid"`
	Name            string `json:"name"`
	Description     string `json:"description,omitempty"`
	SubscriberCount int    `json:"subscriber_count"`
	Verified        bool   `json:"verified"`
}

// ChannelMessage represents a message from a WhatsApp channel.
type ChannelMessage struct {
	ServerID   int    `json:"server_id"`
	MessageID  string `json:"message_id"`
	Type       string `json:"type"`
	Timestamp  int64  `json:"timestamp"`
	Text       string `json:"text,omitempty"`
	ViewsCount int    `json:"views_count"`
}

// GetSubscribedChannels returns all channels the user is subscribed to.
func (w *WaClient) GetSubscribedChannels(ctx context.Context) ([]ChannelSummary, error) {
	newsletters, err := w.client.GetSubscribedNewsletters(ctx)
	if err != nil {
		return nil, wrapError("getting subscribed channels", err)
	}

	channels := make([]ChannelSummary, len(newsletters))
	for i, nl := range newsletters {
		channels[i] = ChannelSummary{
			JID:             nl.ID.String(),
			Name:            nl.ThreadMeta.Name.Text,
			Description:     nl.ThreadMeta.Description.Text,
			SubscriberCount: nl.ThreadMeta.SubscriberCount,
			Verified:        string(nl.ThreadMeta.VerificationState) == "VERIFIED",
		}
	}
	return channels, nil
}

// GetChannelMessages returns messages from a channel.
func (w *WaClient) GetChannelMessages(ctx context.Context, channelJID string, count int) ([]ChannelMessage, error) {
	jid, err := parseJID(channelJID)
	if err != nil {
		return nil, err
	}

	params := &whatsmeow.GetNewsletterMessagesParams{
		Count: count,
	}

	msgs, err := w.client.GetNewsletterMessages(ctx, jid, params)
	if err != nil {
		return nil, wrapError("getting channel messages", err)
	}

	messages := make([]ChannelMessage, len(msgs))
	for i, m := range msgs {
		cm := ChannelMessage{
			ServerID:   int(m.MessageServerID),
			MessageID:  string(m.MessageID),
			Type:       m.Type,
			Timestamp:  m.Timestamp.Unix(),
			ViewsCount: m.ViewsCount,
		}
		// Extract text from the message proto
		if m.Message != nil {
			if m.Message.Conversation != nil {
				cm.Text = *m.Message.Conversation
			} else if ext := m.Message.GetExtendedTextMessage(); ext != nil {
				cm.Text = ext.GetText()
			} else if img := m.Message.GetImageMessage(); img != nil {
				cm.Text = img.GetCaption()
				if cm.Type == "" {
					cm.Type = "image"
				}
			} else if vid := m.Message.GetVideoMessage(); vid != nil {
				cm.Text = vid.GetCaption()
				if cm.Type == "" {
					cm.Type = "video"
				}
			} else if doc := m.Message.GetDocumentMessage(); doc != nil {
				cm.Text = doc.GetTitle()
				if cm.Type == "" {
					cm.Type = "document"
				}
			}
			if cm.Type == "" {
				cm.Type = "text"
			}
		}
		messages[i] = cm
	}
	return messages, nil
}

// SubscribeChannel subscribes to a channel via invite link.
// The invite link can be a full URL or just the invite code.
func (w *WaClient) SubscribeChannel(ctx context.Context, inviteLink string) (*ChannelSummary, error) {
	// Extract invite code from full URL
	code := inviteLink
	if strings.Contains(code, "/") {
		parts := strings.Split(code, "/")
		code = parts[len(parts)-1]
	}

	// Step 1: Resolve invite to newsletter info
	info, err := w.client.GetNewsletterInfoWithInvite(ctx, code)
	if err != nil {
		return nil, wrapError("resolving channel invite", err)
	}

	// Step 2: Follow the channel
	if err := w.client.FollowNewsletter(ctx, info.ID); err != nil {
		return nil, wrapError("subscribing to channel", err)
	}

	return &ChannelSummary{
		JID:             info.ID.String(),
		Name:            info.ThreadMeta.Name.Text,
		Description:     info.ThreadMeta.Description.Text,
		SubscriberCount: info.ThreadMeta.SubscriberCount,
		Verified:        string(info.ThreadMeta.VerificationState) == "VERIFIED",
	}, nil
}

// UnsubscribeChannel unsubscribes from a channel.
func (w *WaClient) UnsubscribeChannel(ctx context.Context, channelJID string) error {
	jid, err := parseJID(channelJID)
	if err != nil {
		return err
	}
	return w.client.UnfollowNewsletter(ctx, jid)
}
