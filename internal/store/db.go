package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNotFound indicates the requested ledger row does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrConflict indicates a unique constraint violation (e.g. duplicate provider).
	ErrConflict = errors.New("unique constraint violation")
)

// Store wraps the PostgreSQL connection pool for SubLedger persistence.
type Store struct {
	pool *pgxpool.Pool
}

// Connect opens a PostgreSQL connection pool with startup retries.
func Connect(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}
	cfg.MaxConns = 5
	cfg.MinConns = 1

	var pool *pgxpool.Pool
	const maxAttempts = 10
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if perr := pool.Ping(ctx); perr == nil {
				return &Store{pool: pool}, nil
			} else {
				err = perr
				pool.Close()
			}
		}
		log.Printf("waiting for postgres (attempt %d/%d): %v", attempt, maxAttempts, err)
		if attempt < maxAttempts {
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("connect postgres cancelled: %w", ctx.Err())
			case <-time.After(2 * time.Second):
			}
		}
	}
	return nil, fmt.Errorf("connect postgres failed: %w", err)
}

// Close releases all pooled database connections.
func (s *Store) Close() {
	if s != nil && s.pool != nil {
		s.pool.Close()
	}
}

// PingVersion verifies DB connectivity and returns PostgreSQL's server_version string.
func (s *Store) PingVersion(ctx context.Context) (string, error) {
	var pgVer string
	if err := s.pool.QueryRow(ctx, "SELECT current_setting('server_version')").Scan(&pgVer); err != nil {
		return "", err
	}
	return pgVer, nil
}

// InitSchema ensures both tables and idempotent column migrations exist, and seeds
// generic fallback demo entries ONLY when subscriptions is completely empty.
func (s *Store) InitSchema(ctx context.Context) error {
	const schema = `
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
    low_threshold DOUBLE PRECISION,
    expires_note TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'manual',
    status TEXT NOT NULL DEFAULT 'ok',
    detail TEXT NOT NULL DEFAULT '',
    console_url TEXT NOT NULL DEFAULT '',
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE account_balances ADD COLUMN IF NOT EXISTS low_threshold DOUBLE PRECISION;
ALTER TABLE account_balances ADD COLUMN IF NOT EXISTS expires_note TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS fx_rates (
    currency TEXT PRIMARY KEY,
    rate_per_usd DOUBLE PRECISION NOT NULL,
    source TEXT NOT NULL DEFAULT 'default',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS balance_snapshots (
    id BIGSERIAL PRIMARY KEY,
    provider TEXT NOT NULL,
    snapshot_date DATE NOT NULL,
    balance DOUBLE PRECISION,
    currency TEXT NOT NULL DEFAULT 'USD',
    balance_usd DOUBLE PRECISION,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider, snapshot_date)
);
CREATE INDEX IF NOT EXISTS idx_balance_snapshots_provider_date
    ON balance_snapshots (provider, snapshot_date DESC);`

	if _, err := s.pool.Exec(ctx, schema); err != nil {
		return err
	}

	var count int
	if err := s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM subscriptions").Scan(&count); err != nil {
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
		for _, seed := range seeds {
			var dueArg any
			if seed.due != "" {
				dueArg = seed.due
			}
			_, err := s.pool.Exec(ctx,
				`INSERT INTO subscriptions (name, category, price, currency, cycle, next_due_date, url, note)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				seed.name, seed.cat, seed.price, seed.cur, seed.cycle, dueArg, seed.url, seed.note,
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func nullableDateArg(s string) any {
	if s == "" {
		return nil
	}
	return s
}
