package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

//go:embed themes/*.html
var themesFS embed.FS

type StyleInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Full  bool   `json:"full"`
}

const defaultStyleID = "01"

var stylesCatalog = []StyleInfo{
	{ID: "01", Name: "纯平极简瑞士网格 2.0 (默认)", Group: "含余额+CU", Full: true},
	{ID: "02", Name: "最早纯平极简 · 轻量版", Group: "单表", Full: false},
	{ID: "03", Name: "Apple/Linear Bento 卡片风", Group: "单表", Full: false},
	{ID: "04", Name: "工业硬件风 (OP-05)", Group: "单表", Full: false},
	{ID: "05", Name: "日系暖纸手账 / 杂志风", Group: "单表", Full: false},
	{ID: "06", Name: "硬核终端 / 监控台风", Group: "单表", Full: false},
	{ID: "07", Name: "新粗野主义 (Neo-Brutalism)", Group: "单表", Full: false},
	{ID: "08", Name: "苹果毛玻璃 / 柔和流光风", Group: "含余额+CU", Full: true},
	{ID: "09", Name: "Linear 深空极客风", Group: "含余额+CU", Full: true},
	{ID: "10", Name: "复古 90s 桌面系统风", Group: "含余额+CU", Full: true},
	{ID: "11", Name: "Stripe 现代金融控制台风", Group: "含余额+CU", Full: true},
}

func normalizeStyleID(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		s = "0" + s
	}
	for _, st := range stylesCatalog {
		if st.ID == s {
			return st.ID, true
		}
	}
	return "", false
}

func resolveStyleID(w http.ResponseWriter, r *http.Request) string {
	if q := r.URL.Query().Get("style"); q != "" {
		if id, ok := normalizeStyleID(q); ok {
			http.SetCookie(w, &http.Cookie{
				Name:     "subledger_style",
				Value:    id,
				Path:     "/",
				MaxAge:   365 * 24 * 3600,
				SameSite: http.SameSiteLaxMode,
			})
			return id
		}
	}
	if c, err := r.Cookie("subledger_style"); err == nil {
		if id, ok := normalizeStyleID(c.Value); ok {
			return id
		}
	}
	return defaultStyleID
}

