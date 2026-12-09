//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"torga/backend/internal/database"
	"torga/backend/internal/httpapi"
)

func TestAuthProfileAndRefreshFlow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	t.Setenv("MIGRATIONS_DIR", "../migrations")
	if err = database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	secret := strings.Repeat("integration-secret-", 3)
	router := httpapi.New(pool, secret).Router()
	email := fmt.Sprintf("integration-%d@example.test", time.Now().UnixNano())
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE email=$1`, email) }()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "correct-horse-battery"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status %d: %s", rec.Code, rec.Body.String())
	}
	var tokens struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
	}
	if err = json.Unmarshal(rec.Body.Bytes(), &tokens); err != nil {
		t.Fatal(err)
	}
	prof := `{"legal_form":"ip","industry":"trade_services","business_stage":"starting","region_code":"02","city":"Уфа","goals":["rent_property","financial_support"],"preferred_transaction":"rent","budget_monthly":"40000.00","area_min":"8.00","area_max":"30.00"}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/profile", strings.NewReader(prof))
	req.Header.Set("Authorization", "Bearer "+tokens.Access)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("profile status %d: %s", rec.Code, rec.Body.String())
	}
	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": tokens.Refresh})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("rotated refresh token should be rejected, got %d", rec.Code)
	}

	var sourceID int16
	if err = pool.QueryRow(ctx, `SELECT id FROM sources WHERE code='torgi'`).Scan(&sourceID); err != nil {
		t.Fatal(err)
	}
	var categoryID int
	if err = pool.QueryRow(ctx, `SELECT id FROM categories WHERE code='nonresidential'`).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	var opportunityID string
	err = pool.QueryRow(ctx, `INSERT INTO opportunities(source_id,category_id,external_id,kind,title,region_code,city,status,source_url) VALUES($1,$2,$3,'property','Интеграционное помещение','02','Уфа','open','https://torgi.gov.ru/') RETURNING id`, sourceID, categoryID, "integration-"+strings.TrimPrefix(email, "integration-")).Scan(&opportunityID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM opportunities WHERE id=$1`, opportunityID) }()
	_, err = pool.Exec(ctx, `INSERT INTO property_details(opportunity_id,transaction_type,price,price_period,monthly_price,currency,vat_status,area_m2,intended_use) VALUES($1,'rent',120000,'year',10000,'RUB','unknown',20,'Торговля и услуги')`, opportunityID)
	if err != nil {
		t.Fatal(err)
	}
	var supportSourceID int16
	if err = pool.QueryRow(ctx, `SELECT id FROM sources WHERE code='investrb'`).Scan(&supportSourceID); err != nil {
		t.Fatal(err)
	}
	var supportCategoryID int
	if err = pool.QueryRow(ctx, `SELECT id FROM categories WHERE code='grant'`).Scan(&supportCategoryID); err != nil {
		t.Fatal(err)
	}
	var supportOpportunityID string
	err = pool.QueryRow(ctx, `INSERT INTO opportunities(source_id,category_id,external_id,kind,title,region_code,city,status,source_url) VALUES($1,$2,$3,'support','Интеграционная мера поддержки','02','Уфа','open','https://example.test/integration-support') RETURNING id`, supportSourceID, supportCategoryID, "integration-support-"+strings.TrimPrefix(email, "integration-")).Scan(&supportOpportunityID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM opportunities WHERE id=$1`, supportOpportunityID) }()
	_, err = pool.Exec(ctx, `INSERT INTO support_details(opportunity_id,support_type,industries,recipients,business_stages) VALUES($1,'grant',ARRAY['trade_services'],'ИП и субъекты МСП',ARRAY['starting'])`, supportOpportunityID)
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, token string) *httptest.ResponseRecorder {
		r := httptest.NewRecorder()
		q := httptest.NewRequest(method, path, nil)
		if token != "" {
			q.Header.Set("Authorization", "Bearer "+token)
		}
		router.ServeHTTP(r, q)
		return r
	}
	rec = call(http.MethodGet, "/api/v1/opportunities?kind=property&city=%D0%A3%D1%84%D0%B0", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), opportunityID) {
		t.Fatalf("catalog endpoint failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(http.MethodGet, "/api/v1/opportunities/"+opportunityID, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Интеграционное помещение") {
		t.Fatalf("detail endpoint failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(http.MethodGet, "/api/v1/opportunities/"+supportOpportunityID, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"business_stages":["starting"]`) {
		t.Fatalf("support detail contract failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(http.MethodPost, "/api/v1/favorites/"+opportunityID, tokens.Access)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("favorite add failed: %d %s", rec.Code, rec.Body.String())
	}
	// Repeated add must remain successful (idempotent).
	rec = call(http.MethodPost, "/api/v1/favorites/"+opportunityID, tokens.Access)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("duplicate favorite add should be idempotent: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(http.MethodGet, "/api/v1/recommendations", tokens.Access)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "needs_review") ||
		!strings.Contains(rec.Body.String(), `"category"`) || !strings.Contains(rec.Body.String(), `"match"`) ||
		!strings.Contains(rec.Body.String(), supportOpportunityID) {
		t.Fatalf("recommendations contract failed: %d %s", rec.Code, rec.Body.String())
	}
	// Favorites retain offers after their status changes; clients see the current status.
	if _, err = pool.Exec(ctx, `UPDATE opportunities SET status='closed' WHERE id=$1`, opportunityID); err != nil {
		t.Fatal(err)
	}
	rec = call(http.MethodGet, "/api/v1/favorites", tokens.Access)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), opportunityID) || !strings.Contains(rec.Body.String(), `"status":"closed"`) {
		t.Fatalf("closed opportunity should remain in favorites: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(http.MethodDelete, "/api/v1/favorites/"+opportunityID, tokens.Access)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("favorite delete failed: %d %s", rec.Code, rec.Body.String())
	}
}
