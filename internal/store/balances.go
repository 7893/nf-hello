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
	source, status, detail, console_url, checked_at, updated_at
`

func scanBalance(row pgx.Row) (model.AccountBalance, time.Time, error) {
	var b model.AccountBalance
	var checked, updated time.Time
	err := row.Scan(
		&b.ID, &b.Provider, &b.DisplayName, &b.Category,
		&b.Balance, &b.Currency, &b.GrantedBalance, &b.ToppedUpBalance, &b.PendingCharges,
		&b.Source, &b.Status, &b.Detail, &b.ConsoleURL, &checked, &updated,
	)
	if err != nil {
		return b, time.Time{}, err
	}
	b.Currency = model.NormalizeCurrency(b.Currency)
	b.BalanceUSD = model.ComputeBalanceUSD(b.Balance, b.Currency)
	b.CheckedAt = checked.UTC().Format(time.RFC3339)
	b.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return b, checked.UTC(), nil
}

// ListBalances returns all account balances sorted by fiat USD DESC, then non-fiat
// numeric balances DESC, then NULL balances, alongside fiat-only summary totals.
func (s *Store) ListBalances(ctx context.Context) ([]model.AccountBalance, model.BalanceSummary, error) {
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
		b, checked, err := scanBalance(rows)
		if err != nil {
			return nil, model.BalanceSummary{}, err
		}
		if b.Source == "manual" {
			summary.ManualCount++
		} else {
			summary.APICount++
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

	// Sort: fiat USD balances DESC, then non-fiat numeric balances (e.g. CU) DESC, then NULL balances by ID.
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
	summary.TotalCNYEst = summary.TotalUSD * model.USDToCNYRate
	if !lastChecked.IsZero() {
		summary.LastCheckedAt = lastChecked.UTC().Format(time.RFC3339)
	}
	return items, summary, nil
}

// GetBalance fetches a single account balance row by ID.
func (s *Store) GetBalance(ctx context.Context, id int64) (model.AccountBalance, error) {
	b, _, err := scanBalance(
		s.pool.QueryRow(ctx, `SELECT `+balanceSelectColumns+` FROM account_balances WHERE id=$1`, id),
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AccountBalance{}, ErrNotFound
	}
	return b, err
}

// UpsertBalance inserts or updates an account balance keyed by unique provider slug.
func (s *Store) UpsertBalance(ctx context.Context, in model.BalanceInput, checkedAt *time.Time) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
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
	return id, err
}

// UpdateBalance modifies an existing account balance row by ID.
func (s *Store) UpdateBalance(ctx context.Context, id int64, in model.BalanceInput, checkedAt *time.Time) error {
	tag, err := s.pool.Exec(ctx, `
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
			return ErrConflict
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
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
