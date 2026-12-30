package store

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"subledger/internal/model"
)

const balanceSelectColumns = `
	id, provider, display_name, category,
	balance, currency, granted_balance, topped_up_balance, pending_charges,
	low_threshold, expires_note,
	source, status, detail, console_url, checked_at, updated_at
`

// LoadFXTable reads live FX rates from PostgreSQL `fx_rates`, falling back cleanly
// to DefaultFXTable when the table has not been populated yet.
func (s *Store) LoadFXTable(ctx context.Context) model.FXTable {
	fx := model.DefaultFXTable()
	rows, err := s.pool.Query(ctx, `SELECT currency, rate_per_usd, updated_at FROM fx_rates`)
	if err != nil {
		return fx
	}
	defer rows.Close()

	var latest time.Time
	for rows.Next() {
		var cur string
		var ratePerUSD float64
		var upd time.Time
		if err := rows.Scan(&cur, &ratePerUSD, &upd); err != nil {
			continue
		}
		cur = model.NormalizeCurrency(cur)
		if ratePerUSD <= 0 {
			continue
		}
		fx.ToUSD[cur] = 1.0 / ratePerUSD
		if cur == "CNY" {
			fx.USDToCNY = ratePerUSD
		}
		if upd.After(latest) {
			latest = upd
		}
	}
	fx.ToUSD["USD"] = 1.0
	if !latest.IsZero() {
		fx.UpdatedAt = latest.UTC().Format(time.RFC3339)
	}
	return fx
}

func scanBalance(row pgx.Row, fx model.FXTable) (model.AccountBalance, time.Time, error) {
	var b model.AccountBalance
	var checked, updated time.Time
	err := row.Scan(
		&b.ID, &b.Provider, &b.DisplayName, &b.Category,
		&b.Balance, &b.Currency, &b.GrantedBalance, &b.ToppedUpBalance, &b.PendingCharges,
		&b.LowThreshold, &b.ExpiresNote,
		&b.Source, &b.Status, &b.Detail, &b.ConsoleURL, &checked, &updated,
	)
	if err != nil {
		return b, time.Time{}, err
	}
	b.Currency = model.NormalizeCurrency(b.Currency)
	b.BalanceUSD = model.ComputeBalanceUSDWithFX(b.Balance, b.Currency, fx)
	b.IsLow = b.Balance != nil && b.LowThreshold != nil && *b.Balance <= *b.LowThreshold
	b.CheckedAt = checked.UTC().Format(time.RFC3339)
	b.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return b, checked.UTC(), nil
}

// ListBalances returns all account balances sorted by fiat USD DESC, then non-fiat
// numeric balances DESC, then NULL balances, alongside fiat-only summary totals.
func (s *Store) ListBalances(ctx context.Context) ([]model.AccountBalance, model.BalanceSummary, error) {
	fx := s.LoadFXTable(ctx)
	rows, err := s.pool.Query(ctx, `
		SELECT `+balanceSelectColumns+`
		FROM account_balances
		ORDER BY (balance IS NULL), id ASC
	`)
	if err != nil {
		return nil, model.BalanceSummary{}, err
	}
	defer rows.Close()

	items := make([]model.AccountBalance, 0)
	var summary model.BalanceSummary
	var lastChecked time.Time

	for rows.Next() {
		b, checked, err := scanBalance(rows, fx)
		if err != nil {
			return nil, model.BalanceSummary{}, err
		}
		if b.Source == "manual" {
			summary.ManualCount++
		} else {
			summary.APICount++
		}
		if b.IsLow {
			summary.LowCount++
		}
		// Strictly sum fiat balances only (balance_usd != nil); non-fiat units like "CU" have balance_usd == nil.
		if b.BalanceUSD != nil && *b.BalanceUSD > 0 {
			summary.TotalUSD += *b.BalanceUSD
		}
		if checked.After(lastChecked) {
			lastChecked = checked
		}
		items = append(items, b)
	}
	if err := rows.Err(); err != nil {
		return nil, model.BalanceSummary{}, err
	}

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

	summary.Count = len(items)
	summary.USDToCNY = fx.USDToCNY
	summary.FXUpdatedAt = fx.UpdatedAt
	summary.TotalCNYEst = summary.TotalUSD * fx.USDToCNY
	if !lastChecked.IsZero() {
		summary.LastCheckedAt = lastChecked.UTC().Format(time.RFC3339)
	}
	return items, summary, nil
}

// GetBalance fetches a single account balance row by ID.
func (s *Store) GetBalance(ctx context.Context, id int64) (model.AccountBalance, error) {
	fx := s.LoadFXTable(ctx)
	b, _, err := scanBalance(
		s.pool.QueryRow(ctx, `SELECT `+balanceSelectColumns+` FROM account_balances WHERE id=$1`, id),
		fx,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AccountBalance{}, ErrNotFound
	}
	return b, err
}

