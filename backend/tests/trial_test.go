//go:build integration

package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"torga/backend/internal/recommendations"
	"torga/backend/internal/sources"
	investrb "torga/backend/internal/sources/investorb"
	"torga/backend/internal/sources/torgi"
	"torga/backend/internal/syncer"
	"torga/backend/internal/testdb"
)

func TestTrialLimits(t *testing.T) {
	for _, code := range []string{"torgi", "investrb"} {
		t.Run(code, func(t *testing.T) {
			db := testdb.Open(t, "../migrations")
			var n atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n.Add(1)
				if code == "torgi" {
					fmt.Fprint(w, `{"number":0,"last":true,"content":[{"id":"a","lotName":"Тест A","subjectRFCode":"2","address":"г. Уфа, тест","lotStatus":"PUBLISHED"},{"id":"b","lotName":"Тест B","subjectRFCode":"2"}]}`)
				} else if r.URL.Path == "/support/" {
					fmt.Fprint(w, `<div id="support_measures_business"><a href="measures/1/"><h3>A</h3></a><a href="measures/2/"><h3>B</h3></a></div>`)
				} else {
					fmt.Fprint(w, `<h1>Тест</h1><div id="sf-support-measures-ADRESAT">Только НКО</div>`)
				}
			}))
			defer server.Close()
			if _, _, err := sources.WithTrial(t.Context(), server.Client(), server.URL, 21, 2); err == nil {
				t.Fatal("excess record limit")
			}
			ctx, c, err := sources.WithTrial(t.Context(), server.Client(), server.URL, 1, 2)
			if err != nil {
				t.Fatal(err)
			}
			importer := torgi.Import(db, c, server.URL, 2)
			if code == "investrb" {
				importer = investrb.Import(db, c, server.URL+"/support/")
			}
			result, err := syncer.Run(ctx, db, code, "test", importer)
			if err == nil || result.Inserted != 1 || result.Status != "partial" {
				t.Fatalf("expected partial: %+v %v", result, err)
			}
			t.Logf("rows=%d requests=%d status=%s", result.Inserted, n.Load(), result.Status)
			if code == "torgi" {
				var addr string
				if err := db.QueryRow(ctx, "select address from property_details").Scan(&addr); err != nil || addr != "г. Уфа, тест" {
					t.Fatalf("address %q %v", addr, err)
				}
			}
			for i := 0; i < 3; i++ {
				res, e := c.Get(server.URL)
				if e == nil {
					res.Body.Close()
				}
			}
			if n.Load() != 2 {
				t.Fatalf("request count %d", n.Load())
			}
		})
	}
}
func TestRecipientAudit(t *testing.T) {
	for _, r := range []string{"только НКО", "только некоммерческие организации", "только ИП", "только юридические лица", "только социально ориентированные НКО"} {
		for _, form := range []string{"ip", "company", "nko"} {
			m := recommendations.Evaluate(recommendations.Profile{LegalForm: form}, recommendations.Offer{Kind: "support", Status: "open", Recipients: r}, time.Now())
			t.Logf("%s / %s -> %s", r, form, m.Eligibility)
		}
	}
}
