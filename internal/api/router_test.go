package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testWebFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":       &fstest.MapFile{Data: []byte("<!doctype html><title>SubLedger</title>")},
		"base.css":         &fstest.MapFile{Data: []byte("body{margin:0}")},
		"app.js":           &fstest.MapFile{Data: []byte("console.log('subledger');")},
		"themes/skins.css": &fstest.MapFile{Data: []byte(":root{--skin:01}")},
	}
}

func TestRouterStaticStylesRobotsAndAuth(t *testing.T) {
	handler := NewHandler(nil, "secret-pass", testWebFS())

	// GET /robots.txt
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "GPTBot") {
		t.Fatalf("unexpected /robots.txt response: %d %q", rec.Code, rec.Body.String())
	}

	// GET /?style=06 sets subledger_style cookie and serves index.html
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?style=06", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SubLedger") {
		t.Fatalf("unexpected / response: %d", rec.Code)
	}
	var gotCookie string
	for _, c := range rec.Result().Cookies() {
		if c.Name == "subledger_style" {
			gotCookie = c.Value
		}
	}
	if gotCookie != "06" {
		t.Fatalf("expected subledger_style=06 cookie, got %q", gotCookie)
	}

	// GET /api/styles reads cookie and returns 11 skins
	req := httptest.NewRequest(http.MethodGet, "/api/styles", nil)
	req.AddCookie(&http.Cookie{Name: "subledger_style", Value: "09"})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/styles, got %d", rec.Code)
	}
	var stylesResp struct {
		Default string `json:"default"`
		Current string `json:"current"`
		Styles  []struct {
			ID          string   `json:"id"`
			DefaultMode string   `json:"defaultMode"`
			Swatches    []string `json:"swatches"`
		} `json:"styles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stylesResp); err != nil {
		t.Fatalf("decode /api/styles: %v", err)
	}
	if stylesResp.Default != "01" || stylesResp.Current != "09" || len(stylesResp.Styles) != 11 {
		t.Fatalf("unexpected /api/styles payload: %+v", stylesResp)
	}

	// Embedded assets content-type & no-cache
	assets := map[string]string{
		"/assets/base.css":  "text/css; charset=utf-8",
		"/assets/app.js":    "application/javascript; charset=utf-8",
		"/assets/skins.css": "text/css; charset=utf-8",
	}
	for path, wantCT := range assets {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != wantCT {
			t.Fatalf("asset %s Content-Type=%q, want %q", path, ct, wantCT)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
			t.Fatalf("asset %s Cache-Control=%q, want no-cache", path, cc)
		}
	}

	// Unauthorized write rejected with 401
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/subscriptions", strings.NewReader(`{"name":"Test"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-Admin-Pass, got %d", rec.Code)
	}

	// Invalid ID rejected with 400
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/subscriptions/abc", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-numeric ID, got %d", rec.Code)
	}

	// Unknown route returns 404
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nonexistent", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown route, got %d", rec.Code)
	}
}
