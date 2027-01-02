// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

var cliUUIDV4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestIdempotencyKeyMiddleware(t *testing.T) {
	var mu sync.Mutex
	var seenKeys []string
	attempts := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		seenKeys = append(seenKeys, r.Header.Get("Idempotency-Key"))
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/draws" && r.Method == http.MethodPost {
			attempts++
			if attempts == 1 {
				w.Header().Set("Retry-After-Ms", "1")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = io.WriteString(w, `{"error":"service_unavailable"}`)
				return
			}
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()

	client := xtwitterscraper.NewClient(
		option.WithAPIKey("xq_test"),
		option.WithBaseURL(server.URL+"/v1/"),
		option.WithHTTPClient(server.Client()),
		option.WithMaxRetries(2),
		option.WithMiddleware(idempotencyKeyMiddleware()),
	)

	if err := client.Get(context.Background(), "x/users/NASA", nil, nil); err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	if err := client.Post(context.Background(), "draws", map[string]string{"tweetUrl": "https://x.com/a/status/1"}, nil); err != nil {
		t.Fatalf("first POST failed: %v", err)
	}
	if err := client.Delete(context.Background(), "monitors/42", nil, nil); err != nil {
		t.Fatalf("DELETE failed: %v", err)
	}
	if err := client.Post(
		context.Background(),
		"draws",
		map[string]string{"tweetUrl": "https://x.com/a/status/2"},
		nil,
		option.WithHeader("Idempotency-Key", "caller-cli-key"),
	); err != nil {
		t.Fatalf("explicit-key POST failed: %v", err)
	}

	if len(seenKeys) != 5 {
		t.Fatalf("expected 5 requests (GET, 2x POST retry, DELETE, explicit POST), got %d: %v", len(seenKeys), seenKeys)
	}
	if seenKeys[0] != "" {
		t.Fatalf("expected empty Idempotency-Key on GET, got %q", seenKeys[0])
	}
	if !cliUUIDV4Pattern.MatchString(seenKeys[1]) {
		t.Fatalf("expected UUID v4 on POST, got %q", seenKeys[1])
	}
	if seenKeys[1] != seenKeys[2] {
		t.Fatalf("expected retry to reuse %q, got %q", seenKeys[1], seenKeys[2])
	}
	if !cliUUIDV4Pattern.MatchString(seenKeys[3]) || seenKeys[3] == seenKeys[1] {
		t.Fatalf("expected distinct UUID v4 on DELETE, got %q", seenKeys[3])
	}
	if seenKeys[4] != "caller-cli-key" {
		t.Fatalf("expected caller-cli-key, got %q", seenKeys[4])
	}
}

func TestIdempotencyKeyMiddlewareEntropyError(t *testing.T) {
	orig := idempotencyRandRead
	idempotencyRandRead = func([]byte) (int, error) {
		return 0, errors.New("entropy unavailable")
	}
	defer func() { idempotencyRandRead = orig }()

	mw := idempotencyKeyMiddleware()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://api.example.test/v1/draws", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Stainless-Retry-Count", "0")
	_, callErr := mw(req, func(*http.Request) (*http.Response, error) {
		t.Error("next should not be called on entropy error")
		return nil, nil
	})
	if callErr == nil || !strings.Contains(callErr.Error(), "entropy unavailable") {
		t.Fatalf("expected entropy error, got %v", callErr)
	}
}
