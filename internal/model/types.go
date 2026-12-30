package model

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// DefaultStyleID is the default built-in UI skin identifier.
const DefaultStyleID = "01"

// USDToCNYRate is the reference FX conversion rate used for CNY estimates.
const USDToCNYRate = 7.25

// FxToUSD maps recognized fiat currency codes to their USD conversion factor.
// Non-fiat resource units (such as "CU") are intentionally excluded.
var FxToUSD = map[string]float64{
	"USD": 1.0,
	"CNY": 1.0 / USDToCNYRate,
	"EUR": 1.08,
	"GBP": 1.27,
	"JPY": 1.0 / 155.0,
	"HKD": 1.0 / 7.80,
}

// StyleInfo describes a switchable visual skin exposed by GET /api/styles.
type StyleInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Group       string   `json:"group"`
	DefaultMode string   `json:"defaultMode"`
	Swatches    []string `json:"swatches"`
	Full        bool     `json:"full"`
}

// StylesCatalog lists all 11 built-in SubLedger skins.
var StylesCatalog = []StyleInfo{
	{
		ID:          "01",
		Name:        "瑞士扁平极简",
		Group:       "瑞士极简",
		DefaultMode: "light",
		Swatches:    []string{"#ffffff", "#111111", "#16a34a"},
		Full:        true,
	},
	{
		ID:          "02",
		Name:        "无框留白极简",
		Group:       "极简留白",
		DefaultMode: "light",
		Swatches:    []string{"#ffffff", "#666666", "#0284c7"},
		Full:        true,
	},
	{
		ID:          "03",
		Name:        "Apple Bento 卡片",
		Group:       "柔和卡片",
		DefaultMode: "light",
		Swatches:    []string{"#f5f5f7", "#0071e3", "#ffffff"},
		Full:        true,
	},
	{
		ID:          "04",
		Name:        "工业硬件 OP-05",
		Group:       "硬件仪表",
		DefaultMode: "light",
		Swatches:    []string{"#ecece7", "#151715", "#ff4d00"},
		Full:        true,
	},
	{
		ID:          "05",
		Name:        "日系暖纸手账",
		Group:       "和纸杂志",
		DefaultMode: "light",
		Swatches:    []string{"#fbf8f1", "#b84a39", "#4c6e54"},
		Full:        true,
	},
	{
		ID:          "06",
		Name:        "硬核终端 TUI",
		Group:       "终端 TUI",
		DefaultMode: "dark",
		Swatches:    []string{"#080c09", "#38f288", "#f5b841"},
		Full:        true,
	},
	{
		ID:          "07",
		Name:        "新粗野主义",
		Group:       "波普粗野",
		DefaultMode: "light",
		Swatches:    []string{"#fffdf4", "#ffe500", "#111111"},
		Full:        true,
	},
	{
		ID:          "08",
		Name:        "霜白毛玻璃",
		Group:       "质感与硬件",
		DefaultMode: "light",
		Swatches:    []string{"#edf1f5", "#ffffff", "#0071e3"},
		Full:        true,
	},
	{
		ID:          "09",
		Name:        "Linear 深空极客",
		Group:       "暗色与极客",
		DefaultMode: "dark",
		Swatches:    []string{"#090a0c", "#14161b", "#4f6ef7"},
		Full:        true,
	},
	{
		ID:          "10",
		Name:        "复古 90s 桌面",
		Group:       "经典与个性",
		DefaultMode: "light",
		Swatches:    []string{"#008080", "#c0c0c0", "#000080"},
		Full:        true,
	},
	{
		ID:          "11",
		Name:        "现代金融控制台",
		Group:       "经典与个性",
		DefaultMode: "light",
		Swatches:    []string{"#f6f8fb", "#ffffff", "#1e3a5f"},
		Full:        true,
	},
}

// NormalizeStyleID validates and zero-pads a raw style identifier (e.g. "1" -> "01").
func NormalizeStyleID(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		s = "0" + s
	}
	for _, st := range StylesCatalog {
		if st.ID == s {
			return st.ID, true
		}
	}
	return "", false
}

