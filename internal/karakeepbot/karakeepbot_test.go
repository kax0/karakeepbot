package karakeepbot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Madh93/go-karakeep"
	"github.com/Madh93/karakeepbot/internal/config"
	"github.com/Madh93/karakeepbot/internal/logging"
	tgbotapi "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestWaitForTagCompletion(t *testing.T) {
	tests := []struct {
		name          string
		taggingStatus string
		wantErr       bool
		wantPolling   bool
	}{
		{"success", `"success"`, false, false},
		{"failure", `"failure"`, true, false},
		{"pending until timeout", `"pending"`, false, true},
		// Karakeep clears the status when crawling fails, as tagging never runs.
		{"null", `null`, false, false},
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
				karakeep:     &Karakeep{ClientWithResponses: client},
				logger:       logging.New(&config.LoggingConfig{Level: "error"}),
				waitInterval: time.Millisecond,
				tagTimeout:   50 * time.Millisecond,
			}

			bookmark, err := kb.waitForTagCompletion(context.Background(), &KarakeepBookmark{Id: "abc"})
			if (err != nil) != test.wantErr {
				t.Fatalf("Expected error: %v, but got %v", test.wantErr, err)
			}
			if polled := requests > 1; polled != test.wantPolling {
				t.Errorf("Expected polling: %v, but got %d requests", test.wantPolling, requests)
			}
			if !test.wantErr && bookmark.Hashtags() != "#telegram" {
				t.Errorf("Expected the existing hashtags, but got %q", bookmark.Hashtags())
			}
		})
	}
}

func TestHandlerRepliesToLinks(t *testing.T) {
	const (
		link     = "https://example.com/post"
		existing = `{"id":"old","taggingStatus":"failure","tags":[{"id":"1","name":"golang","attachedBy":"ai"}]}`
		created  = `{"id":"new","taggingStatus":"success","tags":[{"id":"1","name":"fresh","attachedBy":"ai"}]}`
	)

	tests := []struct {
		name          string
		message       string
		checkStatus   int
		checkResponse string
		createStatus  int
		wantCalls     []string
		wantText      string
	}{
		{
			"new link", link, http.StatusOK, `{"bookmarkId":null}`, http.StatusCreated,
			[]string{"check", "create", "tag", "get new"}, link + "\n\n#fresh",
		},
		{
			"duplicate is left untouched", link, http.StatusOK, `{"bookmarkId":"old"}`, http.StatusOK,
			[]string{"check", "get old"}, link + "\n\n#golang",
		},
		{
			"duplicate only detected on creation", link, http.StatusOK, `{"bookmarkId":null}`, http.StatusOK,
			[]string{"check", "create"}, link + "\n\n#golang",
		},
		{
			"failed check still saves the link", link, http.StatusNotFound, `{}`, http.StatusCreated,
			[]string{"check", "create", "tag", "get new"}, link + "\n\n#fresh",
		},
		{
			"short link with tracking to a duplicate", "https://t.co/abc", http.StatusOK, `{"bookmarkId":"old"}`, http.StatusOK,
			[]string{"check", "get old"}, "https://t.co/abc\n\n#golang",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			respond := func(call string, status int, body string) http.HandlerFunc {
				return func(w http.ResponseWriter, _ *http.Request) {
					calls = append(calls, call)
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(status)
					_, _ = w.Write([]byte(body))
				}
			}
			createBody := created
			if test.createStatus == http.StatusOK {
				createBody = existing
			}

			api := http.NewServeMux()
			api.HandleFunc("GET /bookmarks/check-url", func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("url"); got != link {
					t.Errorf("Expected to check %q, but got %q", link, got)
				}
				respond("check", test.checkStatus, test.checkResponse)(w, r)
			})
			api.HandleFunc("POST /bookmarks", respond("create", test.createStatus, createBody))
			api.HandleFunc("POST /bookmarks/new/tags", respond("tag", http.StatusOK, `{"attached":[]}`))
			api.HandleFunc("GET /bookmarks/new", respond("get new", http.StatusOK, created))
			api.HandleFunc("GET /bookmarks/old", respond("get old", http.StatusOK, existing))
			karakeepServer := httptest.NewServer(api)
			defer karakeepServer.Close()

			var sentText, deletedID string
			telegram := http.NewServeMux()
			telegram.HandleFunc("/bottoken/sendMessage", func(w http.ResponseWriter, r *http.Request) {
				sentText = r.FormValue("text")
				_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":2}}`))
			})
			telegram.HandleFunc("/bottoken/deleteMessage", func(w http.ResponseWriter, r *http.Request) {
				deletedID = r.FormValue("message_id")
				_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
			})
			telegramServer := httptest.NewServer(telegram)
			defer telegramServer.Close()

			client, err := karakeep.NewClientWithResponses(karakeepServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			bot, err := tgbotapi.New("token", tgbotapi.WithSkipGetMe(), tgbotapi.WithServerURL(telegramServer.URL))
			if err != nil {
				t.Fatal(err)
			}
			kb := KarakeepBot{
				karakeep:  &Karakeep{ClientWithResponses: client},
				telegram:  &Telegram{Bot: bot},
				logger:    logging.New(&config.LoggingConfig{Level: "error"}),
				transport: redirects{"https://t.co/abc": link + "?utm_source=x"},
			}

			kb.handler(context.Background(), nil, &TelegramUpdate{Message: &models.Message{ID: 1, From: &models.User{}, Text: test.message}})

			if !slices.Equal(calls, test.wantCalls) {
				t.Errorf("Expected Karakeep calls %q, but got %q", test.wantCalls, calls)
			}
			if sentText != test.wantText {
				t.Errorf("Expected reply %q, but got %q", test.wantText, sentText)
			}
			if deletedID != "1" {
				t.Errorf("Expected the original message to be deleted, but got %q", deletedID)
			}
		})
	}
}
