package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const robotsTxt = `# Block all search engines and AI crawlers
User-agent: GPTBot
Disallow: /

User-agent: ChatGPT-User
Disallow: /

User-agent: OAI-SearchBot
Disallow: /

User-agent: ClaudeBot
Disallow: /

User-agent: Claude-Web
Disallow: /

User-agent: anthropic-ai
Disallow: /

User-agent: Google-Extended
Disallow: /

User-agent: GoogleOther
Disallow: /

User-agent: PerplexityBot
Disallow: /

User-agent: Perplexity-User
Disallow: /

User-agent: CCBot
Disallow: /

User-agent: Bytespider
Disallow: /

User-agent: Applebot-Extended
Disallow: /

User-agent: Meta-ExternalAgent
Disallow: /

User-agent: Meta-ExternalFetcher
Disallow: /

User-agent: Amazonbot
Disallow: /

User-agent: cohere-ai
Disallow: /

User-agent: Diffbot
Disallow: /

User-agent: YouBot
Disallow: /

User-agent: PetalBot
Disallow: /

User-agent: AI2Bot
Disallow: /

User-agent: DeepSeekBot
Disallow: /

User-agent: *
Disallow: /
`

var blockedAgentSubstrings = []string{
	// Search engines & SEO crawlers
	"googlebot", "bingbot", "baiduspider", "yandexbot", "duckduckbot",
	"slurp", "sogou", "360spider", "petalbot", "applebot",
	"semrushbot", "ahrefsbot", "mj12bot", "dotbot", "blexbot",
	"seznambot", "naverbot", "yeti", "exabot", "qwantify",
	// AI training & AI search crawlers
	"gptbot", "oai-searchbot", "chatgpt-user",
	"claudebot", "claude-web", "anthropic-ai",
	"google-extended", "googleother",
	"perplexitybot", "perplexity-user",
	"ccbot", "bytespider", "amazonbot",
	"meta-externalagent", "meta-externalfetcher", "facebookexternalhit",
	"cohere-ai", "diffbot", "omgili", "timpibot", "youbot",
	"deepseekbot", "ai2bot", "friendlycrawler", "img2dataset",
	"webz.io", "scrapy", "headlesschrome", "phantomjs",
}

