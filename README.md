# SubLedger v2.0.0

A lightweight, single-binary **Go 1.27 + PostgreSQL 18** personal subscription & prepaid cloud balance ledger — featuring a modular Go backend, **11 built-in switchable pure-CSS skins** (`01` ~ `11`), normalized recurring-cost analytics, non-fiat compute-unit tracking (e.g. `CU`), and built-in 4-layer anti-crawler / AI bot protection.

---

## Highlights

- **Modular Go 1.27 single binary**: Cleanly structured under `cmd/subledger`, `internal/{model,store,api,middleware}`, and `web/` (`//go:embed index.html base.css app.js themes/skins.css`), compiling into a ~15 MB Alpine container running comfortably on low-memory instances.
- **Zero external frontend dependencies**: Pure HTML/CSS/JS with native system typography — zero CDN font leaks and instant page loads anywhere.
- **Normalized Subscription Ledger (`subscriptions`)**:
  - Tracks `category`, `region`, `plan_tier`, `status` (`auto_renew` / `expiring` / `inactive`), `billing_day` (auto-rolls forward monthly due dates in CST UTC+8), `start_date`, `next_due_date`, `payment_method`, `bundle_group`, `url`, and `note`.
  - Automatically separates active recurring monthly burn from cancelled/archived subscriptions.
- **Prepaid Balance & Resource Tracker (`account_balances`)**:
  - Tracks fiat prepaid wallets (`USD`, `CNY`, `EUR`, `JPY`, `HKD`, `GBP`) alongside non-fiat compute resources (`CU`) while strictly excluding non-fiat units from `balance_usd` and `total_usd`.
  - **Zero third-party keys on the web server**: Designed so a local trusted sync script probes read-only provider APIs locally and pushes only sanitized numeric snapshots into PostgreSQL.
- **11 Built-in Switchable Skins (`01` ~ `11`)**:
  - Instant skin & light/dark mode switching powered by `/api/styles` and `/assets/skins.css`, with `/?style=01`..`11` and `subledger_style` cookie persistence.
- **4-Layer Search Engine & AI Bot Blocking**:
  - Global `X-Robots-Tag: noindex, nofollow, noarchive, nosnippet, noimageindex, noai, noimageai`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
  - Middleware returning `403 Forbidden` to 45+ search engine and AI crawler user agents (while keeping `/robots.txt` and `/health` accessible).
  - Explicit `/robots.txt` disallow rules + HTML `<meta>` noindex/TDM reservation tags.

---

## Project Layout

```text
cmd/subledger/main.go        # Entrypoint & graceful HTTP shutdown
internal/
  model/types.go             # Domain models, FlexInt/FlexFloat, FX & CST date math, 11-skin catalog
  store/                     # PostgreSQL pool, idempotent schema migrations, CRUD queries
  api/                       # REST API router, handlers, embedded static asset serving
  middleware/antibot.go      # 4-layer anti-crawler & AI bot blocking middleware
web/
  embed.go                   # //go:embed index.html base.css app.js themes/skins.css
  index.html, base.css, app.js, themes/skins.css
```

---

## Built-in Skins (`01` ~ `11`)

| ID | Skin | Default Mode |
|---|---|---|
| `01` | 瑞士扁平极简 (Default) | `light` |
| `02` | 无框留白极简 | `light` |
| `03` | Apple Bento 卡片 | `light` |
| `04` | 工业硬件 OP-05 | `light` |
| `05` | 日系暖纸手账 | `light` |
| `06` | 硬核终端 TUI | `dark` |
| `07` | 新粗野主义 | `light` |
| `08` | 苹果毛玻璃流光 | `light` |
| `09` | Linear 深空极客 | `dark` |
| `10` | 复古 90s 桌面 | `light` |
| `11` | Stripe 现代金融 | `light` |

---

## Quick Start

### 1. Docker Compose (PostgreSQL 18 + SubLedger)

```bash
docker compose up --build
# Open http://localhost:8080
```

### 2. Local Development (`Go 1.27+`)

```bash
cp .env.example .env
# Edit DATABASE_URL in .env
set -a && source .env && set +a
go run ./cmd/subledger
```

---

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `PORT` | No | `8080` | HTTP listen port |
| `DATABASE_URL` (or `POSTGRES_URI`) | **Yes** | — | PostgreSQL 18+ connection URI |
| `ADMIN_PASS` | No | `""` | Optional passphrase protecting write endpoints (`POST`/`PUT`/`DELETE`) via `X-Admin-Pass` header |

---

## REST API & Routes

- `GET /` — Embedded SPA shell (supports `/?style=01`..`11` cookie setter)
- `GET /assets/base.css` · `GET /assets/app.js` · `GET /assets/skins.css` — Embedded frontend assets
- `GET /health` — PostgreSQL connectivity & server version check
- `GET /api/styles` — Built-in 11-skin catalog & active cookie state
- `GET /api/subscriptions` — Normalized subscriptions + recurring/annualized financial summary
- `POST /api/subscriptions` · `GET /api/subscriptions/{id}` · `PUT /api/subscriptions/{id}` · `DELETE /api/subscriptions/{id}`
- `GET /api/balances` — Prepaid wallets + compute resources + fiat-only USD/CNY summary
- `POST /api/balances` · `GET /api/balances/{id}` · `PUT /api/balances/{id}` · `DELETE /api/balances/{id}`
- `GET /robots.txt` — Search engine & AI crawler disallow rules

---

## License

[MIT](./LICENSE)
