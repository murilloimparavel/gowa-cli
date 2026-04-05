package whatsapp

import (
	"context"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

// MediaInfo contains metadata about a downloadable media message.
type MediaInfo struct {
	Type     string `json:"type"`     // image, video, audio, document, sticker
	MimeType string `json:"mime_type"`
	FileName string `json:"file_name,omitempty"`
	FileSize uint64 `json:"file_size,omitempty"`
}

// ExtractMediaInfo extracts media metadata from a waE2E.Message proto.
// Returns nil if the message has no downloadable media.
func ExtractMediaInfo(msg *waE2E.Message) *MediaInfo {
	if msg == nil {
		return nil
	}
	if img := msg.GetImageMessage(); img != nil {
		return &MediaInfo{
			Type:     "image",
			MimeType: img.GetMimetype(),
			FileSize: img.GetFileLength(),
		}
	}
	if vid := msg.GetVideoMessage(); vid != nil {
		return &MediaInfo{
			Type:     "video",
			MimeType: vid.GetMimetype(),
			FileSize: vid.GetFileLength(),
		}
	}
	if aud := msg.GetAudioMessage(); aud != nil {
		return &MediaInfo{
			Type:     "audio",
			MimeType: aud.GetMimetype(),
			FileSize: aud.GetFileLength(),
		}
	}
	if doc := msg.GetDocumentMessage(); doc != nil {
		return &MediaInfo{
			Type:     "document",
			MimeType: doc.GetMimetype(),
			FileName: doc.GetFileName(),
			FileSize: doc.GetFileLength(),
		}
	}
	if stk := msg.GetStickerMessage(); stk != nil {
		return &MediaInfo{
			Type:     "sticker",
			MimeType: stk.GetMimetype(),
			FileSize: stk.GetFileLength(),
		}
	}
	return nil
}

// DownloadMedia downloads the media from a message proto.
func (w *WaClient) DownloadMedia(ctx context.Context, msg *waE2E.Message) ([]byte, *MediaInfo, error) {
	info := ExtractMediaInfo(msg)
	if info == nil {
		return nil, nil, fmt.Errorf("message does not contain downloadable media")
	}

	data, err := w.client.DownloadAny(ctx, msg)
	if err != nil {
		return nil, nil, wrapError("downloading media", err)
	}

	return data, info, nil
}

// SuggestFileName generates a filename for downloaded media based on message metadata.
// Uses original filename when available, otherwise generates from message ID and MIME type.
func SuggestFileName(info *MediaInfo, messageID string) string {
	if info.FileName != "" {
		return info.FileName
	}

	ext := extensionFromMIME(info.MimeType)
	return fmt.Sprintf("%s%s", messageID, ext)
}

// extensionFromMIME returns a file extension for common MIME types.
func extensionFromMIME(mimeType string) string {
	switch {
	case strings.HasPrefix(mimeType, "image/jpeg"):
		return ".jpg"
	case strings.HasPrefix(mimeType, "image/png"):
		return ".png"
	case strings.HasPrefix(mimeType, "image/webp"):
		return ".webp"
	case strings.HasPrefix(mimeType, "image/gif"):
		return ".gif"
	case strings.HasPrefix(mimeType, "video/mp4"):
		return ".mp4"
	case strings.HasPrefix(mimeType, "video/3gpp"):
		return ".3gp"
	case strings.HasPrefix(mimeType, "audio/ogg"):
		return ".ogg"
	case strings.HasPrefix(mimeType, "audio/mp4"):
		return ".m4a"
	case strings.HasPrefix(mimeType, "audio/mpeg"):
		return ".mp3"
	case strings.HasPrefix(mimeType, "application/pdf"):
		return ".pdf"
	case strings.Contains(mimeType, "zip"):
		return ".zip"
	default:
		// Try to extract from mime type
		parts := strings.Split(mimeType, "/")
		if len(parts) == 2 {
			return "." + parts[1]
		}
		return ".bin"
	}
}

