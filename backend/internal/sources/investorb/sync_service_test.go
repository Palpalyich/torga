package investrb

import (
	"context"
	"errors"
	"strings"
	"testing"

	"torga/backend/internal/syncer"
)

func TestLoadAllSupportItemsRetainsMultipleCategoriesAndUnfilteredMeasures(t *testing.T) {
	var result syncer.Result
	items, err := loadAllSupportItems(t.Context(), func(_ context.Context, code string) ([]Opportunity, error) {
		switch code {
		case "":
			return []Opportunity{{ExternalID: "both"}, {ExternalID: "unclassified"}}, nil
		case "692", "694":
			return []Opportunity{{ExternalID: "both"}}, nil
		default:
			return nil, nil
		}
	}, &result)
	if err != nil || len(items) != 2 || result.Skipped != 2 {
		t.Fatalf("items=%+v result=%+v err=%v", items, result, err)
	}
	if items[0].SupportType != "692" || strings.Join(items[0].SupportTypes, ",") != "692,694" ||
		items[1].SupportType != "" {
		t.Fatalf("unexpected categories: %+v", items)
	}
}

func TestImportCatalogFetchesDetailsAndContinuesAfterErrors(t *testing.T) {
	const endpoint = "https://example.test/support/"
	const okDetails = `<h1>Program</h1><p id="sf-support-measures-ADRESAT">Предприниматели на территории Республики Башкортостан</p>`
	var result syncer.Result
	var saved []Opportunity
	unavailable := errors.New("unavailable")
	err := importCatalog(t.Context(), endpoint, func(_ context.Context, addr string) (string, error) {
		switch {
		case addr == endpoint:
			return `<div id="support_measures_business">
			<a href="measures/1/"><h3>One</h3></a><a href="measures/2/"><h3>Two</h3></a>
			</div>`, nil
		case strings.Contains(addr, "TYPE_SUPPORT=694"), strings.Contains(addr, "measures/2/"):
			return "", unavailable
		case strings.Contains(addr, "TYPE_SUPPORT=692"):
			return `<div id="support_measures_business"><a href="measures/1/"><h3>One</h3></a></div>`, nil
		case strings.Contains(addr, "TYPE_SUPPORT="):
			return `<div id="support_measures_business"></div>`, nil
		case addr == endpoint+"measures/1/":
			return okDetails, nil
		default:
			t.Fatalf("unexpected URL %s", addr)
			return "", nil
		}
	}, &result, func(item Opportunity) error {
		saved = append(saved, item)
		return nil
	})
	if !errors.Is(err, unavailable) || result.Errors != 2 || len(saved) != 1 {
		t.Fatalf("saved=%+v result=%+v err=%v", saved, result, err)
	}
	item := saved[0]
	if !item.PartialCatalog || item.SupportType != "692" || item.Details.Territory != "Республика Башкортостан" {
		t.Fatalf("unexpected mapped item: %+v", item)
	}
}