func buildStyleSwitcherSnippet(currentID string) string {
	catJSON, _ := json.Marshal(stylesCatalog)
	const tpl = `
<div id="subledger-style-dock" data-current="__CURRENT__"></div>
<script>
(function(){
  const STYLES = __STYLES__;
  const CURRENT = "__CURRENT__";
  const host = document.getElementById("subledger-style-dock");
  if (!host || host.shadowRoot) return;
  const root = host.attachShadow({ mode: "open" });
  const idx = Math.max(0, STYLES.findIndex(s => s.id === CURRENT));
  const cur = STYLES[idx] || STYLES[0];
  const prev = STYLES[(idx - 1 + STYLES.length) % STYLES.length];
  const next = STYLES[(idx + 1) % STYLES.length];
  const bottomOffset = CURRENT === "10" ? "46px" : "14px";

  root.innerHTML = `+"`"+`
    <style>
      :host {
        position: fixed;
        left: 14px;
        bottom: ${bottomOffset};
        z-index: 2147483000;
        font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", "Microsoft YaHei", sans-serif;
        font-size: 12.5px;
        line-height: 1.4;
      }
      * { box-sizing: border-box; }
      .wrap { position: relative; display: inline-flex; align-items: center; }
      .bar {
        display: inline-flex;
        align-items: center;
        background: rgba(17, 19, 24, 0.90);
        color: #f4f5f7;
        border: 1px solid rgba(255, 255, 255, 0.16);
        border-radius: 999px;
        box-shadow: 0 10px 28px rgba(0, 0, 0, 0.28), inset 0 1px 0 rgba(255, 255, 255, 0.08);
        backdrop-filter: blur(14px);
        -webkit-backdrop-filter: blur(14px);
        overflow: hidden;
      }
      .step, .trigger {
        appearance: none;
        border: none;
        background: transparent;
        color: inherit;
        font: inherit;
        cursor: pointer;
        height: 32px;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        transition: background 0.12s ease;
      }
      .step { width: 28px; font-size: 14px; color: #b8bec9; }
      .step:hover { background: rgba(255, 255, 255, 0.12); color: #ffffff; }
      .trigger {
        padding: 0 11px;
        gap: 6px;
        border-left: 1px solid rgba(255, 255, 255, 0.10);
        border-right: 1px solid rgba(255, 255, 255, 0.10);
        white-space: nowrap;
      }
      .trigger:hover { background: rgba(255, 255, 255, 0.10); }
      .num {
        font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
        font-size: 11px;
        font-weight: 700;
        background: rgba(255, 255, 255, 0.16);
        color: #ffffff;
        padding: 1px 6px;
        border-radius: 999px;
      }
      .cur-name { max-width: 148px; overflow: hidden; text-overflow: ellipsis; font-weight: 500; }
      .caret { font-size: 10px; opacity: 0.72; }
      .menu {
        position: absolute;
        left: 0;
        bottom: 40px;
        width: 306px;
        max-width: calc(100vw - 28px);
        max-height: min(70vh, 470px);
        overflow-y: auto;
        background: rgba(17, 19, 24, 0.96);
        color: #f4f5f7;
        border: 1px solid rgba(255, 255, 255, 0.16);
        border-radius: 12px;
        box-shadow: 0 20px 50px rgba(0, 0, 0, 0.45);
        backdrop-filter: blur(18px);
        -webkit-backdrop-filter: blur(18px);
        padding: 6px;
        display: none;
      }
      .menu.open { display: block; }
      .mhead {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 6px 8px 8px;
        margin-bottom: 4px;
        border-bottom: 1px solid rgba(255, 255, 255, 0.10);
        font-size: 11.5px;
        color: #9ba2b0;
      }
      .mhead kbd {
        font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
        font-size: 10px;
        padding: 1px 5px;
        border-radius: 4px;
        background: rgba(255, 255, 255, 0.10);
        color: #d5dae3;
      }
      .item {
        width: 100%;
        appearance: none;
        border: none;
        background: transparent;
        color: inherit;
        font: inherit;
        text-align: left;
        padding: 7px 8px;
        border-radius: 7px;
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 8px;
        transition: background 0.1s ease;
      }
      .item:hover { background: rgba(255, 255, 255, 0.10); }
      .item.active { background: rgba(94, 106, 210, 0.28); color: #ffffff; }
      .inum {
        font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
        font-size: 11px;
        font-weight: 700;
        width: 24px;
        text-align: center;
        padding: 1px 0;
        border-radius: 5px;
        background: rgba(255, 255, 255, 0.10);
        color: #cbd2de;
        flex-shrink: 0;
      }
      .item.active .inum { background: #6e7bf2; color: #ffffff; }
      .iname { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
      .ibadge {
        font-size: 10px;
        padding: 1px 6px;
        border-radius: 999px;
        background: rgba(255, 255, 255, 0.08);
        color: #9ba2b0;
        flex-shrink: 0;
      }
      .ibadge.full { background: rgba(39, 201, 130, 0.16); color: #52e3a4; }
      .chk { width: 14px; text-align: center; color: #7c86f6; font-weight: 700; flex-shrink: 0; }
    </style>
    <div class="wrap">
      <div class="menu" id="menu" role="menu">
        <div class="mhead">
          <span>切换界面风格 (01 ~ 11)</span>
          <span><kbd>[</kbd> <kbd>]</kbd> 切换</span>
        </div>
        ${STYLES.map(s => `+"`"+`
          <button type="button" class="item ${s.id === CURRENT ? "active" : ""}" data-id="${s.id}" role="menuitem">
            <span class="inum">${s.id}</span>
            <span class="iname">${s.name}</span>
            <span class="ibadge ${s.full ? "full" : ""}">${s.group}</span>
            <span class="chk">${s.id === CURRENT ? "✓" : ""}</span>
          </button>
        `+"`"+`).join("")}
      </div>
      <div class="bar">
        <button type="button" class="step" id="prevBtn" title="上一套 (${prev.id}: ${prev.name})">‹</button>
        <button type="button" class="trigger" id="trigBtn" title="切换界面风格">
          <span class="num">${cur.id}/11</span>
          <span class="cur-name">${cur.name}</span>
          <span class="caret">▴</span>
        </button>
        <button type="button" class="step" id="nextBtn" title="下一套 (${next.id}: ${next.name})">›</button>
      </div>
    </div>
  `+"`"+`;

  const menu = root.getElementById("menu");
  const go = id => { window.location.href = "/?style=" + encodeURIComponent(id); };

  root.getElementById("trigBtn").addEventListener("click", e => {
    e.stopPropagation();
    menu.classList.toggle("open");
  });
  root.getElementById("prevBtn").addEventListener("click", () => go(prev.id));
  root.getElementById("nextBtn").addEventListener("click", () => go(next.id));
  menu.querySelectorAll(".item").forEach(btn => {
    btn.addEventListener("click", () => go(btn.dataset.id));
  });
  document.addEventListener("click", e => {
    if (!e.composedPath().includes(host)) menu.classList.remove("open");
  });
  document.addEventListener("keydown", e => {
    if (e.key === "Escape") { menu.classList.remove("open"); return; }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    const tag = (document.activeElement && document.activeElement.tagName || "").toLowerCase();
    if (["input", "textarea", "select"].includes(tag)) return;
    if (e.key === "[") { e.preventDefault(); go(prev.id); }
    else if (e.key === "]") { e.preventDefault(); go(next.id); }
  });
})();
</script>
`
	return strings.NewReplacer("__CURRENT__", currentID, "__STYLES__", string(catJSON)).Replace(tpl)
}

