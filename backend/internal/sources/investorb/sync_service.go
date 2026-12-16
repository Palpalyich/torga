package investrb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
	"torga/backend/internal/sources"
	"torga/backend/internal/syncer"
)

var supportTypes = []string{"692", "694", "2990", "693", "679", "2987", "2988", "2989", "2991"}

type supportCatalogLoader func(context.Context, string) ([]Opportunity, error)

func Import(db *pgxpool.Pool, client *http.Client, endpoint string) syncer.Import {
	repository := NewRepository(db)
	fetch := func(ctx context.Context, address string) (string, error) {
		return fetchHTML(ctx, client, address)
	}
	return func(ctx context.Context, sourceID int16, result *syncer.Result) error {
		return importCatalog(ctx, endpoint, fetch, result, func(item Opportunity) error {
			opportunity, err := ToCatalogOpportunity(item, sourceID)
			if err != nil {
				return err
			}
			details, err := ToSupportDetails(item)
			if err != nil {
				return err
			}
			inserted, err := repository.SaveWithDetailsAndResult(ctx, opportunity, details)
			if err == nil {
				result.Saved(inserted)
			}
			return err
		})
	}
}

func importCatalog(ctx context.Context, endpoint string, fetch catalogPageFetcher, result *syncer.Result, save func(Opportunity) error) error {
	var items []Opportunity
	var loadErr error
	if sources.IsTrial(ctx) {
		// One unfiltered page only. Do not infer category from the title.
		html, err := fetch(ctx, endpoint)
		if err != nil {
			return err
		}
		items, _, loadErr = parseCatalogPage(html, endpoint)
	} else {
		items, loadErr = loadAllSupportItems(ctx, func(ctx context.Context, supportType string) ([]Opportunity, error) {
			if supportType == "" {
				return loadCatalogPagesFromURL(ctx, endpoint, fetch)
			}
			return loadSupportType(ctx, endpoint, supportType, fetch)
		}, result)
	}
	var seen map[string]bool
	if sources.IsTrial(ctx) {
		seen = make(map[string]bool)
	}
	for _, item := range items {
		if seen != nil && seen[item.ExternalID] {
			result.Skipped++
			continue
		}
		if seen != nil {
			seen[item.ExternalID] = true
		}
		if !sources.TakeRecord(ctx) {
			return errors.Join(loadErr, sources.ErrBudget)
		}
		if ctx.Err() != nil {
			return errors.Join(loadErr, ctx.Err())
		}
		item.PartialCatalog = loadErr != nil || sources.IsTrial(ctx)
		html, err := fetch(ctx, item.SourceURL)
		if err != nil {
			result.Record("загрузка подробностей")
			continue
		}
		details, err := ParseMeasureDetails(html)
		if err != nil {
			result.Record("разбор подробностей")
			continue
		}
		item.Details = &details
		if err := save(item); err != nil {
			result.Record("сохранение меры")
		}
	}
	return loadErr
}

func loadAllSupportItems(ctx context.Context, load supportCatalogLoader, result *syncer.Result) ([]Opportunity, error) {
	items := []Opportunity{}
	index := map[string]int{}
	var issues []error
	for _, supportType := range append([]string{""}, supportTypes...) {
		if ctx.Err() != nil {
			return items, errors.Join(append(issues, ctx.Err())...)
		}
		pageItems, err := load(ctx, supportType)
		if err != nil {
			result.Record("загрузка каталога")
			issues = append(issues, fmt.Errorf("каталог ИнвестРБ, фильтр %q: %w", supportType, err))
		}
		for _, item := range pageItems {
			if item.ExternalID == "" {
				result.Record("разбор карточки")
				continue
			}
			i, exists := index[item.ExternalID]
			if !exists {
				i = len(items)
				index[item.ExternalID] = i
				item.SupportType = ""
				item.SupportTypes = nil
				items = append(items, item)
			} else {
				result.Skipped++
			}
			if supportType != "" && !slices.Contains(items[i].SupportTypes, supportType) {
				if items[i].SupportType == "" {
					items[i].SupportType = supportType
				}
				items[i].SupportTypes = append(items[i].SupportTypes, supportType)
			}
		}
	}
	return items, errors.Join(issues...)
}
