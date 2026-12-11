package investrb

import (
	"context"
	"fmt"
	"net/url"
)

const CatalogURL = "https://investrb.ru/ru/business/support/support/"
const maxCatalogPages = 100

// LoadCatalog загружает весь каталог без фильтра.
func LoadCatalog(ctx context.Context) ([]Opportunity, error) {
	return loadCatalogPages(ctx, FetchCatalog)
}

// LoadCatalogBySupportType загружает каталог по типу поддержки.
func LoadCatalogBySupportType(
	ctx context.Context,
	supportType string,
) ([]Opportunity, error) {
	// Проверяем, что код категории известен.
	if _, ok := categoryCodes[supportType]; !ok {
		return nil, fmt.Errorf("неизвестный тип поддержки: %q", supportType)
	}
	return loadSupportType(ctx, CatalogURL, supportType, FetchCatalog)
}

func loadSupportType(ctx context.Context, endpoint, supportType string, fetch catalogPageFetcher) ([]Opportunity, error) {
	filterURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("неверный URL каталога: %w", err)
	}

	query := filterURL.Query()
	query.Set("set_filter", "y")
	query.Set("TYPE_SUPPORT", supportType)
	filterURL.RawQuery = query.Encode()

	items, err := loadCatalogPagesFromURL(
		ctx,
		filterURL.String(),
		fetch,
	)

	// Запоминаем категорию, по которой загружена карточка.
	for i := range items {
		items[i].SupportType = supportType
	}

	return items, err
}

// catalogPageFetcher позволяет тестировать загрузчик без обращения к сайту.
type catalogPageFetcher func(context.Context, string) (string, error)

// loadCatalogPages загружает каталог без фильтра.
func loadCatalogPages(
	ctx context.Context,
	fetch catalogPageFetcher,
) ([]Opportunity, error) {
	return loadCatalogPagesFromURL(ctx, CatalogURL, fetch)
}

// loadCatalogPagesFromURL обходит страницы и удаляет дубликаты.
func loadCatalogPagesFromURL(
	ctx context.Context,
	startURL string,
	fetch catalogPageFetcher,
) ([]Opportunity, error) {
	pageURL := startURL

	visitedPages := make(map[string]bool)
	seenIDs := make(map[string]bool)

	var allItems []Opportunity

	for pageNumber := 1; pageURL != ""; pageNumber++ {
		if pageNumber > maxCatalogPages {
			return allItems, fmt.Errorf(
				"превышен лимит страниц каталога: %d",
				maxCatalogPages,
			)
		}

		if visitedPages[pageURL] {
			return allItems, fmt.Errorf(
				"обнаружен повторный URL страницы: %s",
				pageURL,
			)
		}
		visitedPages[pageURL] = true

		html, err := fetch(ctx, pageURL)
		if err != nil {
			return allItems, fmt.Errorf(
				"не удалось загрузить страницу %d: %w",
				pageNumber,
				err,
			)
		}

		items, nextURL, err := parseCatalogPage(html, pageURL)
		if err != nil {
			return allItems, fmt.Errorf(
				"ошибка разбора страницы %d: %w",
				pageNumber,
				err,
			)
		}

		if len(items) == 0 && (pageNumber > 1 || nextURL != "") {
			return allItems, fmt.Errorf("неожиданно пустая страница %d", pageNumber)
		}

		added := 0
		for _, item := range items {
			if seenIDs[item.ExternalID] {
				continue
			}

			seenIDs[item.ExternalID] = true
			allItems = append(allItems, item)
			added++
		}
		if len(items) > 0 && added == 0 {
			return allItems, fmt.Errorf("страница %d повторяет предыдущие карточки", pageNumber)
		}

		pageURL = nextURL
	}

	return allItems, nil
}
