package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAntiBotMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := AntiBot(next)

	// Blocked AI crawler on root -> 403
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GPTBot/1.0)")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for GPTBot on /, got %d", rec.Code)
	}
	if rec.Header().Get("X-Robots-Tag") == "" {
		t.Fatalf("expected X-Robots-Tag header")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header")
	}
	if rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("expected no-referrer header")
	}

	// Exempt /robots.txt and /health even for blocked bots
	for _, path := range []string{"/robots.txt", "/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("User-Agent", "ClaudeBot/1.0")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on exempt path %s, got %d", path, rec.Code)
		}
	}

	// Normal browser allowed
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for browser, got %d", rec.Code)
	}
}
