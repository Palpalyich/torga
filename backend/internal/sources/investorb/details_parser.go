package investrb

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type MeasureDetails struct {
	Title                string `json:"title"`
	Description          string `json:"description"`
	Conditions           string `json:"conditions"`
	Recipients           string `json:"recipients"`
	Requirements         string `json:"requirements"`
	ApplicationProcedure string `json:"application_procedure"`
	Documents            string `json:"documents"`
	LegalBasis           string `json:"legal_basis"`
}

func ParseMeasureDetails(html string) (MeasureDetails, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return MeasureDetails{}, err
	}

	details := MeasureDetails{
		Title:                extractText(doc, "h1"),
		Description:          extractText(doc, "#sf-support-measures-SHORT_DESCRIPTION"),
		Conditions:           extractText(doc, "#sf-support-measures-USLOVIYA_PREDOSTAVLENIYA_PODDERZHKI"),
		Recipients:           extractText(doc, "#sf-support-measures-ADRESAT"),
		Requirements:         extractText(doc, "#sf-support-measures-TREBOVANIYA_K_ZAYAVITELYU_POLNYE"),
		ApplicationProcedure: extractText(doc, "#sf-support-measures-PORYADOK_POLUCHENIYA_PODDERZHKI"),
		Documents:            extractText(doc, "#sf-support-measures-TREBOVANIYA_K_SOSTAVU_ZAYAVKI"),
		LegalBasis:           extractText(doc, "#sf-support-measures-NORMATIVNO_PRAVOVOE_REGULIROVANIE"),
	}

	return details, nil
}

func extractText(doc *goquery.Document, selector string) string {
	selection := doc.Find(selector).First()
	if selection.Length() == 0 {
		return ""
	}

	var parts []string

	selection.Find("p, li").Each(func(_ int, element *goquery.Selection) {
		text := strings.Join(strings.Fields(element.Text()), " ")
		if text != "" {
			parts = append(parts, text)
		}
	})

	if len(parts) == 0 {
		return strings.Join(strings.Fields(selection.Text()), " ")
	}

	return strings.Join(parts, "\n")
}