func renderThemeHTML(styleID string, includeSwitcher bool) ([]byte, error) {
	raw, err := themesFS.ReadFile("themes/" + styleID + ".html")
	if err != nil {
		return nil, err
	}
	if !includeSwitcher {
		return raw, nil
	}
	snippet := buildStyleSwitcherSnippet(styleID)
	s := string(raw)
	if idx := strings.LastIndex(strings.ToLower(s), "</body>"); idx >= 0 {
		return []byte(s[:idx] + snippet + s[idx:]), nil
	}
	return []byte(s + snippet), nil
}

// FlexInt decodes JSON null, "", integer, or numeric string into *int.
type FlexInt struct {
	Val *int
}

func (f *FlexInt) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" || s == `""` {
		f.Val = nil
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = strings.TrimSpace(s[1 : len(s)-1])
		if s == "" {
			f.Val = nil
			return nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	f.Val = &v
	return nil
}

// FlexFloat decodes JSON null, "", number, or numeric string into *float64.
type FlexFloat struct {
	Val *float64
}

func (f *FlexFloat) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" || s == `""` {
		f.Val = nil
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = strings.TrimSpace(s[1 : len(s)-1])
		if s == "" {
			f.Val = nil
			return nil
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return errors.New("无效的数值")
	}
	f.Val = &v
	return nil
}

