package torgi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"torga/backend/internal/catalog"
	"torga/backend/internal/sources"
	"torga/backend/internal/syncer"
)

const SearchURL = "https://torgi.gov.ru/new/api/public/lotcards/search"

func Import(db *pgxpool.Pool, client *http.Client, endpoint string, maxPages int) syncer.Import {
	return func(ctx context.Context, sourceID int16, result *syncer.Result) error {
		return walk(ctx, client, endpoint, maxPages, result, func(lot Lot) error {
			opportunity, err := ToCatalogOpportunity(lot)
			if err != nil {
				return err
			}
			opportunity.SourceID = sourceID
			inserted, err := save(ctx, db, opportunity, lot)
			if err == nil {
				result.Saved(inserted)
			}
			return err
		})
	}
}

func walk(ctx context.Context, client *http.Client, endpoint string, maxPages int, result *syncer.Result, visit func(Lot) error) error {
	u, err := url.Parse(endpoint)
	if err != nil {
		return err
	}
	query := u.Query()
	query.Set("dynSubjRF", "3")
	query.Set("lotStatus", "PUBLISHED,APPLICATIONS_SUBMISSION")
	query.Set("matchPhrase", "false")
	query.Set("byFirstVersion", "true")
	query.Set("withFacets", "true")
	query.Set("sort", "firstVersionPublicationDate,desc")
	query.Set("size", "10")
	seen := map[string]bool{}
	for page := 0; page < maxPages; page++ {
		query.Set("page", strconv.Itoa(page))
		u.RawQuery = query.Encode()
		body, err := sources.Fetch(ctx, client, u.String(), "application/json")
		if err != nil {
			result.Record("загрузка каталога")
			return fmt.Errorf("страница ГИС Торги %d: %w", page, err)
		}
		response, err := decodeCatalog(body)
		if err != nil {
			result.Record("разбор каталога")
			return fmt.Errorf("страница ГИС Торги %d: %w", page, err)
		}
		if response.Number != nil && *response.Number != page {
			result.Record("номер страницы")
			return fmt.Errorf("источник вернул другую страницу вместо %d", page)
		}
		newLots, duplicates := 0, 0
		for _, raw := range response.Content {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			lot, err := parseLot(raw)
			if err != nil {
				result.Record("разбор лота")
				continue
			}
			if seen[lot.ExternalID] {
				duplicates++
				result.Skipped++
				continue
			}
			seen[lot.ExternalID] = true
			newLots++
			if lot.RegionCode != "02" {
				result.Skipped++
				continue
			}
			if !sources.TakeRecord(ctx) {
				return sources.ErrBudget
			}
			if err := visit(lot); err != nil {
				result.Record("сохранение лота")
			}
		}
		if newLots == 0 && duplicates > 0 {
			result.Record("повтор страницы")
			return fmt.Errorf("страница %d повторяет ранее полученные лоты", page)
		}
		if response.Last || (response.TotalPages != nil && page+1 >= *response.TotalPages) {
			return nil
		}
		if len(response.Content) == 0 {
			if (page == 0 && (response.TotalElements == nil || *response.TotalElements == 0)) ||
				(response.TotalPages == nil && response.TotalElements == nil) {
				return nil
			}
			result.Record("неожиданно пустая страница")
			return fmt.Errorf("источник вернул пустую страницу %d до конца каталога", page)
		}
	}
	result.Record("лимит страниц")
	return fmt.Errorf("достигнут лимит страниц ГИС Торги (%d)", maxPages)
}

func save(ctx context.Context, db *pgxpool.Pool, item catalog.Opportunity, lot Lot) (bool, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	id, inserted, err := catalog.Upsert(ctx, tx, item)
	if err != nil {
		return false, err
	}
	p := lot.Property
	_, err = tx.Exec(ctx, `
		INSERT INTO property_details(opportunity_id,transaction_type,price,price_period,
		    payment_frequency,monthly_price,currency,vat_status,area_m2,address,cadastral_number,
		    intended_use,restrictions,images,characteristics)
		VALUES($1,$2::text,$3::numeric,$4::text,$5,CASE WHEN $2::text='rent' THEN
		    CASE $4::text WHEN 'year' THEN round($3::numeric/12,2) WHEN 'month' THEN $3::numeric END END,
		    $6,$7,$8,$9,$10,$11,$12,$13,$14)
		ON CONFLICT(opportunity_id) DO UPDATE SET transaction_type=EXCLUDED.transaction_type,
		    price=EXCLUDED.price,price_period=EXCLUDED.price_period,payment_frequency=EXCLUDED.payment_frequency,
		    monthly_price=EXCLUDED.monthly_price,currency=EXCLUDED.currency,vat_status=EXCLUDED.vat_status,
		    area_m2=EXCLUDED.area_m2,address=EXCLUDED.address,cadastral_number=EXCLUDED.cadastral_number,
		    intended_use=EXCLUDED.intended_use,restrictions=EXCLUDED.restrictions,
		    images=EXCLUDED.images,characteristics=EXCLUDED.characteristics`,
		id, optionalString(lot.TransactionType), lot.Price, optionalString(p.PricePeriod), optionalString(p.PaymentFrequency),
		optionalString(lot.Currency), optionalString(p.VAT), p.Area, optionalString(p.Address),
		optionalString(p.CadastralNumber), optionalString(p.IntendedUse), optionalString(p.Restrictions),
		p.Images, p.Characteristics,
	)
	if err != nil {
		return false, err
	}
	return inserted, tx.Commit(ctx)
}
