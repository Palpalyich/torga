package investrb

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const BaseURL = "https://investrb.ru"

type Opportunity struct {
	ExternalID     string          `json:"external_id"`
	Title          string          `json:"title"`
	SourceURL      string          `json:"source_url"`
	Spheres        string          `json:"spheres"`
	Industries     []string        `json:"industries"`
	SupportType    string          `json:"support_type,omitempty"`
	SupportTypes   []string        `json:"support_types,omitempty"`
	PartialCatalog bool            `json:"partial_catalog,omitempty"`
	Details        *MeasureDetails `json:"details,omitempty"`
}

// ParseCatalog извлекает карточки из HTML одной страницы каталога.
func ParseCatalog(html string) ([]Opportunity, error) {
	items, _, err := parseCatalogPage(html, CatalogURL)
	return items, err
}

// parseCatalogPage извлекает карточки и URL следующей страницы.
func parseCatalogPage(html, pageURL string) ([]Opportunity, string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, "", fmt.Errorf("не удалось разобрать HTML: %w", err)
	}

	container := doc.Find("#support_measures_business")
	if container.Length() == 0 {
		return nil, "", fmt.Errorf("не найден контейнер каталога #support_measures_business")
	}

	baseURL, err := url.Parse(pageURL)
	if err != nil {
		return nil, "", fmt.Errorf("неверный URL страницы: %w", err)
	}

	var opportunities []Opportunity

	container.Find("a[href*='measures/']").Each(
		func(_ int, selection *goquery.Selection) {
			href, exists := selection.Attr("href")
			if !exists {
				return
			}

			title := strings.TrimSpace(selection.Find("h3").First().Text())
			if title == "" {
				return
			}

			parsedURL, err := url.Parse(href)
			if err != nil {
				return
			}

			fullURL := baseURL.ResolveReference(parsedURL)
			if fullURL.Scheme != baseURL.Scheme || fullURL.Host != baseURL.Host || fullURL.User != nil ||
				!strings.HasPrefix(fullURL.Path, strings.TrimRight(baseURL.Path, "/")+"/measures/") &&
					!strings.HasPrefix(fullURL.Path, "/ru/business/support/measures/") {
				return
			}
			externalID := extractID(fullURL.Path)
			if externalID == "" {
				return
			}

			var spheres []string
			selection.Find("span[title]").Each(func(_ int, span *goquery.Selection) {
				value := strings.TrimSpace(span.Text())
				if value == "" {
					value = strings.TrimSpace(span.AttrOr("title", ""))
				}
				if value != "" {
					spheres = append(spheres, value)
				}
			})

			opportunities = append(opportunities, Opportunity{
				ExternalID: externalID,
				Title:      title,
				SourceURL:  fullURL.String(),
				Spheres:    strings.Join(spheres, ", "),
				Industries: spheres,
			})
		},
	)

	if opportunities == nil {
		opportunities = []Opportunity{}
	}

	// Если карточки есть в HTML, но ни одну не удалось разобрать,
	// считаем структуру страницы неожиданной.
	cardLinks := container.Find("a[href*='measures/']")
	if cardLinks.Length() > 0 && len(opportunities) == 0 {
		return nil, "", fmt.Errorf("на странице найдены ссылки на меры, но карточки не удалось разобрать")
	}

	nextURL, err := findNextPage(doc, baseURL)
	if err != nil {
		return nil, "", err
	}

	return opportunities, nextURL, nil
}

func findNextPage(doc *goquery.Document, currentURL *url.URL) (string, error) {
	currentPage := 1

	if value := currentURL.Query().Get("PAGEN_7"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return "", fmt.Errorf("неверный номер страницы PAGEN_7: %q", value)
		}
		currentPage = parsed
	}

	nextPage := 0
	var nextURL string

	doc.Find("a[href*='PAGEN_7=']").Each(func(_ int, link *goquery.Selection) {
		href, exists := link.Attr("href")
		if !exists {
			return
		}

		parsedURL, err := url.Parse(href)
		if err != nil {
			return
		}

		resolvedURL := currentURL.ResolveReference(parsedURL)
		if resolvedURL.Scheme != currentURL.Scheme || resolvedURL.Host != currentURL.Host ||
			resolvedURL.User != nil || resolvedURL.Path != currentURL.Path {
			return
		}
		pageValue := resolvedURL.Query().Get("PAGEN_7")

		pageNumber, err := strconv.Atoi(pageValue)
		if err != nil || pageNumber <= currentPage {
			return
		}

		if nextPage == 0 || pageNumber < nextPage {
			query := resolvedURL.Query()
			for _, key := range []string{"TYPE_SUPPORT", "set_filter"} {
				if value := currentURL.Query().Get(key); value != "" {
					query.Set(key, value)
				}
			}
			resolvedURL.RawQuery = query.Encode()
			nextPage = pageNumber
			nextURL = resolvedURL.String()
		}
	})

	return nextURL, nil
}

func extractID(path string) string {
	path = strings.TrimRight(path, "/")

	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return ""
	}

	id := parts[len(parts)-1]
	if id == "" {
		return ""
	}

	for _, char := range id {
		if char < '0' || char > '9' {
			return ""
		}
	}

	return id
}
