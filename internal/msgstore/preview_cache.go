package msgstore

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

const previewCacheTTL = 24 * time.Hour

// CachedPreview represents a cached link preview.
type CachedPreview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   []byte `json:"-"`
	CachedAt    int64  `json:"cached_at"`
}

// GetCachedPreview returns a cached preview if it exists and hasn't expired.
func (s *MsgStore) GetCachedPreview(url string) (*CachedPreview, error) {
	key := hashURL(url)
	cutoff := time.Now().Add(-previewCacheTTL).Unix()

	var p CachedPreview
	err := s.db.QueryRow(
		`SELECT url, title, description, thumbnail, cached_at FROM preview_cache WHERE url_hash = ? AND cached_at > ?`,
		key, cutoff,
	).Scan(&p.URL, &p.Title, &p.Description, &p.Thumbnail, &p.CachedAt)
	if err != nil {
		return nil, err // sql.ErrNoRows or other
	}
	return &p, nil
}

// SavePreviewCache stores a link preview in the cache.
func (s *MsgStore) SavePreviewCache(url, title, description string, thumbnail []byte) error {
	key := hashURL(url)
	_, err := s.db.Exec(`
		INSERT INTO preview_cache (url_hash, url, title, description, thumbnail, cached_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(url_hash) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			thumbnail = excluded.thumbnail,
			cached_at = excluded.cached_at
	`, key, url, title, description, thumbnail, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("saving preview cache: %w", err)
	}
	return nil
}

// CleanExpiredPreviews removes expired cache entries.
func (s *MsgStore) CleanExpiredPreviews() error {
	cutoff := time.Now().Add(-previewCacheTTL).Unix()
	_, err := s.db.Exec(`DELETE FROM preview_cache WHERE cached_at < ?`, cutoff)
	return err
}

func hashURL(url string) string {
	h := sha256.Sum256([]byte(url))
	return hex.EncodeToString(h[:])
}