// FlexInt decodes JSON null, "", integer, or numeric string into *int.
type FlexInt struct {
	Val *int
}

// UnmarshalJSON implements json.Unmarshaler for FlexInt.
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

// UnmarshalJSON implements json.Unmarshaler for FlexFloat.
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

// Subscription represents a recurring or one-off subscription ledger entry.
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

// SubInput is the decoded request payload for creating or updating a subscription.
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

// PaymentBreakdownItem aggregates active recurring monthly spend by payment method / card.
type PaymentBreakdownItem struct {
	PaymentMethod       string  `json:"payment_method"`
	Count               int     `json:"count"`
	AutoRenewCount      int     `json:"auto_renew_count"`
	MonthlyUSD          float64 `json:"monthly_usd"`
	AutoRenewMonthlyUSD float64 `json:"auto_renew_monthly_usd"`
	MonthlyCNYEst       float64 `json:"monthly_cny_est"`
}

// SubSummary aggregates subscription counts and recurring spend estimates.
type SubSummary struct {
	Count               int                    `json:"count"`
	ActiveCount         int                    `json:"active_count"`
	AutoRenewCount      int                    `json:"auto_renew_count"`
	ExpiringCount       int                    `json:"expiring_count"`
	InactiveCount       int                    `json:"inactive_count"`
	FreeCount           int                    `json:"free_count"`
	PaidCount           int                    `json:"paid_count"`
	AutoRenewMonthlyUSD float64                `json:"auto_renew_monthly_usd"`
	AutoRenewCNYEst     float64                `json:"auto_renew_cny_est"`
	MonthlyUSD          float64                `json:"monthly_usd"`
	YearlyUSD           float64                `json:"yearly_usd"`
	MonthlyCNYEst       float64                `json:"monthly_cny_est"`
	USDToCNY            float64                `json:"usd_to_cny"`
	FXUpdatedAt         string                 `json:"fx_updated_at,omitempty"`
	PaymentBreakdown    []PaymentBreakdownItem `json:"payment_breakdown"`
	AuthRequired        bool                   `json:"auth_required"`
}

// BalanceSnapshot represents a single daily historical point for a wallet/account.
type BalanceSnapshot struct {
	Date       string   `json:"date"`
	Balance    *float64 `json:"balance"`
	Currency   string   `json:"currency"`
	BalanceUSD *float64 `json:"balance_usd"`
}

// FXTable holds dynamic FX conversion multipliers (1 unit of currency -> USD).
type FXTable struct {
	ToUSD     map[string]float64
	USDToCNY  float64
	UpdatedAt string
}

// DefaultFXTable returns the fallback static FX table when live DB rates are unavailable.
func DefaultFXTable() FXTable {
	m := make(map[string]float64, len(FxToUSD))
	for k, v := range FxToUSD {
		m[k] = v
	}
	return FXTable{ToUSD: m, USDToCNY: USDToCNYRate}
}

// AccountBalance represents a prepaid wallet or non-fiat compute-unit balance snapshot.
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
	LowThreshold    *float64 `json:"low_threshold"`
	IsLow           bool     `json:"is_low"`
	ExpiresNote     string   `json:"expires_note"`
	Source          string   `json:"source"`
	Status          string   `json:"status"`
	Detail          string   `json:"detail"`
	ConsoleURL      string   `json:"console_url"`
	CheckedAt       string   `json:"checked_at"`
	UpdatedAt       string   `json:"updated_at"`
}

