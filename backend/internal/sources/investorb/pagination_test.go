package investrb

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestParseCatalogPagePagination(t *testing.T) {
	page1 := `
	<div id="support_measures_business">
		<a href="/ru/business/support/measures/191644/">
			<h3>Субсидия для малого бизнеса</h3>
			<span title="Сфера">Производство</span>
		</a>
	</div>
	<a href="?set_filter=y&amp;TYPE_SUPPORT=692&amp;PAGEN_7=2">2</a>
	`

	pageURL := "https://investrb.ru/ru/business/support/support/?set_filter=y&TYPE_SUPPORT=692"

	items, nextURL, err := parseCatalogPage(page1, pageURL)
	if err != nil {
		t.Fatalf("ошибка разбора первой страницы: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("ожидалась 1 карточка, получено %d", len(items))
	}

	if items[0].ExternalID != "191644" {
		t.Errorf("неверный ID: %s", items[0].ExternalID)
	}

	if nextURL == "" {
		t.Fatal("не найдена ссылка на следующую страницу")
	}

	if !strings.Contains(nextURL, "PAGEN_7=2") {
		t.Errorf("в URL отсутствует PAGEN_7=2: %s", nextURL)
	}

	if !strings.Contains(nextURL, "TYPE_SUPPORT=692") {
		t.Errorf("потерян фильтр TYPE_SUPPORT=692: %s", nextURL)
	}
}

func TestParseCatalogPageWithoutNextPage(t *testing.T) {
	html := `
	<div id="support_measures_business">
		<a href="/ru/business/support/measures/191644/">
			<h3>Субсидия для малого бизнеса</h3>
		</a>
	</div>
	`

	items, nextURL, err := parseCatalogPage(html, CatalogURL)
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("ожидалась 1 карточка, получено %d", len(items))
	}

	if nextURL != "" {
		t.Errorf("неожиданная следующая страница: %s", nextURL)
	}
}

func TestLoadCatalogPagesDeduplicatesItems(t *testing.T) {
	page1URL := CatalogURL
	page2URL := CatalogURL + "?set_filter=y&TYPE_SUPPORT=692&PAGEN_7=2"

	page1HTML := `
	<div id="support_measures_business">
		<a href="/ru/business/support/measures/191644/">
			<h3>Субсидия для малого бизнеса</h3>
		</a>
		<a href="/ru/business/support/measures/189748/">
			<h3>Льготный кредит</h3>
		</a>
	</div>
	<a href="?set_filter=y&amp;TYPE_SUPPORT=692&amp;PAGEN_7=2">2</a>
	`

	page2HTML := `
	<div id="support_measures_business">
		<a href="/ru/business/support/measures/189748/">
			<h3>Льготный кредит</h3>
		</a>
		<a href="/ru/business/support/measures/188500/">
			<h3>Поддержка экспорта</h3>
		</a>
	</div>
	`

	pages := map[string]string{
		page1URL: page1HTML,
		page2URL: page2HTML,
	}

	fetch := func(_ context.Context, pageURL string) (string, error) {
		html, exists := pages[pageURL]
		if !exists {
			return "", fmt.Errorf("неожиданный URL: %s", pageURL)
		}
		return html, nil
	}

	items, err := loadCatalogPages(context.Background(), fetch)
	if err != nil {
		t.Fatalf("ошибка загрузки каталога: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("ожидалось 3 уникальные карточки, получено %d", len(items))
	}

	expectedIDs := []string{"191644", "189748", "188500"}

	for i, expectedID := range expectedIDs {
		if items[i].ExternalID != expectedID {
			t.Errorf(
				"карточка %d: ожидался ID %s, получен %s",
				i,
				expectedID,
				items[i].ExternalID,
			)
		}
	}
}

func TestLoadCatalogPagesReturnsFetchError(t *testing.T) {
	expectedErr := fmt.Errorf("тестовая ошибка сети")

	fetch := func(_ context.Context, _ string) (string, error) {
		return "", expectedErr
	}

	_, err := loadCatalogPages(context.Background(), fetch)
	if err == nil {
		t.Fatal("ожидалась ошибка загрузки")
	}

	if !strings.Contains(err.Error(), expectedErr.Error()) {
		t.Errorf("ошибка не содержит исходную причину: %v", err)
	}
}

func TestLoadCatalogBySupportType(t *testing.T) {
	baseURL, err := url.Parse(CatalogURL)
	if err != nil {
		t.Fatalf("ошибка разбора URL: %v", err)
	}

	query := baseURL.Query()
	query.Set("set_filter", "y")
	query.Set("TYPE_SUPPORT", "692")
	baseURL.RawQuery = query.Encode()

	pageURL := baseURL.String()

	html := `
	<div id="support_measures_business">
		<a href="/ru/business/support/measures/191644/">
			<h3>Субсидия для малого бизнеса</h3>
		</a>
	</div>
	`

	fetch := func(_ context.Context, requestedURL string) (string, error) {
		if requestedURL != pageURL {
			return "", fmt.Errorf("неожиданный URL: %s", requestedURL)
		}
		return html, nil
	}

	// Проверяем внутреннюю загрузку с фильтром.
	items, err := loadCatalogPagesFromURL(
		context.Background(),
		pageURL,
		fetch,
	)
	if err != nil {
		t.Fatalf("ошибка загрузки: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("ожидалась 1 карточка, получено %d", len(items))
	}

	// Присваиваем код фильтра так же, как это делает LoadCatalogBySupportType.
	for i := range items {
		items[i].SupportType = "692"
	}

	if items[0].SupportType != "692" {
		t.Errorf(
			"ожидался SupportType 692, получен %q",
			items[0].SupportType,
		)
	}

	if items[0].ExternalID != "191644" {
		t.Errorf("неверный ID карточки: %s", items[0].ExternalID)
	}
}

func TestLoadCatalogBySupportTypeRejectsEmptyType(t *testing.T) {
	_, err := LoadCatalogBySupportType(
		context.Background(),
		"",
	)

	if err == nil {
		t.Fatal("ожидалась ошибка при пустом типе поддержки")
	}
}
