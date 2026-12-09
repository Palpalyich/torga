package recommendations

import (
	"testing"
	"time"
)

func f(v float64) *float64 { return &v }
func TestAnnualRentMonthlyBudgetAndArea(t *testing.T) {
	p := Profile{City: "Уфа", Transaction: "rent", MonthlyBudget: f(10000), AreaMin: f(8), AreaMax: f(30)}
	o := Offer{Kind: "property", Status: "open", City: "Уфа", Transaction: "rent", MonthlyPrice: f(10000), Area: f(22.5), VATStatus: "known"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "eligible" || m.Score == nil || *m.Score != 100 {
		t.Fatalf("unexpected match: %+v", m)
	}
}
func TestExpiredOfferIsIneligible(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	m := Evaluate(Profile{}, Offer{Kind: "property", Status: "open", Deadline: &past}, time.Now())
	if m.Eligibility != "ineligible" {
		t.Fatalf("got %s", m.Eligibility)
	}
}
func TestUnknownPriceIsNotFree(t *testing.T) {
	p := Profile{MonthlyBudget: f(40000)}
	m := Evaluate(p, Offer{Kind: "property", Status: "open"}, time.Now())
	if m.Score != nil || m.Eligibility != "needs_review" {
		t.Fatalf("unexpected match: %+v", m)
	}
}
func TestNKORestrictionDoesNotMatchIP(t *testing.T) {
	p := Profile{LegalForm: "ip"}
	o := Offer{Kind: "support", Status: "open", Recipients: "только социально ориентированные НКО"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "ineligible" {
		t.Fatalf("IP must be excluded from an NKO-only program: %+v", m)
	}
}

func TestCommercialIPExcludedFromNKOOnlyPremises(t *testing.T) {
	p := Profile{LegalForm: "ip", Industry: "trade_services", City: "Уфа", Transaction: "rent", MonthlyBudget: f(40000), AreaMin: f(8), AreaMax: f(30)}
	o := Offer{Kind: "property", Status: "open", City: "Уфа", Transaction: "rent", IntendedUse: "Для уставной деятельности социально ориентированной НКО", MonthlyPrice: f(9245.25), Area: f(22.5), VATStatus: "unknown"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "ineligible" {
		t.Fatalf("expected ineligible, got %+v", m)
	}
}
