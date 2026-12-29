# SubLedger

A lightweight, single-binary **Go 1.27 + PostgreSQL 18** personal subscription & prepaid cloud balance ledger — featuring **11 built-in switchable UI themes** with a zero-conflict Shadow DOM theme switcher, normalized recurring-cost analytics, non-fiat compute-unit tracking (e.g. `CU`), and built-in 4-layer anti-crawler / AI bot protection.

---

## Highlights

- **Ultra-lightweight Go 1.27 single binary**: Compiles with `//go:embed themes/*.html` into a ~15 MB Alpine container running comfortably on ~15 MiB RAM (ideal for 256 MiB micro containers or self-hosted VPS).
- **Zero external frontend dependencies**: Pure HTML/CSS/JS with native system typography — zero CDN font leaks and instant page loads anywhere.
- **Normalized Subscription Ledger (`subscriptions`)**:
  - Tracks `category`, `region`, `plan_tier`, `status` (`auto_renew` / `expiring` / `inactive`), `billing_day` (auto-rolls forward monthly due dates), `start_date`, `next_due_date`, `payment_method`, `bundle_group` (avoids double-counting bundled memberships), `url`, and `note`.
  - Automatically separates active recurring monthly burn from cancelled/archived subscriptions.
- **Prepaid Balance & Resource Tracker (`account_balances`)**:
  - Tracks fiat prepaid wallets (`USD`, `CNY`, `EUR`, `JPY`, `HKD`, `GBP`) alongside non-fiat compute resources (`CU`) without mixing compute units into cash totals.
  - **Zero third-party keys on the web server**: Designed so a local trusted sync script probes read-only provider APIs locally and pushes only sanitized numeric snapshots into PostgreSQL.
- **11 Built-in Switchable Themes (`01` ~ `11`)**:
  - Switch instantly via the floating bottom-left **Shadow DOM** theme dock, `/?style=01`..`11`, or keyboard shortcuts `[` / `]` (persisted via `subledger_style` cookie).
- **4-Layer Search Engine & AI Bot Blocking**:
  - Global `X-Robots-Tag: noindex, nofollow, noarchive, nosnippet, noimageindex, noai, noimageai`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
  - Middleware returning `403 Forbidden` to 45+ search engine and AI crawler user agents.
  - Explicit `/robots.txt` disallow rules + HTML `<meta>` noindex/TDM reservation tags across all themes.

---

## Built-in Themes (`01` ~ `11`)

| ID | Theme | Scope |
|---|---|---|
| `01` | **Swiss Flat Minimalist (Default)** | Full (Subscriptions + Balances & CU) |
| `02` | Airy Borderless Minimalist | Full (Subscriptions + Balances & CU) |
| `03` | Apple Soft Bento Editorial | Full (Subscriptions + Balances & CU) |
| `04` | Industrial Hardware (`OP-05`) | Full (Subscriptions + Balances & CU) |
| `05` | Japanese Warm Paper Editorial (`Washi / Sumi`) | Full (Subscriptions + Balances & CU) |
| `06` | Hardcore Terminal Telemetry (`CRT-Green / VT-Amber`) | Full (Subscriptions + Balances & CU) |
| `07` | Neo-Brutalism Poster (`Pop-Day / Zine-Night`) | Full (Subscriptions + Balances & CU) |
| `08` | Apple Liquid Glass (`Daylight / Midnight Aurora`) | Full (Subscriptions + Balances & CU) |
| `09` | Linear Deep-Space Obsidian | Full (Subscriptions + Balances & CU) |
| `10` | Retro 90s Desktop OS (`Win95 / Mac OS 9`) | Full (Subscriptions + Balances & CU) |
| `11` | Modern Fintech Console (`Stripe / Mercury`) | Full (Subscriptions + Balances & CU) |

---

## Quick Start

### 1. Docker Compose (PostgreSQL 18 + SubLedger)

```bash
docker compose up --build
# Open http://localhost:8080
```

### 2. Run Prebuilt Container Image (GHCR)

```bash
docker run -d --name subledger \
  -p 8080:8080 \
  -e PORT=8080 \
  -e DATABASE_URL="postgres://user:pass@host:5432/subledger?sslmode=require" \
  -e ADMIN_PASS="change-me-in-production" \
  ghcr.io/7893/subledger:latest
```

### 3. Local Development (`Go 1.27+`)

```bash
cp .env.example .env
# Edit DATABASE_URL in .env
set -a && source .env && set +a
go run .
```

---

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `PORT` | No | `8080` | HTTP listen port |
| `DATABASE_URL` (or `POSTGRES_URI`) | **Yes** | — | PostgreSQL 18+ connection URI |
| `ADMIN_PASS` | No | `""` | Optional passphrase protecting write endpoints (`POST`/`PUT`/`DELETE`) via `X-Admin-Pass` header |

---

## REST API

- `GET /health` — PostgreSQL connectivity & server version check
- `GET /api/styles` — Built-in 11-theme catalog & active cookie state
- `GET /api/subscriptions` — Normalized subscriptions + recurring/annualized financial summary
- `POST /api/subscriptions` · `PUT /api/subscriptions/{id}` · `DELETE /api/subscriptions/{id}`
- `GET /api/balances` — Prepaid wallets + compute resources + fiat USD/CNY summary
- `POST /api/balances` · `PUT /api/balances/{id}` · `DELETE /api/balances/{id}`
- `GET /robots.txt` — Search engine & AI crawler disallow rules

---

## Security & Privacy Notes

- Never commit `.env`, database credentials, or personal billing spreadsheets.
- For prepaid balance polling, keep third-party provider API keys strictly on a trusted local machine and write only numeric snapshots to `account_balances`.
- When deploying on a public URL with real personal data, set a strong `ADMIN_PASS` (or place the instance behind your preferred reverse-proxy authentication).

---

## License

[MIT](./LICENSE)
