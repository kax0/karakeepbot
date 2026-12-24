package karakeepbot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Madh93/go-karakeep"
	"github.com/Madh93/karakeepbot/internal/config"
	"github.com/Madh93/karakeepbot/internal/logging"
)

func TestWaitForTagCompletion(t *testing.T) {
	tests := []struct {
		name          string
		taggingStatus string
		wantErr       bool
		wantRequests  int
	}{
		{"success", `"success"`, false, 1},
		{"failure", `"failure"`, true, 1},
		{"pending until timeout", `"pending"`, false, maxTagRetries},
		// Karakeep clears the status when crawling fails, as tagging never runs.
		{"null", `null`, false, 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"abc","taggingStatus":` + test.taggingStatus + `,"tags":[{"id":"1","name":"telegram","attachedBy":"human"}]}`))
			}))
			defer server.Close()

			client, err := karakeep.NewClientWithResponses(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			kb := &KarakeepBot{
				karakeep: &Karakeep{ClientWithResponses: client},
				logger:   logging.New(&config.LoggingConfig{Level: "error"}),
			}

			bookmark, err := kb.waitForTagCompletion(context.Background(), &KarakeepBookmark{Id: "abc"})
			if (err != nil) != test.wantErr {
				t.Fatalf("Expected error: %v, but got %v", test.wantErr, err)
			}
			if requests != test.wantRequests {
				t.Errorf("Expected %d requests, but got %d", test.wantRequests, requests)
			}
			if !test.wantErr && bookmark.Hashtags() != "#telegram" {
				t.Errorf("Expected the existing hashtags, but got %q", bookmark.Hashtags())
			}
		})
	}
}
