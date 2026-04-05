package whatsapp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var urlRegex = regexp.MustCompile(`https?://[^\s<>"]+`)

// LinkPreview holds OGP metadata for a URL.
type LinkPreview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   []byte `json:"-"`
}

// ExtractFirstURL finds the first HTTP(S) URL in a text string.
func ExtractFirstURL(text string) string {
	match := urlRegex.FindString(text)
	return match
}

// FetchLinkPreview fetches OGP metadata for a URL with a timeout.
func FetchLinkPreview(ctx context.Context, rawURL string, timeout time.Duration) (*LinkPreview, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GowaBot/1.0)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, rawURL)
	}

	// Limit read to 512KB for safety
	body := io.LimitReader(resp.Body, 512*1024)
	preview, err := parseOGP(body, rawURL)
	if err != nil {
		return nil, err
	}

	// Fetch thumbnail if og:image present
	if preview.Thumbnail == nil && preview.Title != "" {
		// Try to fetch thumbnail from og:image (extracted during parse)
		// This is handled by the caller if needed
	}

	return preview, nil
}

// parseOGP extracts Open Graph Protocol meta tags from HTML.
func parseOGP(r io.Reader, fallbackURL string) (*LinkPreview, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	preview := &LinkPreview{URL: fallbackURL}
	var imageURL string

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "meta" {
				var property, content string
				for _, a := range n.Attr {
					switch a.Key {
					case "property", "name":
						property = a.Val
					case "content":
						content = a.Val
					}
				}
				switch property {
				case "og:title":
					if preview.Title == "" {
						preview.Title = content
					}
				case "og:description":
					if preview.Description == "" {
						preview.Description = content
					}
				case "og:image":
					if imageURL == "" {
						imageURL = content
					}
				}
			}
			if n.Data == "title" && preview.Title == "" && n.FirstChild != nil {
				preview.Title = n.FirstChild.Data
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	// Truncate for WhatsApp limits
	if len(preview.Title) > 200 {
		preview.Title = preview.Title[:200]
	}
	if len(preview.Description) > 500 {
		preview.Description = preview.Description[:500]
	}

	// Fetch thumbnail
	if imageURL != "" {
		if thumb, err := fetchThumbnail(imageURL); err == nil {
			preview.Thumbnail = thumb
		}
	}

	return preview, nil
}

// fetchThumbnail downloads an image and returns JPEG bytes.
// Limits to 256KB to keep message size reasonable.
func fetchThumbnail(imageURL string) ([]byte, error) {
	if !strings.HasPrefix(imageURL, "http") {
		return nil, fmt.Errorf("invalid image URL")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", imageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GowaBot/1.0)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return nil, err
	}

	return data, nil
}