// BalanceInput is the decoded request payload for creating or updating an account balance.
type BalanceInput struct {
	Provider        string    `json:"provider"`
	DisplayName     string    `json:"display_name"`
	Category        string    `json:"category"`
	Balance         FlexFloat `json:"balance"`
	Currency        string    `json:"currency"`
	GrantedBalance  FlexFloat `json:"granted_balance"`
	ToppedUpBalance FlexFloat `json:"topped_up_balance"`
	PendingCharges  FlexFloat `json:"pending_charges"`
	LowThreshold    FlexFloat `json:"low_threshold"`
	ExpiresNote     string    `json:"expires_note"`
	Source          string    `json:"source"`
	Status          string    `json:"status"`
	Detail          string    `json:"detail"`
	ConsoleURL      string    `json:"console_url"`
	CheckedAt       string    `json:"checked_at"`
}

// BalanceSummary aggregates prepaid balance counts and fiat-only totals.
type BalanceSummary struct {
	Count         int     `json:"count"`
	APICount      int     `json:"api_count"`
	ManualCount   int     `json:"manual_count"`
	LowCount      int     `json:"low_count"`
	TotalUSD      float64 `json:"total_usd"`
	TotalCNYEst   float64 `json:"total_cny_est"`
	USDToCNY      float64 `json:"usd_to_cny"`
	FXUpdatedAt   string  `json:"fx_updated_at,omitempty"`
	LastCheckedAt string  `json:"last_checked_at"`
	AuthRequired  bool    `json:"auth_required"`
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

// NormalizeCurrency standardizes currency/unit labels (e.g. RMB -> CNY, empty -> USD).
func NormalizeCurrency(cur string) string {
	c := strings.ToUpper(strings.TrimSpace(cur))
	if c == "" {
		return "USD"
	}
	if c == "RMB" {
		return "CNY"
	}
	return c
}

// NormalizeCategory validates subscription category with a fallback.
func NormalizeCategory(cat, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(cat))
	if c == "" {
		return fallback
	}
	if allowedCategories[c] {
		return c
	}
	return "other"
}

// NormalizeBalanceCategory validates account balance category with a fallback.
func NormalizeBalanceCategory(cat, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(cat))
	if c == "" {
		return fallback
	}
	if allowedBalanceCategories[c] {
		return c
	}
	return "other"
}

// ToMonthlyUSD converts a recurring subscription price into monthly USD using default FX rates.
func ToMonthlyUSD(price float64, currency, cycle string) float64 {
	return ToMonthlyUSDWithFX(price, currency, cycle, DefaultFXTable())
}

// ToMonthlyUSDWithFX converts a recurring subscription price into monthly USD using a supplied FXTable.
func ToMonthlyUSDWithFX(price float64, currency, cycle string, fx FXTable) float64 {
	rates := fx.ToUSD
	if len(rates) == 0 {
		rates = FxToUSD
	}
	rate, ok := rates[NormalizeCurrency(currency)]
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

// ComputeBalanceUSD converts ONLY recognized fiat currencies in FxToUSD to USD.
// Non-fiat resource units (e.g., "CU") strictly return nil so they are never
// summed into fiat USD totals.
func ComputeBalanceUSD(balance *float64, currency string) *float64 {
	return ComputeBalanceUSDWithFX(balance, currency, DefaultFXTable())
}

// ComputeBalanceUSDWithFX converts ONLY recognized fiat currencies in fx to USD.
func ComputeBalanceUSDWithFX(balance *float64, currency string, fx FXTable) *float64 {
	if balance == nil {
		return nil
	}
	rates := fx.ToUSD
	if len(rates) == 0 {
		rates = FxToUSD
	}
	rate, ok := rates[NormalizeCurrency(currency)]
	if !ok {
		return nil
	}
	v := (*balance) * rate
	return &v
}

// TodayCSTAsUTC returns the current calendar date in CST (UTC+8) anchored at 00:00 UTC.
func TodayCSTAsUTC() time.Time {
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

// ComputeEffectiveDueDate resolves the effective next due date, rolling forward
// auto_renew items that define a billing_day when next_due_date is missing or in the past.
func ComputeEffectiveDueDate(status string, billingDay *int, nextDueDate *string, today time.Time) *string {
	if status == "inactive" {
		return nil
	}
	if status == "auto_renew" && billingDay != nil && *billingDay >= 1 && *billingDay <= 31 {
		needsRoll := false
		if nextDueDate == nil || strings.TrimSpace(*nextDueDate) == "" {
			needsRoll = true
		} else {
			parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*nextDueDate))
			if err != nil || parsed.Before(today) {
				needsRoll = true
			}
		}
		if needsRoll {
			rolled := nextBillingOccurrence(today, *billingDay).Format("2006-01-02")
			return &rolled
		}
		v := strings.TrimSpace(*nextDueDate)
		return &v
	}
	if nextDueDate != nil && strings.TrimSpace(*nextDueDate) != "" {
		v := strings.TrimSpace(*nextDueDate)
		return &v
	}
	return nil
}