type Subscription struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Category         string  `json:"category"`
	Region           string  `json:"region"`
	PlanTier         string  `json:"plan_tier"`
	Status           string  `json:"status"`
	Price            float64 `json:"price"`
	Currency         string  `json:"currency"`
	Cycle            string  `json:"cycle"`
	BillingDay       *int    `json:"billing_day"`
	StartDate        *string `json:"start_date"`
	NextDueDate      *string `json:"next_due_date"`
	EffectiveDueDate *string `json:"effective_due_date"`
	PaymentMethod    string  `json:"payment_method"`
	BundleGroup      string  `json:"bundle_group"`
	URL              string  `json:"url"`
	Note             string  `json:"note"`
	DaysLeft         *int    `json:"days_left"`
	MonthlyUSD       float64 `json:"monthly_usd"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type SubInput struct {
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	Region        string    `json:"region"`
	PlanTier      string    `json:"plan_tier"`
	Status        string    `json:"status"`
	Price         FlexFloat `json:"price"`
	Currency      string    `json:"currency"`
	Cycle         string    `json:"cycle"`
	BillingDay    FlexInt   `json:"billing_day"`
	StartDate     string    `json:"start_date"`
	NextDueDate   string    `json:"next_due_date"`
	PaymentMethod string    `json:"payment_method"`
	BundleGroup   string    `json:"bundle_group"`
	URL           string    `json:"url"`
	Note          string    `json:"note"`
}

type AccountBalance struct {
	ID              int64    `json:"id"`
	Provider        string   `json:"provider"`
	DisplayName     string   `json:"display_name"`
	Category        string   `json:"category"`
	Balance         *float64 `json:"balance"`
	Currency        string   `json:"currency"`
	BalanceUSD      *float64 `json:"balance_usd"`
	GrantedBalance  *float64 `json:"granted_balance"`
	ToppedUpBalance *float64 `json:"topped_up_balance"`
	PendingCharges  *float64 `json:"pending_charges"`
	Source          string   `json:"source"`
	Status          string   `json:"status"`
	Detail          string   `json:"detail"`
	ConsoleURL      string   `json:"console_url"`
	CheckedAt       string   `json:"checked_at"`
	UpdatedAt       string   `json:"updated_at"`
}

type BalanceInput struct {
	Provider        string    `json:"provider"`
	DisplayName     string    `json:"display_name"`
	Category        string    `json:"category"`
	Balance         FlexFloat `json:"balance"`
	Currency        string    `json:"currency"`
	GrantedBalance  FlexFloat `json:"granted_balance"`
	ToppedUpBalance FlexFloat `json:"topped_up_balance"`
	PendingCharges  FlexFloat `json:"pending_charges"`
	Source          string    `json:"source"`
	Status          string    `json:"status"`
	Detail          string    `json:"detail"`
	ConsoleURL      string    `json:"console_url"`
	CheckedAt       string    `json:"checked_at"`
}

type App struct {
	db        *pgxpool.Pool
	adminPass string
}

const usdToCNYRate = 7.25

var fxToUSD = map[string]float64{
	"USD": 1.0,
	"CNY": 1.0 / usdToCNYRate,
	"EUR": 1.08,
	"GBP": 1.27,
	"JPY": 1.0 / 155.0,
	"HKD": 1.0 / 7.80,
}

var allowedCategories = map[string]bool{
	"ai":     true,
	"cloud":  true,
	"vps":    true,
	"domain": true,
	"media":  true,
	"member": true,
	"other":  true,
}

var allowedBalanceCategories = map[string]bool{
	"ai":     true,
	"gpu":    true,
	"cloud":  true,
	"vps":    true,
	"domain": true,
	"media":  true,
	"member": true,
	"other":  true,
}

var allowedStatuses = map[string]bool{
	"auto_renew": true,
	"expiring":   true,
	"inactive":   true,
}

var cstZone = time.FixedZone("CST", 8*3600)

func normalizeCurrency(cur string) string {
	c := strings.ToUpper(strings.TrimSpace(cur))
	if c == "" {
		return "USD"
	}
	if c == "RMB" {
		return "CNY"
	}
	return c
}

func normalizeCategory(cat, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(cat))
	if c == "" {
		return fallback
	}
	if allowedCategories[c] {
		return c
	}
	return "other"
}

func normalizeBalanceCategory(cat, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(cat))
	if c == "" {
		return fallback
	}
	if allowedBalanceCategories[c] {
		return c
	}
	return "other"
}

func toMonthlyUSD(price float64, currency, cycle string) float64 {
	rate, ok := fxToUSD[normalizeCurrency(currency)]
	if !ok {
		rate = 1.0
	}
	usd := price * rate
	switch strings.ToLower(strings.TrimSpace(cycle)) {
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

// computeBalanceUSD converts ONLY recognized fiat currencies in fxToUSD to USD.
// Non-fiat resource units (e.g., Google Colab "CU") return nil so they are never
// summed into fiat USD totals.
func computeBalanceUSD(balance *float64, currency string) *float64 {
	if balance == nil {
		return nil
	}
	rate, ok := fxToUSD[normalizeCurrency(currency)]
	if !ok {
		return nil
	}
	v := (*balance) * rate
	return &v
}

func todayCSTAsUTC() time.Time {
	now := time.Now().In(cstZone)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func nextBillingOccurrence(today time.Time, billingDay int) time.Time {
	clamp := func(y int, m time.Month, d int) time.Time {
		maxD := daysInMonth(y, m)
		if d > maxD {
			d = maxD
		}
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	candidate := clamp(today.Year(), today.Month(), billingDay)
	if candidate.Before(today) {
		ny, nm := today.Year(), today.Month()+1
		if nm > time.December {
			ny++
			nm = time.January
		}
		candidate = clamp(ny, nm, billingDay)
	}
	return candidate
}

func computeDaysLeft(due *string, today time.Time) *int {
	if due == nil || *due == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *due)
	if err != nil {
		return nil
	}
	days := int(t.Sub(today) / (24 * time.Hour))
	return &days
}

func enrichSubscription(s *Subscription, today time.Time) {
	s.Currency = normalizeCurrency(s.Currency)
	s.Status = strings.ToLower(strings.TrimSpace(s.Status))
	if !allowedStatuses[s.Status] {
		s.Status = "auto_renew"
	}

	if s.Status == "inactive" {
		s.EffectiveDueDate = nil
		s.DaysLeft = nil
		s.MonthlyUSD = 0
		return
	}

	if s.Status == "auto_renew" && s.BillingDay != nil && *s.BillingDay >= 1 && *s.BillingDay <= 31 {
		needsRoll := false
		if s.NextDueDate == nil || strings.TrimSpace(*s.NextDueDate) == "" {
			needsRoll = true
		} else {
			parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*s.NextDueDate))
			if err != nil || parsed.Before(today) {
				needsRoll = true
			}
		}
		if needsRoll {
			rolled := nextBillingOccurrence(today, *s.BillingDay).Format("2006-01-02")
			s.NextDueDate = &rolled
			s.EffectiveDueDate = &rolled
		} else {
			v := strings.TrimSpace(*s.NextDueDate)
			s.NextDueDate = &v
			s.EffectiveDueDate = &v
		}
	} else {
		if s.NextDueDate != nil && strings.TrimSpace(*s.NextDueDate) != "" {
			v := strings.TrimSpace(*s.NextDueDate)
			s.NextDueDate = &v
			s.EffectiveDueDate = &v
		} else {
			s.NextDueDate = nil
			s.EffectiveDueDate = nil
		}
	}

	s.DaysLeft = computeDaysLeft(s.EffectiveDueDate, today)
	s.MonthlyUSD = toMonthlyUSD(s.Price, s.Currency, s.Cycle)
}

func initDB(ctx context.Context, db *pgxpool.Pool) error {
	schema := `
