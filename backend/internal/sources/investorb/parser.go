package investrb

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const BaseURL = "https://investrb.ru"

type Opportunity struct {
	ExternalID string          `json:"external_id"`
	Title      string          `json:"title"`
	SourceURL  string          `json:"source_url"`
	Spheres    string          `json:"spheres"`
	Details    *MeasureDetails `json:"details,omitempty"`
}

func ParseCatalog(html string) ([]Opportunity, error) {
	doc, err := goquery.NewDocumentFromReader(
		strings.NewReader(html),
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось разобрать HTML: %w", err)
	}

	var opportunities []Opportunity

	doc.Find("#support_measures_business a[href*='/measures/']").Each(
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

			fullURL := url.URL{
				Scheme: "https",
				Host:   "investrb.ru",
				Path:   parsedURL.Path,
			}

			externalID := extractID(parsedURL.Path)
			if externalID == "" {
				return
			}

			spheres := strings.TrimSpace(
				selection.Find("span[title]").Text(),
			)

			opportunities = append(opportunities, Opportunity{
				ExternalID: externalID,
				Title:      title,
				SourceURL:  fullURL.String(),
				Spheres:    spheres,
			})
		},
	)

	return opportunities, nil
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
