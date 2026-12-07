package investrb

import "context"

const CatalogURL = "https://investrb.ru/ru/business/support/support/"

// LoadCatalog загружает страницу каталога и извлекает карточки мер поддержки.
func LoadCatalog(ctx context.Context) ([]Opportunity, error) {
	html, err := FetchCatalog(ctx, CatalogURL)
	if err != nil {
		return nil, err
	}

	return ParseCatalog(html)
}
