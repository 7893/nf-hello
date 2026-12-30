package store

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"subledger/internal/model"
)

const subSelectColumns = `
	id, name, category, region, plan_tier, status,
	price, currency, cycle, billing_day,
	TO_CHAR(start_date, 'YYYY-MM-DD'),
	TO_CHAR(next_due_date, 'YYYY-MM-DD'),
	payment_method, bundle_group, url, note,
	created_at, updated_at
`

func scanSubscription(row pgx.Row, today time.Time, fx model.FXTable) (model.Subscription, error) {
	var s model.Subscription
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
	model.EnrichSubscriptionWithFX(&s, today, fx)
	s.CreatedAt = created.UTC().Format(time.RFC3339)
	s.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return s, nil
}

// ListSubscriptions returns all enriched subscriptions sorted by active due date
// alongside financial, payment-method breakdown, and status summary metrics.
func (s *Store) ListSubscriptions(ctx context.Context) ([]model.Subscription, model.SubSummary, error) {
	fx := s.LoadFXTable(ctx)
	rows, err := s.pool.Query(ctx, `
		SELECT `+subSelectColumns+`
		FROM subscriptions
		ORDER BY (next_due_date IS NULL), next_due_date ASC, id DESC
	`)
	if err != nil {
		return nil, model.SubSummary{}, err
	}
	defer rows.Close()

	today := model.TodayCSTAsUTC()
	items := make([]model.Subscription, 0)
	var summary model.SubSummary
	payMap := make(map[string]*model.PaymentBreakdownItem)

	for rows.Next() {
		item, err := scanSubscription(rows, today, fx)
		if err != nil {
			return nil, model.SubSummary{}, err
		}
		switch item.Status {
		case "auto_renew":
			summary.AutoRenewCount++
			summary.ActiveCount++
			summary.AutoRenewMonthlyUSD += item.MonthlyUSD
			summary.MonthlyUSD += item.MonthlyUSD
		case "expiring":
			summary.ExpiringCount++
			summary.ActiveCount++
			summary.MonthlyUSD += item.MonthlyUSD
		case "inactive":
			summary.InactiveCount++
		}
		if item.Status != "inactive" {
			if item.Price == 0 || strings.EqualFold(item.Cycle, "free") {
				summary.FreeCount++
			} else {
				summary.PaidCount++
			}
			// Aggregate payment-method monthly burn across active items (bundle child $0 items still count once under their channel)
			pm := strings.TrimSpace(item.PaymentMethod)
			if pm == "" {
				pm = "未填写付款方式"
			}
			entry, ok := payMap[pm]
			if !ok {
				entry = &model.PaymentBreakdownItem{PaymentMethod: pm}
				payMap[pm] = entry
			}
			entry.Count++
			entry.MonthlyUSD += item.MonthlyUSD
			if item.Status == "auto_renew" {
				entry.AutoRenewCount++
				entry.AutoRenewMonthlyUSD += item.MonthlyUSD
			}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, model.SubSummary{}, err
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

	breakdown := make([]model.PaymentBreakdownItem, 0, len(payMap))
	for _, entry := range payMap {
		entry.MonthlyCNYEst = entry.MonthlyUSD * fx.USDToCNY
		breakdown = append(breakdown, *entry)
	}
	sort.Slice(breakdown, func(i, j int) bool {
		if breakdown[i].MonthlyUSD != breakdown[j].MonthlyUSD {
			return breakdown[i].MonthlyUSD > breakdown[j].MonthlyUSD
		}
		if breakdown[i].AutoRenewMonthlyUSD != breakdown[j].AutoRenewMonthlyUSD {
			return breakdown[i].AutoRenewMonthlyUSD > breakdown[j].AutoRenewMonthlyUSD
		}
		return breakdown[i].PaymentMethod < breakdown[j].PaymentMethod
	})

	summary.Count = len(items)
	summary.USDToCNY = fx.USDToCNY
	summary.FXUpdatedAt = fx.UpdatedAt
	summary.AutoRenewCNYEst = summary.AutoRenewMonthlyUSD * fx.USDToCNY
	summary.YearlyUSD = summary.MonthlyUSD * 12
	summary.MonthlyCNYEst = summary.MonthlyUSD * fx.USDToCNY
	summary.PaymentBreakdown = breakdown
	return items, summary, nil
}

// GetSubscription fetches a single subscription by ID.
func (s *Store) GetSubscription(ctx context.Context, id int64) (model.Subscription, error) {
	fx := s.LoadFXTable(ctx)
	item, err := scanSubscription(
		s.pool.QueryRow(ctx, `SELECT `+subSelectColumns+` FROM subscriptions WHERE id=$1`, id),
		model.TodayCSTAsUTC(),
		fx,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Subscription{}, ErrNotFound
	}
	return item, err
}

// CreateSubscription inserts a sanitized subscription and returns its new ID.
func (s *Store) CreateSubscription(ctx context.Context, in model.SubInput, price float64) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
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
	return id, err
}

// UpdateSubscription replaces an existing subscription row by ID.
func (s *Store) UpdateSubscription(ctx context.Context, id int64, in model.SubInput, price float64) error {
	tag, err := s.pool.Exec(ctx, `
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
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteSubscription removes a subscription row by ID.
func (s *Store) DeleteSubscription(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
