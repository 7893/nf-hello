package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"subledger/internal/middleware"
	"subledger/internal/model"
	"subledger/internal/store"
)

// Handler serves SubLedger's REST API and embedded frontend assets.
type Handler struct {
	store     *store.Store
	adminPass string
	webFS     fs.FS
}

// NewHandler constructs the complete HTTP router wrapped with anti-bot middleware.
func NewHandler(st *store.Store, adminPass string, webFS fs.FS) http.Handler {
	h := &Handler{
		store:     st,
		adminPass: strings.TrimSpace(adminPass),
		webFS:     webFS,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /robots.txt", h.handleRobots)
	mux.HandleFunc("GET /health", h.handleHealth)
	mux.HandleFunc("GET /api/styles", h.handleStyles)

	mux.HandleFunc("/api/subscriptions", h.handleSubscriptionsCollection)
	mux.HandleFunc("/api/subscriptions/{id}", h.handleSubscriptionItem)

	mux.HandleFunc("/api/balances", h.handleBalancesCollection)
	mux.HandleFunc("/api/balances/{id}", h.handleBalanceItem)
	mux.HandleFunc("GET /api/balances/{id}/history", h.handleBalanceHistory)

	mux.HandleFunc("GET /assets/base.css", h.serveEmbeddedAsset("base.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /assets/app.js", h.serveEmbeddedAsset("app.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /assets/skins.css", h.serveEmbeddedAsset("themes/skins.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /{$}", h.handleIndex)

	return middleware.AntiBot(mux)
}

func (h *Handler) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(middleware.RobotsTxt))
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	pgVer, err := h.store.PingVersion(ctx)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "db_error",
			"error":  err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "ok",
		"postgres_version": pgVer,
	})
}

func (h *Handler) handleStyles(w http.ResponseWriter, r *http.Request) {
	cur := model.DefaultStyleID
	if c, err := r.Cookie("subledger_style"); err == nil {
		if id, ok := model.NormalizeStyleID(c.Value); ok {
			cur = id
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"default": model.DefaultStyleID,
		"current": cur,
		"styles":  model.StylesCatalog,
	})
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	if q := r.URL.Query().Get("style"); q != "" {
		if id, ok := model.NormalizeStyleID(q); ok {
			http.SetCookie(w, &http.Cookie{
				Name:     "subledger_style",
				Value:    id,
				Path:     "/",
				MaxAge:   365 * 24 * 3600,
				SameSite: http.SameSiteLaxMode,
			})
		}
	}

	if h.webFS == nil {
		http.Error(w, "frontend assets unavailable", http.StatusInternalServerError)
		return
	}
	body, err := fs.ReadFile(h.webFS, "index.html")
	if err != nil {
		http.Error(w, "index load error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func (h *Handler) serveEmbeddedAsset(filePath, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.webFS == nil {
			http.Error(w, "frontend assets unavailable", http.StatusInternalServerError)
			return
		}
		data, err := fs.ReadFile(h.webFS, filePath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	}
}

func (h *Handler) checkAuth(w http.ResponseWriter, r *http.Request) bool {
	if h.adminPass == "" {
		return true
	}
	provided := strings.TrimSpace(r.Header.Get("X-Admin-Pass"))
	if subtle.ConstantTimeCompare([]byte(provided), []byte(h.adminPass)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "需要正确的管理口令才能修改数据"})
		return false
	}
	return true
}

func parsePathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