func isBlockedBot(ua string) bool {
	if ua == "" {
		return false
	}
	low := strings.ToLower(ua)
	for _, kw := range blockedAgentSubstrings {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func antiBotMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex, noai, noimageai")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")

		if r.URL.Path != "/robots.txt" && r.URL.Path != "/health" {
			if isBlockedBot(r.UserAgent()) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte("403 Forbidden: Crawlers and AI bots are not permitted.\n"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

//go:embed index.html
var indexHTML []byte

type Subscription struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Cycle       string  `json:"cycle"`
	NextDueDate *string `json:"next_due_date"`
	URL         string  `json:"url"`
	Note        string  `json:"note"`
	DaysLeft    *int    `json:"days_left"`
	MonthlyUSD  float64 `json:"monthly_usd"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type SubInput struct {
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Cycle       string  `json:"cycle"`
	NextDueDate string  `json:"next_due_date"`
	URL         string  `json:"url"`
	Note        string  `json:"note"`
}

type App struct {
	db        *pgxpool.Pool
	adminPass string
}

var fxToUSD = map[string]float64{
	"USD": 1.0,
	"CNY": 1.0 / 7.25,
	"EUR": 1.08,
	"GBP": 1.27,
	"JPY": 1.0 / 155.0,
	"HKD": 1.0 / 7.80,
}

func toMonthlyUSD(price float64, currency, cycle string) float64 {
	rate, ok := fxToUSD[strings.ToUpper(currency)]
	if !ok {
		rate = 1.0
	}
	usd := price * rate
	switch cycle {
	case "monthly":
		return usd
	case "yearly":
		return usd / 12.0
	case "quarterly":
		return usd / 3.0
	default:
		return 0
	}
}

func initDB(ctx context.Context, db *pgxpool.Pool) error {
	schema := `
CREATE TABLE IF NOT EXISTS subscriptions (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'cloud',
    price DOUBLE PRECISION NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'USD',
    cycle TEXT NOT NULL DEFAULT 'monthly',
    next_due_date DATE,
    url TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	var count int
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM subscriptions").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		seeds := []struct {
			name, cat, cur, cycle, due, url, note string
			price                                 float64
		}{
			{"Northflank Sandbox + PG18", "cloud", "USD", "free", "", "https://app.northflank.com", "2 Services + 2 Jobs + 1 PG18 (us-central)", 0},
			{"Oracle Cloud Osaka (4C24G)", "vps", "USD", "free", "", "https://cloud.oracle.com", "Always Free ARM 4C/24G · 10TB/mo", 0},
			{"Fly.io Apps (*.fly.dev)", "cloud", "USD", "monthly", time.Now().AddDate(0, 1, 0).Format("2006-01-02"), "https://fly.io/dashboard", "演示条目：可点击编辑或删除", 0},
		}
		for _, s := range seeds {
			var dueArg any = nil
			if s.due != "" {
				dueArg = s.due
			}
			_, err := db.Exec(ctx,
				`INSERT INTO subscriptions (name, category, price, currency, cycle, next_due_date, url, note)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				s.name, s.cat, s.price, s.cur, s.cycle, dueArg, s.url, s.note,
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) checkAuth(w http.ResponseWriter, r *http.Request) bool {
	if a.adminPass == "" {
		return true
	}
	provided := strings.TrimSpace(r.Header.Get("X-Admin-Pass"))
	if provided != a.adminPass {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "需要正确的管理口令才能修改数据"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func computeDaysLeft(due *string) *int {
	if due == nil || *due == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *due)
	if err != nil {
		return nil
	}
	now := time.Now().In(time.FixedZone("CST", 8*3600))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	days := int(t.Sub(today).Hours() / 24)
	return &days
}

func (a *App) handleList(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	rows, err := a.db.Query(ctx, `
		SELECT id, name, category, price, currency, cycle,
		       TO_CHAR(next_due_date, 'YYYY-MM-DD'),
		       url, note, created_at, updated_at
		FROM subscriptions
		ORDER BY (next_due_date IS NULL), next_due_date ASC, id DESC
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]Subscription, 0)
	var totalMonthlyUSD float64
	var freeCount, paidCount int

	for rows.Next() {
		var s Subscription
		var created, updated time.Time
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Price, &s.Currency, &s.Cycle, &s.NextDueDate, &s.URL, &s.Note, &created, &updated); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.DaysLeft = computeDaysLeft(s.NextDueDate)
		s.MonthlyUSD = toMonthlyUSD(s.Price, s.Currency, s.Cycle)
		s.CreatedAt = created.UTC().Format(time.RFC3339)
		s.UpdatedAt = updated.UTC().Format(time.RFC3339)
		totalMonthlyUSD += s.MonthlyUSD
		if s.Price == 0 || s.Cycle == "free" {
			freeCount++
		} else {
			paidCount++
		}
		items = append(items, s)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"summary": map[string]any{
			"count":            len(items),
			"free_count":       freeCount,
			"paid_count":       paidCount,
			"monthly_usd":      totalMonthlyUSD,
			"yearly_usd":       totalMonthlyUSD * 12,
			"monthly_cny_est":  totalMonthlyUSD * 7.25,
			"auth_required":    a.adminPass != "",
		},
	})
}

func sanitizeInput(in *SubInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 120 {
		return errors.New("名称不能为空且不超过 120 字")
	}
	if in.Category == "" {
		in.Category = "cloud"
	}
	if in.Currency == "" {
		in.Currency = "USD"
	}
	in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	if in.Cycle == "" {
		in.Cycle = "monthly"
	}
	if in.Price < 0 {
		return errors.New("金额不能为负数")
	}
	in.NextDueDate = strings.TrimSpace(in.NextDueDate)
	if in.NextDueDate != "" {
		if _, err := time.Parse("2006-01-02", in.NextDueDate); err != nil {
			return errors.New("续费日期格式需为 YYYY-MM-DD")
		}
	}
	in.URL = strings.TrimSpace(in.URL)
	in.Note = strings.TrimSpace(in.Note)
	return nil
}

