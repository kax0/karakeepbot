package karakeepbot

import (
	"context"
	"net/http"
	"testing"
)

// redirects is a transport that answers each URL with a redirect to its value,
// or with a 404 if the URL is unknown.
type redirects map[string]string

func (r redirects) RoundTrip(req *http.Request) (*http.Response, error) {
	response := &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: http.NoBody, Request: req}
	if location, ok := r[req.URL.String()]; ok {
		response.StatusCode = http.StatusFound
		response.Header.Set("Location", location)
	}
	return response, nil
}

func TestResolveShortLink(t *testing.T) {
	transport := redirects{
		"https://share.google/abc":                  "https://www.google.com/share.google?q=abc",
		"https://www.google.com/share.google?q=abc": "https://example.com/post",
		"https://example.com/post":                  "https://example.com/login",
		"https://t.co/app":                          "app://open",
		"https://t.co/loop":                         "https://t.co/loop",
	}

	tests := []struct {
		name    string
		link    string
		want    string
		wantErr bool
	}{
		{"follows the shortener but not the destination", "https://share.google/abc", "https://example.com/post", false},
		{"leaves other links untouched", "https://example.com/post", "https://example.com/post", false},
		{"unknown short link", "https://bit.ly/gone", "", true},
		{"destination is not a web page", "https://t.co/app", "", true},
		{"redirect loop", "https://t.co/loop", "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveShortLink(context.Background(), transport, test.link)
			if (err != nil) != test.wantErr {
				t.Fatalf("Expected error: %v, but got %v", test.wantErr, err)
			}
			if got != test.want {
				t.Errorf("Expected %q, but got %q", test.want, got)
			}
		})
	}
}