// ComputeDaysLeft calculates whole days from today until due ("YYYY-MM-DD").
func ComputeDaysLeft(due *string, today time.Time) *int {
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

// EnrichSubscription normalizes status/currency and populates effective due date,
// days left, and normalized monthly USD spend using default FX rates.
func EnrichSubscription(s *Subscription, today time.Time) {
	EnrichSubscriptionWithFX(s, today, DefaultFXTable())
}

// EnrichSubscriptionWithFX normalizes status/currency and populates effective due date,
// days left, and normalized monthly USD spend using dynamic FX rates.
func EnrichSubscriptionWithFX(s *Subscription, today time.Time, fx FXTable) {
	s.Currency = NormalizeCurrency(s.Currency)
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

	eff := ComputeEffectiveDueDate(s.Status, s.BillingDay, s.NextDueDate, today)
	if eff != nil {
		nextCopy := *eff
		effCopy := *eff
		s.NextDueDate = &nextCopy
		s.EffectiveDueDate = &effCopy
	} else {
		s.NextDueDate = nil
		s.EffectiveDueDate = nil
	}

	s.DaysLeft = ComputeDaysLeft(s.EffectiveDueDate, today)
	s.MonthlyUSD = ToMonthlyUSDWithFX(s.Price, s.Currency, s.Cycle, fx)
}

// SanitizeSubInput validates and normalizes incoming subscription write payloads.
func SanitizeSubInput(in *SubInput) (float64, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 120 {
		return 0, errors.New("名称不能为空且不超过 120 字")
	}
	in.Category = NormalizeCategory(in.Category, "other")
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

	in.Currency = NormalizeCurrency(in.Currency)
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

// SlugifyProvider generates a URL-safe unique provider slug from a display name.
func SlugifyProvider(displayName string) string {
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

// SanitizeBalanceInput validates and normalizes incoming account balance write payloads.
func SanitizeBalanceInput(in *BalanceInput, requireProviderOrGenerate bool) (*time.Time, error) {
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.DisplayName == "" || len([]rune(in.DisplayName)) > 120 {
		return nil, errors.New("平台显示名称不能为空且不超过 120 字")
	}

	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	if in.Provider == "" && requireProviderOrGenerate {
		in.Provider = SlugifyProvider(in.DisplayName)
	}
	if len(in.Provider) > 80 {
		return nil, errors.New("provider 标识不能超过 80 字符")
	}

	in.Category = NormalizeBalanceCategory(in.Category, "ai")

	// Accepts fiat currencies (USD, CNY/RMB->CNY, EUR, GBP, JPY, HKD) AND non-fiat units like "CU".
	in.Currency = NormalizeCurrency(in.Currency)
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
	in.ExpiresNote = strings.TrimSpace(in.ExpiresNote)
	if len([]rune(in.ExpiresNote)) > 120 {
		return nil, errors.New("过期备忘不能超过 120 字")
	}
	if in.LowThreshold.Val != nil && *in.LowThreshold.Val < 0 {
		return nil, errors.New("低余额预警线不能为负数")
	}

	checkedAt, err := parseOptionalTimestamp(in.CheckedAt)
	if err != nil {
		return nil, err
	}
	return checkedAt, nil
}