func (s *Store) recordDailySnapshot(ctx context.Context, provider string, balance *float64, currency string) {
	if balance == nil || provider == "" {
		return
	}
	fx := s.LoadFXTable(ctx)
	balUSD := model.ComputeBalanceUSDWithFX(balance, currency, fx)
	today := model.TodayCSTAsUTC().Format("2006-01-02")
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO balance_snapshots (provider, snapshot_date, balance, currency, balance_usd)
		VALUES ($1, $2::date, $3, $4, $5)
		ON CONFLICT (provider, snapshot_date) DO UPDATE SET
			balance = EXCLUDED.balance,
			currency = EXCLUDED.currency,
			balance_usd = EXCLUDED.balance_usd`,
		provider, today, *balance, model.NormalizeCurrency(currency), balUSD,
	)
}

// ListBalanceHistory returns chronological daily snapshots for a balance row over the last N days.
func (s *Store) ListBalanceHistory(ctx context.Context, id int64, days int) (model.AccountBalance, []model.BalanceSnapshot, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}
	bal, err := s.GetBalance(ctx, id)
	if err != nil {
		return model.AccountBalance{}, nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT TO_CHAR(snapshot_date, 'YYYY-MM-DD'), balance, currency, balance_usd
		FROM balance_snapshots
		WHERE provider = $1 AND snapshot_date >= (CURRENT_DATE - $2::int)
		ORDER BY snapshot_date ASC`,
		bal.Provider, days,
	)
	if err != nil {
		return bal, nil, err
	}
	defer rows.Close()

	points := make([]model.BalanceSnapshot, 0)
	for rows.Next() {
		var pt model.BalanceSnapshot
		if err := rows.Scan(&pt.Date, &pt.Balance, &pt.Currency, &pt.BalanceUSD); err != nil {
			return bal, nil, err
		}
		points = append(points, pt)
	}
	return bal, points, rows.Err()
}

// UpsertBalance inserts or updates an account balance keyed by unique provider slug.
func (s *Store) UpsertBalance(ctx context.Context, in model.BalanceInput, checkedAt *time.Time) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO account_balances (
			provider, display_name, category,
			balance, currency, granted_balance, topped_up_balance, pending_charges,
			low_threshold, expires_note,
			source, status, detail, console_url, checked_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14, COALESCE($15::timestamptz, NOW()), NOW())
		ON CONFLICT (provider) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			category = EXCLUDED.category,
			balance = EXCLUDED.balance,
			currency = EXCLUDED.currency,
			granted_balance = EXCLUDED.granted_balance,
			topped_up_balance = EXCLUDED.topped_up_balance,
			pending_charges = EXCLUDED.pending_charges,
			low_threshold = COALESCE(EXCLUDED.low_threshold, account_balances.low_threshold),
			expires_note = CASE WHEN EXCLUDED.expires_note <> '' THEN EXCLUDED.expires_note ELSE account_balances.expires_note END,
			source = EXCLUDED.source,
			status = EXCLUDED.status,
			detail = EXCLUDED.detail,
			console_url = CASE WHEN EXCLUDED.console_url <> '' THEN EXCLUDED.console_url ELSE account_balances.console_url END,
			checked_at = EXCLUDED.checked_at,
			updated_at = NOW()
		RETURNING id`,
		in.Provider, in.DisplayName, in.Category,
		in.Balance.Val, in.Currency, in.GrantedBalance.Val, in.ToppedUpBalance.Val, in.PendingCharges.Val,
		in.LowThreshold.Val, in.ExpiresNote,
		in.Source, in.Status, in.Detail, in.ConsoleURL, checkedAt,
	).Scan(&id)
	if err == nil {
		s.recordDailySnapshot(ctx, in.Provider, in.Balance.Val, in.Currency)
	}
	return id, err
}

// UpdateBalance modifies an existing account balance row by ID.
func (s *Store) UpdateBalance(ctx context.Context, id int64, in model.BalanceInput, checkedAt *time.Time) error {
	var provider string
	err := s.pool.QueryRow(ctx, `
		UPDATE account_balances
		SET provider = COALESCE(NULLIF($1, ''), provider),
		    display_name = $2,
		    category = $3,
		    balance = $4,
		    currency = $5,
		    granted_balance = $6,
		    topped_up_balance = $7,
		    pending_charges = $8,
		    low_threshold = $9,
		    expires_note = $10,
		    source = $11,
		    status = $12,
		    detail = $13,
		    console_url = $14,
		    checked_at = COALESCE($15::timestamptz, NOW()),
		    updated_at = NOW()
		WHERE id = $16
		RETURNING provider`,
		in.Provider, in.DisplayName, in.Category,
		in.Balance.Val, in.Currency, in.GrantedBalance.Val, in.ToppedUpBalance.Val, in.PendingCharges.Val,
		in.LowThreshold.Val, in.ExpiresNote,
		in.Source, in.Status, in.Detail, in.ConsoleURL, checkedAt, id,
	).Scan(&provider)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrConflict
		}
		return err
	}
	s.recordDailySnapshot(ctx, provider, in.Balance.Val, in.Currency)
	return nil
}

// DeleteBalance removes an account balance row by ID.
func (s *Store) DeleteBalance(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM account_balances WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
