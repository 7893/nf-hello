package model

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestFlexIntAndFlexFloat(t *testing.T) {
	var payload struct {
		A FlexInt   `json:"a"`
		B FlexInt   `json:"b"`
		C FlexInt   `json:"c"`
		D FlexInt   `json:"d"`
		X FlexFloat `json:"x"`
		Y FlexFloat `json:"y"`
		Z FlexFloat `json:"z"`
	}
	raw := `{"a":15,"b":"28","c":"","d":null,"x":19.99,"y":"42.5","z":""}`
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if payload.A.Val == nil || *payload.A.Val != 15 {
		t.Fatalf("expected a=15, got %v", payload.A.Val)
	}
	if payload.B.Val == nil || *payload.B.Val != 28 {
		t.Fatalf("expected b=28, got %v", payload.B.Val)
	}
	if payload.C.Val != nil || payload.D.Val != nil {
		t.Fatalf("expected c,d=nil, got %v, %v", payload.C.Val, payload.D.Val)
	}
	if payload.X.Val == nil || math.Abs(*payload.X.Val-19.99) > 1e-9 {
		t.Fatalf("expected x=19.99, got %v", payload.X.Val)
	}
	if payload.Y.Val == nil || math.Abs(*payload.Y.Val-42.5) > 1e-9 {
		t.Fatalf("expected y=42.5, got %v", payload.Y.Val)
	}
	if payload.Z.Val != nil {
		t.Fatalf("expected z=nil, got %v", payload.Z.Val)
	}
}

func TestComputeBalanceUSDExcludesNonFiatCU(t *testing.T) {
	cu := 250.0
	if usd := ComputeBalanceUSD(&cu, "CU"); usd != nil {
		t.Fatalf("expected nil USD for CU, got %v", *usd)
	}
	if usd := ComputeBalanceUSD(&cu, "credits"); usd != nil {
		t.Fatalf("expected nil USD for credits, got %v", *usd)
	}

	cny := 72.5
	usd := ComputeBalanceUSD(&cny, "RMB")
	if usd == nil || math.Abs(*usd-10.0) > 1e-9 {
		t.Fatalf("expected 10.0 USD for 72.5 RMB, got %v", usd)
	}

	if usd := ComputeBalanceUSD(nil, "USD"); usd != nil {
		t.Fatalf("expected nil for nil balance, got %v", *usd)
	}
}

func TestEnrichSubscriptionBillingDayRollForward(t *testing.T) {
	today := time.Date(2026, time.February, 20, 0, 0, 0, 0, time.UTC)
	day31 := 31
	past := "2026-01-31"
	sub := Subscription{
		Status:      "auto_renew",
		Price:       20,
		Currency:    "USD",
		Cycle:       "monthly",
		BillingDay:  &day31,
		NextDueDate: &past,
	}
	EnrichSubscription(&sub, today)
	if sub.EffectiveDueDate == nil || *sub.EffectiveDueDate != "2026-02-28" {
		t.Fatalf("expected clamped roll-forward to 2026-02-28, got %v", sub.EffectiveDueDate)
	}
	if sub.DaysLeft == nil || *sub.DaysLeft != 8 {
		t.Fatalf("expected 8 days left, got %v", sub.DaysLeft)
	}
	if math.Abs(sub.MonthlyUSD-20.0) > 1e-9 {
		t.Fatalf("expected monthly USD 20, got %v", sub.MonthlyUSD)
	}

	inactive := Subscription{
		Status:      "inactive",
		Price:       50,
		Currency:    "USD",
		Cycle:       "monthly",
		NextDueDate: &past,
	}
	EnrichSubscription(&inactive, today)
	if inactive.EffectiveDueDate != nil || inactive.DaysLeft != nil || inactive.MonthlyUSD != 0 {
		t.Fatalf("expected inactive subscription to clear effective due date, days left, and monthly USD")
	}
}

func TestStylesCatalogAndNormalization(t *testing.T) {
	if len(StylesCatalog) != 11 {
		t.Fatalf("expected 11 styles, got %d", len(StylesCatalog))
	}
	if id, ok := NormalizeStyleID("1"); !ok || id != "01" {
		t.Fatalf("expected '1' -> '01', got %q (%v)", id, ok)
	}
	if id, ok := NormalizeStyleID("11"); !ok || id != "11" {
		t.Fatalf("expected '11' -> '11', got %q (%v)", id, ok)
	}
	if _, ok := NormalizeStyleID("12"); ok {
		t.Fatalf("expected '12' to be rejected")
	}
}