CREATE TABLE IF NOT EXISTS subscriptions (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'cloud',
    region TEXT NOT NULL DEFAULT '',
    plan_tier TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'auto_renew',
    price DOUBLE PRECISION NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'USD',
    cycle TEXT NOT NULL DEFAULT 'monthly',
    billing_day INTEGER,
    start_date DATE,
    next_due_date DATE,
    payment_method TEXT NOT NULL DEFAULT '',
    bundle_group TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS region TEXT NOT NULL DEFAULT '';
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS plan_tier TEXT NOT NULL DEFAULT '';
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'auto_renew';
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS billing_day INTEGER;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS start_date DATE;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS payment_method TEXT NOT NULL DEFAULT '';
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS bundle_group TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS account_balances (
    id BIGSERIAL PRIMARY KEY,
    provider TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'ai',
    balance DOUBLE PRECISION,
    currency TEXT NOT NULL DEFAULT 'USD',
    granted_balance DOUBLE PRECISION,
    topped_up_balance DOUBLE PRECISION,
    pending_charges DOUBLE PRECISION,
    source TEXT NOT NULL DEFAULT 'manual',
    status TEXT NOT NULL DEFAULT 'ok',
    detail TEXT NOT NULL DEFAULT '',
    console_url TEXT NOT NULL DEFAULT '',
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	var count int
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM subscriptions").Scan(&count); err != nil {
		return err
	}
	// Keep fallback demo seeding ONLY when the table is completely empty.
	if count == 0 {
		seeds := []struct {
			name, cat, cur, cycle, due, url, note string
			price                                 float64
		}{
			{"Cloud Sandbox + PG18", "cloud", "USD", "free", "", "https://example.com", "Sample free-tier cloud workspace", 0},
			{"Cloud VPS (Free Tier)", "vps", "USD", "free", "", "https://example.com", "Sample ARM free-tier server", 0},
			{"Demo SaaS Subscription", "ai", "USD", "monthly", time.Now().AddDate(0, 1, 0).Format("2006-01-02"), "https://example.com", "演示条目：可点击编辑或删除", 9.99},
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

const subSelectColumns = `
	id, name, category, region, plan_tier, status,
	price, currency, cycle, billing_day,
	TO_CHAR(start_date, 'YYYY-MM-DD'),
	TO_CHAR(next_due_date, 'YYYY-MM-DD'),
	payment_method, bundle_group, url, note,
	created_at, updated_at
`

func scanSubscription(row pgx.Row, today time.Time) (Subscription, error) {
	var s Subscription
	var created, updated time.Time
	err := row.Scan(
		&s.ID, &s.Name, &s.Category, &s.Region, &s.PlanTier, &s.Status,
		&s.Price, &s.Currency, &s.Cycle, &s.BillingDay,
		&s.StartDate, &s.NextDueDate,
		&s.PaymentMethod, &s.BundleGroup, &s.URL, &s.Note,
		&created, &updated,
	)
	if err != nil {
		return s, err
	}
	enrichSubscription(&s, today)
	s.CreatedAt = created.UTC().Format(time.RFC3339)
	s.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return s, nil
}

func (a *App) handleList(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	rows, err := a.db.Query(ctx, `
		SELECT `+subSelectColumns+`
		FROM subscriptions
		ORDER BY (next_due_date IS NULL), next_due_date ASC, id DESC
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	today := todayCSTAsUTC()
	items := make([]Subscription, 0)
	var totalMonthlyUSD, autoRenewMonthlyUSD float64
	var activeCount, autoRenewCount, expiringCount, inactiveCount, freeCount, paidCount int

	for rows.Next() {
		s, err := scanSubscription(rows, today)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		switch s.Status {
		case "auto_renew":
			autoRenewCount++
			activeCount++
			autoRenewMonthlyUSD += s.MonthlyUSD
			totalMonthlyUSD += s.MonthlyUSD
		case "expiring":
			expiringCount++
			activeCount++
			totalMonthlyUSD += s.MonthlyUSD
		case "inactive":
			inactiveCount++
		}
		if s.Status != "inactive" {
			if s.Price == 0 || strings.EqualFold(s.Cycle, "free") {
				freeCount++
			} else {
				paidCount++
			}
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	// Sort active items first by effective_due_date ASC (NULLs last), then inactive items at the end.
	sort.SliceStable(items, func(i, j int) bool {
		inactI := items[i].Status == "inactive"
		inactJ := items[j].Status == "inactive"
		if inactI != inactJ {
			return !inactI
		}
		dueI := items[i].EffectiveDueDate
		dueJ := items[j].EffectiveDueDate
		if (dueI == nil) != (dueJ == nil) {
			return dueI != nil
		}
		if dueI != nil && dueJ != nil && *dueI != *dueJ {
			return *dueI < *dueJ
		}
		return items[i].ID < items[j].ID
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"summary": map[string]any{
			"count":                  len(items),
			"active_count":           activeCount,
			"auto_renew_count":       autoRenewCount,
			"expiring_count":         expiringCount,
			"inactive_count":         inactiveCount,
			"free_count":             freeCount,
			"paid_count":             paidCount,
			"auto_renew_monthly_usd": autoRenewMonthlyUSD,
			"auto_renew_cny_est":     autoRenewMonthlyUSD * usdToCNYRate,
			"monthly_usd":            totalMonthlyUSD,
			"yearly_usd":             totalMonthlyUSD * 12,
			"monthly_cny_est":        totalMonthlyUSD * usdToCNYRate,
			"auth_required":          a.adminPass != "",
		},
	})
}

func sanitizeInput(in *SubInput) (float64, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 120 {
		return 0, errors.New("名称不能为空且不超过 120 字")
	}
	in.Category = normalizeCategory(in.Category, "other")
	in.Region = strings.TrimSpace(in.Region)
	in.PlanTier = strings.TrimSpace(in.PlanTier)

	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "auto_renew"
	}
	if !allowedStatuses[in.Status] {
		return 0, errors.New("状态仅支持 auto_renew / expiring / inactive")
	}

	price := 0.0
	if in.Price.Val != nil {
		price = *in.Price.Val
	}
	if price < 0 {
		return 0, errors.New("金额不能为负数")
	}

	in.Currency = normalizeCurrency(in.Currency)
	in.Cycle = strings.ToLower(strings.TrimSpace(in.Cycle))
	if in.Cycle == "" {
		in.Cycle = "monthly"
	}

	if in.BillingDay.Val != nil {
		if *in.BillingDay.Val == 0 {
			in.BillingDay.Val = nil
		} else if *in.BillingDay.Val < 1 || *in.BillingDay.Val > 31 {
			return 0, errors.New("扣费日需在 1 到 31 之间")
		}
	}

	in.StartDate = strings.TrimSpace(in.StartDate)
	if in.StartDate != "" {
		if _, err := time.Parse("2006-01-02", in.StartDate); err != nil {
			return 0, errors.New("开始日期格式需为 YYYY-MM-DD")
		}
	}
	in.NextDueDate = strings.TrimSpace(in.NextDueDate)
	if in.NextDueDate != "" {
		if _, err := time.Parse("2006-01-02", in.NextDueDate); err != nil {
			return 0, errors.New("续费日期格式需为 YYYY-MM-DD")
		}
	}

	in.PaymentMethod = strings.TrimSpace(in.PaymentMethod)
	in.BundleGroup = strings.TrimSpace(in.BundleGroup)
	in.URL = strings.TrimSpace(in.URL)
	in.Note = strings.TrimSpace(in.Note)
	return price, nil
}

func nullableDateArg(s string) any {
	if s == "" {
		return nil
	}
	return s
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
	price, err := sanitizeInput(&in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	var id int64
	err = a.db.QueryRow(ctx, `
		INSERT INTO subscriptions (
			name, category, region, plan_tier, status,
			price, currency, cycle, billing_day,
			start_date, next_due_date, payment_method, bundle_group, url, note
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING id`,
		in.Name, in.Category, in.Region, in.PlanTier, in.Status,
		price, in.Currency, in.Cycle, in.BillingDay.Val,
		nullableDateArg(in.StartDate), nullableDateArg(in.NextDueDate),
		in.PaymentMethod, in.BundleGroup, in.URL, in.Note,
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
	price, err := sanitizeInput(&in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	tag, err := a.db.Exec(ctx, `
		UPDATE subscriptions
		SET name=$1, category=$2, region=$3, plan_tier=$4, status=$5,
		    price=$6, currency=$7, cycle=$8, billing_day=$9,
		    start_date=$10, next_due_date=$11, payment_method=$12, bundle_group=$13,
		    url=$14, note=$15, updated_at=NOW()
		WHERE id=$16`,
		in.Name, in.Category, in.Region, in.PlanTier, in.Status,
		price, in.Currency, in.Cycle, in.BillingDay.Val,
		nullableDateArg(in.StartDate), nullableDateArg(in.NextDueDate),
		in.PaymentMethod, in.BundleGroup, in.URL, in.Note, id,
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

// --- Account Balances API ---

func slugifyProvider(displayName string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(displayName)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "acct"
	}
	if len(slug) > 48 {
		slug = strings.TrimRight(slug[:48], "-")
	}
	return fmt.Sprintf("%s-%d", slug, time.Now().UnixMilli())
}

func parseOptionalTimestamp(raw string) (*time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return &t, nil
		}
	}
	return nil, errors.New("checked_at 时间格式无效，需为 RFC3339 或 YYYY-MM-DD")
}

func sanitizeBalanceInput(in *BalanceInput, requireProviderOrGenerate bool) (*time.Time, error) {
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.DisplayName == "" || len([]rune(in.DisplayName)) > 120 {
		return nil, errors.New("平台显示名称不能为空且不超过 120 字")
	}

	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	if in.Provider == "" && requireProviderOrGenerate {
		in.Provider = slugifyProvider(in.DisplayName)
	}
	if len(in.Provider) > 80 {
		return nil, errors.New("provider 标识不能超过 80 字符")
	}

	in.Category = normalizeBalanceCategory(in.Category, "ai")

	// Accepts fiat currencies (USD, CNY/RMB->CNY, EUR, GBP, JPY, HKD) AND non-fiat units like "CU".
	in.Currency = normalizeCurrency(in.Currency)
	if len(in.Currency) > 16 {
		return nil, errors.New("币种/单位不能超过 16 字符")
	}

	in.Source = strings.ToLower(strings.TrimSpace(in.Source))
	if in.Source == "" {
		in.Source = "manual"
	}

	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "ok"
	}

	in.Detail = strings.TrimSpace(in.Detail)
	in.ConsoleURL = strings.TrimSpace(in.ConsoleURL)

	checkedAt, err := parseOptionalTimestamp(in.CheckedAt)
	if err != nil {
		return nil, err
	}
	return checkedAt, nil
}

const balanceSelectColumns = `
	id, provider, display_name, category,
	balance, currency, granted_balance, topped_up_balance, pending_charges,
	source, status, detail, console_url, checked_at, updated_at
`

func scanBalance(row pgx.Row) (AccountBalance, time.Time, error) {
	var b AccountBalance
	var checked, updated time.Time
	err := row.Scan(
		&b.ID, &b.Provider, &b.DisplayName, &b.Category,
		&b.Balance, &b.Currency, &b.GrantedBalance, &b.ToppedUpBalance, &b.PendingCharges,
		&b.Source, &b.Status, &b.Detail, &b.ConsoleURL, &checked, &updated,
	)
	if err != nil {
		return b, time.Time{}, err
	}
	b.Currency = normalizeCurrency(b.Currency)
	b.BalanceUSD = computeBalanceUSD(b.Balance, b.Currency)
	b.CheckedAt = checked.UTC().Format(time.RFC3339)
	b.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return b, checked.UTC(), nil
}

func (a *App) handleBalanceList(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	rows, err := a.db.Query(ctx, `
		SELECT `+balanceSelectColumns+`
		FROM account_balances
		ORDER BY (balance IS NULL), id ASC
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]AccountBalance, 0)
	var apiCount, manualCount int
	var totalUSD float64
	var lastChecked time.Time

	for rows.Next() {
		b, checked, err := scanBalance(rows)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		if b.Source == "manual" {
			manualCount++
		} else {
			apiCount++
		}
		// Only sum fiat balances (balance_usd != nil); non-fiat units like "CU" have balance_usd == nil.
		if b.BalanceUSD != nil && *b.BalanceUSD > 0 {
			totalUSD += *b.BalanceUSD
		}
		if checked.After(lastChecked) {
			lastChecked = checked
		}
		items = append(items, b)
	}
	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	// Sort: fiat USD balances DESC, then non-fiat numeric balances (e.g. CU) DESC, then NULL balances by display_name/id.
	sort.SliceStable(items, func(i, j int) bool {
		hasUSDI := items[i].BalanceUSD != nil
		hasUSDJ := items[j].BalanceUSD != nil
		if hasUSDI != hasUSDJ {
			return hasUSDI
		}
		if hasUSDI && hasUSDJ && *items[i].BalanceUSD != *items[j].BalanceUSD {
			return *items[i].BalanceUSD > *items[j].BalanceUSD
		}
		hasBalI := items[i].Balance != nil
		hasBalJ := items[j].Balance != nil
		if hasBalI != hasBalJ {
			return hasBalI
		}
		if hasBalI && hasBalJ && *items[i].Balance != *items[j].Balance {
			return *items[i].Balance > *items[j].Balance
		}
		return items[i].ID < items[j].ID
	})

	lastCheckedStr := ""
	if !lastChecked.IsZero() {
		lastCheckedStr = lastChecked.UTC().Format(time.RFC3339)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"summary": map[string]any{
			"count":           len(items),
			"api_count":       apiCount,
			"manual_count":    manualCount,
			"total_usd":       totalUSD,
			"total_cny_est":   totalUSD * usdToCNYRate,
			"last_checked_at": lastCheckedStr,
			"auth_required":   a.adminPass != "",
		},
	})
}

func (a *App) handleBalanceCreate(w http.ResponseWriter, r *http.Request) {
	if !a.checkAuth(w, r) {
		return
	}
	var in BalanceInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 JSON 请求体"})
		return
	}
	checkedAt, err := sanitizeBalanceInput(&in, true)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	var id int64
	err = a.db.QueryRow(ctx, `
		INSERT INTO account_balances (
			provider, display_name, category,
			balance, currency, granted_balance, topped_up_balance, pending_charges,
			source, status, detail, console_url, checked_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12, COALESCE($13::timestamptz, NOW()), NOW())
		ON CONFLICT (provider) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			category = EXCLUDED.category,
			balance = EXCLUDED.balance,
			currency = EXCLUDED.currency,
			granted_balance = EXCLUDED.granted_balance,
			topped_up_balance = EXCLUDED.topped_up_balance,
			pending_charges = EXCLUDED.pending_charges,
			source = EXCLUDED.source,
			status = EXCLUDED.status,
			detail = EXCLUDED.detail,
			console_url = CASE WHEN EXCLUDED.console_url <> '' THEN EXCLUDED.console_url ELSE account_balances.console_url END,
			checked_at = EXCLUDED.checked_at,
			updated_at = NOW()
		RETURNING id`,
		in.Provider, in.DisplayName, in.Category,
		in.Balance.Val, in.Currency, in.GrantedBalance.Val, in.ToppedUpBalance.Val, in.PendingCharges.Val,
		in.Source, in.Status, in.Detail, in.ConsoleURL, checkedAt,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "provider": in.Provider, "ok": true})
}