func (a *App) handleCreate(w http.ResponseWriter, r *http.Request) {
	if !a.checkAuth(w, r) {
		return
	}
	var in SubInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 JSON 请求体"})
		return
	}
	if err := sanitizeInput(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var dueArg any = nil
	if in.NextDueDate != "" {
		dueArg = in.NextDueDate
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	var id int64
	err := a.db.QueryRow(ctx, `
		INSERT INTO subscriptions (name, category, price, currency, cycle, next_due_date, url, note)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id`,
		in.Name, in.Category, in.Price, in.Currency, in.Cycle, dueArg, in.URL, in.Note,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "ok": true})
}

func (a *App) handleUpdate(w http.ResponseWriter, r *http.Request, id int64) {
	if !a.checkAuth(w, r) {
		return
	}
	var in SubInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 JSON 请求体"})
		return
	}
	if err := sanitizeInput(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var dueArg any = nil
	if in.NextDueDate != "" {
		dueArg = in.NextDueDate
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	tag, err := a.db.Exec(ctx, `
		UPDATE subscriptions
		SET name=$1, category=$2, price=$3, currency=$4, cycle=$5, next_due_date=$6, url=$7, note=$8, updated_at=NOW()
		WHERE id=$9`,
		in.Name, in.Category, in.Price, in.Currency, in.Cycle, dueArg, in.URL, in.Note, id,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "ok": true})
}

func (a *App) handleDelete(w http.ResponseWriter, r *http.Request, id int64) {
	if !a.checkAuth(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	tag, err := a.db.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "deleted": true})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("POSTGRES_URI")
	}
	if dsn == "" {
		log.Fatal("DATABASE_URL or POSTGRES_URI is required")
	}

	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("parse db config: %v", err)
	}
	cfg.MaxConns = 5
	cfg.MinConns = 1

	var pool *pgxpool.Pool
	for attempt := 1; attempt <= 10; attempt++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if perr := pool.Ping(ctx); perr == nil {
				break
			} else {
				err = perr
				pool.Close()
			}
		}
		log.Printf("waiting for postgres (attempt %d/10): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("connect postgres failed: %v", err)
	}
	defer pool.Close()

	if err := initDB(ctx, pool); err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	log.Println("connected to PostgreSQL and ensured subscriptions table")

	app := &App{
		db:        pool,
		adminPass: strings.TrimSpace(os.Getenv("ADMIN_PASS")),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write([]byte(robotsTxt))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		c, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var pgVer string
		if err := app.db.QueryRow(c, "SELECT current_setting('server_version')").Scan(&pgVer); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "db_error", "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "postgres_version": pgVer})
	})

	mux.HandleFunc("/api/subscriptions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.handleList(w, r)
		case http.MethodPost:
			app.handleCreate(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		}
	})

	mux.HandleFunc("/api/subscriptions/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/subscriptions/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 ID"})
			return
		}
		switch r.Method {
		case http.MethodPut:
			app.handleUpdate(w, r, id)
		case http.MethodDelete:
			app.handleDelete(w, r, id)
		case http.MethodGet:
			c, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			var s Subscription
			var created, updated time.Time
			err := app.db.QueryRow(c, `
				SELECT id, name, category, price, currency, cycle,
				       TO_CHAR(next_due_date, 'YYYY-MM-DD'),
				       url, note, created_at, updated_at
				FROM subscriptions WHERE id=$1`, id).Scan(
				&s.ID, &s.Name, &s.Category, &s.Price, &s.Currency, &s.Cycle, &s.NextDueDate, &s.URL, &s.Note, &created, &updated,
			)
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
				return
			}
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			s.DaysLeft = computeDaysLeft(s.NextDueDate)
			s.MonthlyUSD = toMonthlyUSD(s.Price, s.Currency, s.Cycle)
			s.CreatedAt = created.UTC().Format(time.RFC3339)
			s.UpdatedAt = updated.UTC().Format(time.RFC3339)
			writeJSON(w, http.StatusOK, s)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		}
	})

	log.Printf("SubTracker listening on :%s", port)
	if err := http.ListenAndServe(":"+port, antiBotMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
