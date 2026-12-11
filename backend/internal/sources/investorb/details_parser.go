package investrb

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

type MeasureDetails struct {
	Title                string            `json:"title"`
	Description          string            `json:"description"`
	Conditions           string            `json:"conditions"`
	Recipients           string            `json:"recipients"`
	Requirements         string            `json:"requirements"`
	ApplicationProcedure string            `json:"application_procedure"`
	Documents            string            `json:"documents"`
	LegalBasis           string            `json:"legal_basis"`
	Operator             string            `json:"operator,omitempty"`
	Contacts             map[string]string `json:"contacts,omitempty"`
	Territory            string            `json:"territory,omitempty"`
	ApplicationStatus    string            `json:"application_status,omitempty"`
	AmountMax            *float64          `json:"amount_max,omitempty"`
}

var territoryPattern = regexp.MustCompile(`(?i)на территории Республики Башкортостан`)
var rubleAmount = regexp.MustCompile(`(?i)^([0-9][0-9 ]*)(?:[,.]([0-9]{1,2}))?\s*(?:₽|руб\.?|рублей)$`)
var subsidyMaximum = regexp.MustCompile(`(?i)размер субсидии не может превышать ([0-9]+(?:[,.][0-9]{1,2})?) млн\.? рублей на одного получателя субсидии(?:\.| |$)`)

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
	if details.Title == "" || doc.Find("[id^='sf-support-measures-']").Length() == 0 {
		return MeasureDetails{}, fmt.Errorf("не найдены поля подробной страницы меры")
	}
	details.Territory = extractText(doc, "#sf-support-measures-TERRITORIYA_DEYSTVIYA")
	if details.Territory == "" && territoryPattern.MatchString(details.Recipients) {
		details.Territory = "Республика Башкортостан"
	}
	details.ApplicationStatus = extractText(doc, "#sf-support-measures-STATUS_PRIEMA_ZAYAVOK")
	if match := rubleAmount.FindStringSubmatch(extractText(doc, "#sf-support-measures-MAKSIMALNAYA_SUMMA")); match != nil {
		if amount, err := strconv.ParseFloat(strings.ReplaceAll(match[1], " ", "")+"."+match[2], 64); err == nil && amount < 1e12 {
			details.AmountMax = &amount
		}
	}
	if details.AmountMax == nil {
		conditions := norm.NFC.String(strings.Join(strings.Fields(details.Description+" "+details.Conditions), " "))
		matches := subsidyMaximum.FindAllStringSubmatch(conditions, 2)
		if len(matches) == 1 {
			amount, err := strconv.ParseFloat(strings.ReplaceAll(matches[0][1], ",", "."), 64)
			if err == nil && amount < 1e6 {
				rubles := amount * 1e6
				details.AmountMax = &rubles
			}
		}
	}
	operator := doc.Find("div.p-4.bg-white").FilterFunction(func(_ int, section *goquery.Selection) bool {
		return section.ChildrenFiltered("h3").Length() == 1 && section.Find("div[title='Адрес'],div[title='Телефон'],div[title='Email'],div[title='Сайт']").Length() > 0
	}).First()
	if operator.Length() > 0 {
		details.Operator = strings.Join(strings.Fields(operator.ChildrenFiltered("h3").Text()), " ")
		contacts := map[string]string{}
		for label, key := range map[string]string{"Адрес": "address", "Телефон": "phone", "Email": "email", "Сайт": "website"} {
			card := operator.Find("div[title='" + label + "']").First()
			value := strings.Join(strings.Fields(card.Find("h3").Text()), " ")
			if key == "website" {
				href := card.Find("a[href]").First().AttrOr("href", "")
				u, err := url.Parse(href)
				if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
					continue
				}
				value = u.String()
			}
			if value != "" {
				contacts[key] = value
			}
		}
		if len(contacts) > 0 {
			details.Contacts = contacts
		}
	}
	return details, nil
}

func extractText(doc *goquery.Document, selector string) string {
	selection := doc.Find(selector).First()
	if selection.Length() == 0 {
		return ""
	}

	var text strings.Builder
	appendText(&text, selection.Get(0))
	var paragraphs []string
	for _, line := range strings.Split(text.String(), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			paragraphs = append(paragraphs, line)
		}
	}
	return strings.Join(paragraphs, "\n")
}

func appendText(text *strings.Builder, node *html.Node) {
	if node.Type == html.TextNode {
		text.WriteString(strings.ReplaceAll(node.Data, "\n", " "))
		return
	}
	switch node.Data {
	case "script", "style", "template", "svg":
		return
	case "br":
		text.WriteByte('\n')
		return
	case "div", "p", "li", "tr", "h2", "h3", "h4":
		text.WriteByte('\n')
		defer text.WriteByte('\n')
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		appendText(text, child)
	}
}
