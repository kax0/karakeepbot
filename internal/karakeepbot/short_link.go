package karakeepbot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/Madh93/karakeepbot/internal/validation"
)

// shortLinkTimeout bounds how long resolving a short link can delay saving it.
const shortLinkTimeout = 3 * time.Second

// isShortLink reports whether the URL belongs to a known link shortener.
func isShortLink(u *url.URL) bool {
	switch u.Hostname() {
	case "share.google", "t.co", "bit.ly", "tinyurl.com":
		return true
	case "www.google.com":
		return u.Path == "/share.google" // Second hop of share.google
	default:
		return false
	}
}

// resolveShortLink returns the destination of a short link without requesting
// it. Any other link is returned as is, with no network access.
func resolveShortLink(ctx context.Context, transport http.RoundTripper, link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	if !isShortLink(u) {
		return link, nil
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   shortLinkTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !isShortLink(req.URL) {
				return http.ErrUseLastResponse
			}
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()

	destination, err := response.Location()
	if err != nil {
		return "", fmt.Errorf("received HTTP status: %s: %w", response.Status, err)
	}
	if err := validation.ValidateURL(destination.String()); err != nil {
		return "", err
	}

	return destination.String(), nil
}