func (a *App) handleBalanceUpdate(w http.ResponseWriter, r *http.Request, id int64) {
	if !a.checkAuth(w, r) {
		return
	}
	var in BalanceInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 JSON 请求体"})
		return
	}
	checkedAt, err := sanitizeBalanceInput(&in, false)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	tag, err := a.db.Exec(ctx, `
		UPDATE account_balances
		SET provider = COALESCE(NULLIF($1, ''), provider),
		    display_name = $2,
		    category = $3,
		    balance = $4,
		    currency = $5,
		    granted_balance = $6,
		    topped_up_balance = $7,
		    pending_charges = $8,
		    source = $9,
		    status = $10,
		    detail = $11,
		    console_url = $12,
		    checked_at = COALESCE($13::timestamptz, NOW()),
		    updated_at = NOW()
		WHERE id = $14`,
		in.Provider, in.DisplayName, in.Category,
		in.Balance.Val, in.Currency, in.GrantedBalance.Val, in.ToppedUpBalance.Val, in.PendingCharges.Val,
		in.Source, in.Status, in.Detail, in.ConsoleURL, checkedAt, id,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "provider 标识已存在"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "ok": true})
}

func (a *App) handleBalanceDelete(w http.ResponseWriter, r *http.Request, id int64) {
	if !a.checkAuth(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	tag, err := a.db.Exec(ctx, `DELETE FROM account_balances WHERE id=$1`, id)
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
	log.Println("connected to PostgreSQL and ensured subscriptions & account_balances tables")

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

	mux.HandleFunc("/api/styles", func(w http.ResponseWriter, r *http.Request) {
		cur := defaultStyleID
		if c, err := r.Cookie("subledger_style"); err == nil {
			if id, ok := normalizeStyleID(c.Value); ok {
				cur = id
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"default": defaultStyleID,
			"current": cur,
			"styles":  stylesCatalog,
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		styleID := resolveStyleID(w, r)
		includeSwitcher := r.URL.Query().Get("noswitcher") != "1"
		body, err := renderThemeHTML(styleID, includeSwitcher)
		if err != nil {
			http.Error(w, "theme load error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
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
			s, err := scanSubscription(
				app.db.QueryRow(c, `SELECT `+subSelectColumns+` FROM subscriptions WHERE id=$1`, id),
				todayCSTAsUTC(),
			)
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
				return
			}
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, s)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		}
	})

	mux.HandleFunc("/api/balances", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.handleBalanceList(w, r)
		case http.MethodPost:
			app.handleBalanceCreate(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		}
	})

	mux.HandleFunc("/api/balances/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/balances/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 ID"})
			return
		}
		switch r.Method {
		case http.MethodPut:
			app.handleBalanceUpdate(w, r, id)
		case http.MethodDelete:
			app.handleBalanceDelete(w, r, id)
		case http.MethodGet:
			c, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			b, _, err := scanBalance(
				app.db.QueryRow(c, `SELECT `+balanceSelectColumns+` FROM account_balances WHERE id=$1`, id),
			)
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
				return
			}
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, b)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		}
	})

	log.Printf("SubLedger listening on :%s", port)
	if err := http.ListenAndServe(":"+port, antiBotMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
