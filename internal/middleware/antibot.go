package middleware

import (
	"net/http"
	"strings"
)

// RobotsTxt is served on GET /robots.txt to disallow search engines and AI crawlers.
const RobotsTxt = `# Block all search engines and AI crawlers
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

// IsBlockedBot reports whether the given User-Agent matches a blocked crawler or AI bot.
func IsBlockedBot(ua string) bool {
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

// AntiBot injects anti-indexing/security headers on every response and rejects
// known crawlers and AI bots with 403 Forbidden (except on /robots.txt and /health).
func AntiBot(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex, noai, noimageai")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")

		if r.URL.Path != "/robots.txt" && r.URL.Path != "/health" {
			if IsBlockedBot(r.UserAgent()) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte("403 Forbidden: Crawlers and AI bots are not permitted.\n"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
