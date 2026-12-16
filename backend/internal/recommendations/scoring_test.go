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

func TestNKORestrictionWithSparseProfile(t *testing.T) {
	now := time.Now()
	offer := Offer{
		Kind: "property", Status: "open", Region: "02",
		IntendedUse: "уставная деятельность социально ориентированной некоммерческой организации",
	}
	if match := Evaluate(Profile{LegalForm: "ip", Region: "02"}, offer, now); match.Eligibility != "ineligible" {
		t.Fatalf("commercial profile: %+v", match)
	}
	if match := Evaluate(Profile{Region: "02"}, offer, now); match.Eligibility != "needs_review" {
		t.Fatalf("missing legal form: %+v", match)
	}
}

func TestBudgetWithVATExcludedRequiresReview(t *testing.T) {
	offer := Offer{Kind: "property", Status: "open", Transaction: "rent", Currency: "RUB", VATStatus: "excluded", MonthlyPrice: f(9000)}
	match := Evaluate(Profile{MonthlyBudget: f(10000)}, offer, time.Now())
	if match.Eligibility != "needs_review" || match.Score != nil {
		t.Fatalf("pre-tax price has unverified fit: %+v", match)
	}
}

func TestSupportMatchesGoalIndustryStageAndRegion(t *testing.T) {
	p := Profile{
		LegalForm: "ip", Industry: "agriculture", Stage: "starting",
		Region: "02", Goals: []string{"financial_support"},
	}
	o := Offer{
		Kind: "support", Status: "open", Region: "02",
		SupportType: "grant", Category: "grant",
		Recipients: "ИП и субъекты малого предпринимательства",
		Industries: []string{"agriculture"}, BusinessStages: []string{"starting", "operating"},
	}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "eligible" || m.Score == nil || *m.Score != 100 || m.Coverage != 100 {
		t.Fatalf("expected full support match, got %+v", m)
	}
}

func TestSupportWrongIndustryIsUnknownUnlessExplicitlyRestricted(t *testing.T) {
	p := Profile{LegalForm: "ip", Industry: "trade_services", Goals: []string{"financial_support"}}
	o := Offer{
		Kind: "support", Status: "open", SupportType: "grant", Category: "grant",
		Recipients: "ИП и организации", Industries: []string{"agriculture"},
	}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "needs_review" {
		t.Fatalf("unverified industry should require review, got %+v", m)
	}
}

func TestSupportWrongRegionIsNotRecommended(t *testing.T) {
	p := Profile{LegalForm: "ip", Region: "02", Goals: []string{"financial_support"}}
	o := Offer{Kind: "support", Status: "open", Region: "16", SupportType: "grant", Recipients: "ИП"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "ineligible" {
		t.Fatalf("wrong region should be excluded, got %+v", m)
	}
}

func TestPropertyGoalFiltersWrongKind(t *testing.T) {
	p := Profile{Goals: []string{"financial_support"}, City: "Уфа"}
	o := Offer{Kind: "property", Status: "open", City: "Уфа", Region: "02"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "ineligible" {
		t.Fatalf("property should not match a support-only goal, got %+v", m)
	}
}

func TestPublishedOfferNeedsStatusReview(t *testing.T) {
	p := Profile{City: "Уфа"}
	o := Offer{Kind: "property", Status: "published", City: "Уфа"}
	m := Evaluate(p, o, time.Now())
	if m.Eligibility != "needs_review" {
		t.Fatalf("published is not equivalent to open: %+v", m)
	}
}

func TestUnknownFieldsDoNotIncreaseScore(t *testing.T) {
	p := Profile{LegalForm: "ip", Industry: "agriculture", Stage: "starting", Region: "02", Goals: []string{"financial_support"}}
	o := Offer{Kind: "support", Status: "open", Region: "02", SupportType: "grant", Category: "grant", Recipients: "ИП"}
	m := Evaluate(p, o, time.Now())
	if m.Score == nil || *m.Score != 60 || m.Coverage != 60 || m.Eligibility != "needs_review" {
		t.Fatalf("unknown industry and stage must not count as matches: %+v", m)
	}
}

func TestMonthlyRentConvertsAnnualPriceOnly(t *testing.T) {
	monthly := MonthlyRent(f(120000), "year")
	if monthly == nil || *monthly != 10000 {
		t.Fatalf("expected 10000 monthly, got %v", monthly)
	}
	monthly = MonthlyRent(f(30000), "month")
	if monthly == nil || *monthly != 30000 {
		t.Fatalf("expected unchanged monthly amount, got %v", monthly)
	}
	if MonthlyRent(f(120000), "unknown") != nil || MonthlyRent(nil, "year") != nil {
		t.Fatal("unknown periods and missing prices must remain unknown")
	}
}

func TestZeroPriceIsNotAssumedFree(t *testing.T) {
	p := Profile{MonthlyBudget: f(40000)}
	m := Evaluate(p, Offer{Kind: "property", Status: "open", Transaction: "rent", MonthlyPrice: f(0), VATStatus: "known"}, time.Now())
	if m.Eligibility != "needs_review" || m.Score != nil || m.Coverage != 0 {
		t.Fatalf("zero price must remain unknown, got %+v", m)
	}
}

func TestRecipientMatchingDoesNotTreatIPInsideAnotherWordAsIP(t *testing.T) {
	state, _ := recipientState("ip", "Тип получателя и иные условия программы")
	if state != "unknown" {
		t.Fatalf("substring inside another word must not match ИП, got %s", state)
	}
}

func TestExclusiveForms(t *testing.T) {
	for _, c := range []struct{ r, f, want string }{
		{"только некоммерческие организации", "company", "ineligible"},
		{"только некоммерческие организации", "ip", "ineligible"},
		{"только некоммерческие организации", "nko", "eligible"},
		{"только социально ориентированные НКО", "nko", "needs_review"},
		{"только юридические лица", "ip", "ineligible"},
		{"только юридические лица", "company", "eligible"},
		{"только юридические лица", "nko", "eligible"},
		{"только ИП", "nko", "ineligible"},
		{"только НКО", "self_employed", "ineligible"},
		{"только ИП", "self_employed", "needs_review"},
		{"только НКО", "individual", "ineligible"},
		{"только НКО", "", "needs_review"},
		{"только для некоммерческих организаций региона", "company", "needs_review"},
	} {
		m := Evaluate(Profile{LegalForm: c.f, Region: "02"}, Offer{Kind: "support", Region: "02", Status: "open", Recipients: c.r}, time.Now())
		if m.Eligibility != c.want {
			t.Errorf("%+v got %s", c, m.Eligibility)
		}
	}
}
