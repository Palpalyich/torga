//go:build integration

package tests

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"torga/backend/internal/database"
	investrb "torga/backend/internal/sources/investorb"
	"torga/backend/internal/sources/torgi"
	"torga/backend/internal/syncer"
	"torga/backend/internal/testdb"
)

func TestSyncLocksTheSourceAndFinishesCancelledRun(t *testing.T) {
	db := testdb.Open(t, "../migrations")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	type outcome struct {
		result syncer.Result
		err    error
	}
	finished := make(chan outcome, 1)
	go func() {
		result, err := syncer.Run(ctx, db, "torgi", "test", func(ctx context.Context, _ int16, _ *syncer.Result) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})
		finished <- outcome{result, err}
	}()
	select {
	case <-started:
	case out := <-finished:
		t.Fatalf("first run stopped before callback: %v", out.err)
	case <-time.After(5 * time.Second):
		t.Fatal("first run did not start")
	}
	callbackInvoked := false
	_, err := syncer.Run(t.Context(), db, "torgi", "test", func(context.Context, int16, *syncer.Result) error {
		callbackInvoked = true
		return nil
	})
	if err == nil || callbackInvoked {
		t.Fatal("second run acquired the same source lock")
	}
	cancel()
	select {
	case out := <-finished:
		if !errors.Is(out.err, context.Canceled) || out.result.Status != "failed" || out.result.Errors != 1 {
			t.Fatalf("result=%+v err=%v", out.result, out.err)
		}
		var status string
		if err := db.QueryRow(t.Context(), "SELECT status FROM sync_runs WHERE id=$1", out.result.ID).Scan(&status); err != nil || status != "failed" {
			t.Fatalf("recorded status=%q err=%v", status, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled run did not finish")
	}
}

func TestTorgiImportUpdatesWithoutDuplicatesAndReportsPartial(t *testing.T) {
	db := testdb.Open(t, "../migrations")
	var pass atomic.Int32
	var requests atomic.Int32
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("dynSubjRF") != "3" || r.URL.Query().Get("size") != "10" {
			t.Error("unexpected search query")
		}
		switch r.URL.Query().Get("page") {
		case "0":
			if requests.Add(1) == 1 {
				http.Error(w, "temporary", http.StatusServiceUnavailable)
				return
			}
			fmt.Fprintf(w, `{"number":0,"totalPages":2,"content":[
			    {"id":"fixture_1","lotName":"Лот %d","subjectRFCode":"2","lotStatus":"APPLICATIONS_SUBMISSION",
			     "category":{"code":"11"},"typeTransaction":"rent","currencyCode":"643","priceMinExact":120000,
			     "attributes":[{"code":"DA_priceMinFor_1_EA(147)","value":{"name":"Арендный платеж за год"}},
			                   {"code":"DA_termsConditionsPayment_3_EA(147)","value":{"name":"Ежемесячный платеж"}}],
			     "characteristics":[{"code":"totalAreaRealty","unit":{"code":"081"},"characteristicValue":"24.5"}],
			     "lotImages":["opaque-id","https://torgi.gov.ru/sample-image.jpg"],"newUpstreamField":{"keep":true}},
			    {"id":"bad"}]}`, pass.Load())
		case "1":
			fmt.Fprint(w, `{"number":1,"totalPages":2,"last":true,"content":[
			    {"id":"fixture_2","lotName":"Лот с неизвестным периодом","subjectRFCode":"2","category":{"code":"301"},
			     "typeTransaction":"rent","priceMinExact":2200,
			     "attributes":[{"code":"DA_termsConditionsPayment_3_EA(147)","value":{"name":"Ежемесячный платеж"}}]}]}`)
		default:
			t.Error("unexpected page")
			http.NotFound(w, r)
		}
	}))
	defer source.Close()

	run := func() syncer.Result {
		t.Helper()
		result, err := syncer.Run(t.Context(), db, "torgi", "test", torgi.Import(db, source.Client(), source.URL, 5))
		if err == nil || result.Status != "partial" || result.Errors != 1 {
			t.Fatalf("result=%+v error=%v", result, err)
		}
		return result
	}
	first := run()
	if first.Inserted != 2 || first.Updated != 0 || requests.Load() != 2 {
		t.Fatalf("first run %+v, requests=%d", first, requests.Load())
	}
	var id string
	if err := db.QueryRow(t.Context(), "SELECT id::text FROM opportunities WHERE external_id='fixture_1'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	pass.Store(2)
	second := run()
	if second.Inserted != 0 || second.Updated != 2 {
		t.Fatalf("repeated run %+v", second)
	}

	var title, category, monthly, area, frequency string
	var images []string
	var originalField bool
	if err := db.QueryRow(t.Context(), `SELECT title,code,monthly_price::text,area_m2::text,payment_frequency,images,
		(raw_data#>>'{newUpstreamField,keep}')::bool FROM opportunities
		JOIN categories ON categories.id=category_id JOIN property_details d ON d.opportunity_id=opportunities.id
		WHERE opportunities.id=$1`, id).Scan(&title, &category, &monthly, &area, &frequency, &images, &originalField); err != nil {
		t.Fatal(err)
	}
	if title != "Лот 2" || category != "nonresidential" || monthly != "10000.00" || area != "24.50" ||
		frequency != "Ежемесячный платеж" || len(images) != 1 || !originalField {
		t.Fatalf("incorrectly imported row %q %q %s %s %q %v %v", title, category, monthly, area, frequency, images, originalField)
	}
	var count, errors int
	var unknown *string
	if err := db.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM opportunities),
		(SELECT error_count FROM sync_runs WHERE id=$1), d.monthly_price::text
		FROM property_details d JOIN opportunities o ON o.id=d.opportunity_id WHERE o.external_id='fixture_2'`, second.ID).Scan(&count, &errors, &unknown); err != nil {
		t.Fatal(err)
	}
	if count != 2 || errors != 1 || unknown != nil {
		t.Fatalf("count=%d error_count=%d unknown_monthly=%v", count, errors, unknown)
	}
}

func TestInvestRBImportPreservesMembershipAcrossPartialRuns(t *testing.T) {
	db := testdb.Open(t, "../migrations")
	var failure atomic.Bool
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/support/measures/10/":
			fmt.Fprint(w, `<h1>Программа</h1>
				   <div id="sf-support-measures-ADRESAT">Предприниматели на территории Республики Башкортостан</div>
				   <div id="sf-support-measures-TREBOVANIYA_K_SOSTAVU_ZAYAVKI"><p>Заявление</p></div>
				   <div class="p-4 bg-white"><h3>Демонстрационный оператор</h3>
				   <div title="Email"><h3><a href="mailto:operator@example.test">operator@example.test</a></h3></div></div>`)
		case r.URL.Path == "/support/":
			filter := r.URL.Query().Get("TYPE_SUPPORT")
			if failure.Load() && filter == "692" {
				http.NotFound(w, r)
				return
			}
			switch filter {
			case "", "692", "694":
				fmt.Fprint(w, `<div id="support_measures_business"><a href="measures/10/"><h3>Программа</h3>
					<span title="Туризм"></span></a></div>`)
			default:
				fmt.Fprint(w, `<div id="support_measures_business"></div>`)
			}
		default:
			t.Error("unexpected request")
			http.NotFound(w, r)
		}
	}))
	defer source.Close()
	run := func() (syncer.Result, error) {
		return syncer.Run(t.Context(), db, "investrb", "test", investrb.Import(db, source.Client(), source.URL+"/support/"))
	}
	first, err := run()
	if err != nil || first.Inserted != 1 || first.Status != "success" {
		t.Fatalf("first=%+v err=%v", first, err)
	}
	failure.Store(true)
	second, err := run()
	if err == nil || second.Updated != 1 || second.Status != "partial" || second.Errors != 1 {
		t.Fatalf("second=%+v err=%v", second, err)
	}
	var primary, status, region, docs, operator, email string
	var categories, industries []string
	var amount *string
	if err := db.QueryRow(t.Context(), `SELECT c.code,o.status,o.region_code,d.documents,d.operator,d.contacts->>'email',
		d.category_codes,d.industries,d.amount_max::text FROM opportunities o JOIN categories c ON c.id=o.category_id
		JOIN support_details d ON d.opportunity_id=o.id`).Scan(&primary, &status, &region, &docs, &operator, &email, &categories, &industries, &amount); err != nil {
		t.Fatal(err)
	}
	if primary != "grant" || status != "unknown" || region != "02" || docs != "Заявление" || operator != "Демонстрационный оператор" ||
		email != "operator@example.test" || fmt.Sprint(categories) != "[grant tax_benefit]" ||
		fmt.Sprint(industries) != "[Туризм]" || amount != nil {
		t.Fatalf("invalid support fields %q %q %q %q %q %q %v %v %v", primary, status, region, docs, operator, email, categories, industries, amount)
	}
}

func TestMigrationsUpgradeLegacyDataInPlace(t *testing.T) {
	stage := t.TempDir()
	copyMigration := func(name string) {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("../migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	copyMigration("000001_init.up.sql")
	copyMigration("000002_support_business_stages.up.sql")
	db := testdb.Open(t, stage)
	_, err := db.Exec(t.Context(), `
		WITH u AS (INSERT INTO users(email,password_hash) VALUES('legacy@example.test','test') RETURNING id),
		o AS (INSERT INTO opportunities (source_id,category_id,kind,external_id,title,status,source_url,raw_data)
		      SELECT s.id,c.id,'support','legacy','Старая мера','unknown','https://example.test','{"support_type":"692"}'
		      FROM sources s,categories c WHERE s.code='investrb' AND c.code='other_property' RETURNING id)
		INSERT INTO favorites(user_id,opportunity_id) SELECT u.id,o.id FROM u,o`)
	if err != nil {
		t.Fatal(err)
	}
	copyMigration("000003_catalog_codes.up.sql")
	for i := 0; i < 2; i++ {
		if err := database.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
	}
	var category string
	if err := db.QueryRow(t.Context(), `SELECT c.code FROM favorites f JOIN users u ON u.id=f.user_id
		JOIN opportunities o ON o.id=f.opportunity_id JOIN categories c ON c.id=o.category_id
		WHERE u.email='legacy@example.test'`).Scan(&category); err != nil || category != "grant" {
		t.Fatalf("legacy data category=%q error=%v", category, err)
	}
	_, err = db.Exec(t.Context(), `UPDATE opportunities SET category_id=(SELECT id FROM categories WHERE code='land')`)
	if err == nil {
		t.Fatal("the category kind constraint allowed an inconsistent write")
	}
}
