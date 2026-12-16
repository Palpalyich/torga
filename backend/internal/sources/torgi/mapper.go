package torgi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type catalogResponse struct {
	TotalElements *int              `json:"totalElements"`
	Number        *int              `json:"number"`
	TotalPages    *int              `json:"totalPages"`
	Last          bool              `json:"last"`
	Content       []json.RawMessage `json:"content"`
}

type lotRaw struct {
	ID                                string                `json:"id"`
	LotName                           string                `json:"lotName"`
	LotDescription                    string                `json:"lotDescription"`
	SubjectRFCode                     string                `json:"subjectRFCode"`
	LotStatus                         string                `json:"lotStatus"`
	NoticeFirstVersionPublicationDate string                `json:"noticeFirstVersionPublicationDate"`
	BiddEndTime                       string                `json:"biddEndTime"`
	PriceMinExact                     json.RawMessage       `json:"priceMinExact"`
	PriceMin                          json.RawMessage       `json:"priceMin"`
	CurrencyCode                      string                `json:"currencyCode"`
	TypeTransaction                   string                `json:"typeTransaction"`
	IsStopped                         bool                  `json:"isStopped"`
	IsAnnulled                        bool                  `json:"isAnnulled"`
	Category                          struct{ Code string } `json:"category"`
	LotVAT                            struct{ Code string } `json:"lotVat"`
	Characteristics                   []attribute           `json:"characteristics"`
	Attributes                        []attribute           `json:"attributes"`
	NoticeAttributes                  []attribute           `json:"noticeAttributes"`
	LotObjects                        []struct {
		EstateAddress   string
		Characteristics []attribute
	} `json:"lotObjects"`
	LotImages []json.RawMessage `json:"lotImages"`
	Address   string            `json:"address"`
	City      string            `json:"city"`
}

type attribute struct {
	Code                string
	Unit                struct{ Code string }
	Value               json.RawMessage
	CharacteristicValue json.RawMessage
}

type Lot struct {
	ExternalID, Title, Description, RegionCode, City              string
	Status, SourceStatus, Currency, TransactionType, CategoryCode string
	PublishedAt, DeadlineAt                                       *time.Time
	Price                                                         *float64
	IsStopped, IsAnnulled                                         bool
	RawData                                                       json.RawMessage
	Property                                                      propertyDetails
}

type propertyDetails struct {
	PricePeriod, PaymentFrequency, VAT, Address, CadastralNumber, IntendedUse, Restrictions string
	Area                                                                                    *float64
	Images                                                                                  []string
	Characteristics                                                                         json.RawMessage
}

func ParseCatalog(data []byte) ([]Lot, error) {
	response, err := decodeCatalog(data)
	if err != nil {
		return nil, err
	}
	lots := make([]Lot, 0, len(response.Content))
	for i, raw := range response.Content {
		lot, err := parseLot(raw)
		if err != nil {
			return nil, fmt.Errorf("лот %d: %w", i, err)
		}
		lots = append(lots, lot)
	}
	return lots, nil
}

func decodeCatalog(data []byte) (catalogResponse, error) {
	var response catalogResponse
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&response); err != nil {
		return response, fmt.Errorf("некорректный JSON каталога")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return response, fmt.Errorf("лишние данные после ответа каталога")
	}
	if response.Content == nil {
		return response, fmt.Errorf("в ответе отсутствует список content")
	}
	return response, nil
}

func parseLot(data json.RawMessage) (Lot, error) {
	var raw lotRaw
	if err := json.Unmarshal(data, &raw); err != nil {
		return Lot{}, fmt.Errorf("некорректный формат полей лота")
	}
	id := strings.TrimSpace(raw.ID)
	title := strings.TrimSpace(raw.LotName)
	if id == "" || title == "" {
		return Lot{}, fmt.Errorf("отсутствует ID или название лота")
	}

	lot := Lot{
		ExternalID: id, Title: title, Description: strings.TrimSpace(raw.LotDescription),
		RegionCode: strings.TrimSpace(raw.SubjectRFCode), City: strings.TrimSpace(raw.City),
		Status: mapStatus(raw.LotStatus, raw.IsStopped, raw.IsAnnulled), SourceStatus: raw.LotStatus,
		CategoryCode: mapCategory(raw.Category.Code), RawData: data,
		IsStopped: raw.IsStopped, IsAnnulled: raw.IsAnnulled,
	}
	if lot.RegionCode == "2" {
		lot.RegionCode = "02"
	}
	switch raw.CurrencyCode {
	case "643", "RUB":
		lot.Currency = "RUB"
	case "840", "USD":
		lot.Currency = "USD"
	case "978", "EUR":
		lot.Currency = "EUR"
	}
	switch raw.TypeTransaction {
	case "rent", "sale", "trustManagement":
		lot.TransactionType = raw.TypeTransaction
	}
	var err error
	if lot.PublishedAt, err = parseDate(raw.NoticeFirstVersionPublicationDate); err != nil {
		return Lot{}, fmt.Errorf("некорректная дата публикации")
	}
	if lot.DeadlineAt, err = parseDate(raw.BiddEndTime); err != nil {
		return Lot{}, fmt.Errorf("некорректный срок подачи заявок")
	}
	priceValue := raw.PriceMinExact
	if len(priceValue) == 0 || bytes.Equal(priceValue, []byte("null")) {
		priceValue = raw.PriceMin
	}
	if price := scalar(priceValue); price != "" {
		lot.Price = number(price, 1e12)
		if lot.Price == nil {
			return Lot{}, fmt.Errorf("некорректная цена")
		}
	} else if value := string(priceValue); value != "" && value != "null" &&
		!strings.HasPrefix(value, "\"") {
		return Lot{}, fmt.Errorf("некорректный формат цены")
	}
	lot.Property = mapProperty(raw, lot)
	if lot.City == "" {
		if match := cityPattern.FindStringSubmatch(lot.Property.Address); match != nil {
			lot.City = strings.TrimSpace(match[1])
		}
	}
	return lot, nil
}

func mapCategory(code string) string {
	switch code {
	case "11":
		return "nonresidential"
	case "301", "302", "303", "304", "305", "306", "307", "308", "309":
		return "land"
	default:
		return "other_property"
	}
}

func mapStatus(status string, stopped, annulled bool) string {
	switch {
	case annulled || status == "CANCELLED":
		return "cancelled"
	case stopped:
		return "unavailable"
	}
	switch status {
	case "PUBLISHED":
		return "published"
	case "APPLICATIONS_SUBMISSION":
		return "open"
	case "APPLICATIONS_REVIEW", "DETERMINING_WINNER", "COMPLETED", "FAILED":
		return "closed"
	default:
		return "unknown"
	}
}

func parseDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	utc := parsed.UTC()
	return &utc, nil
}

func scalar(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return ""
}

func attributeText(raw json.RawMessage) string {
	if s := scalar(raw); s != "" {
		return s
	}
	var tagged struct{ Name string }
	if json.Unmarshal(raw, &tagged) == nil {
		return strings.TrimSpace(tagged.Name)
	}
	var flag bool
	if json.Unmarshal(raw, &flag) == nil {
		return strconv.FormatBool(flag)
	}
	var values []json.RawMessage
	var parts []string
	if json.Unmarshal(raw, &values) == nil {
		for _, value := range values {
			if s := attributeText(value); s != "" {
				parts = append(parts, s)
			}
		}
	}
	return strings.Join(parts, "; ")
}

func number(s string, maxValue float64) *float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || n < 0 || n >= maxValue {
		return nil
	}
	return &n
}

var (
	addressPattern = regexp.MustCompile(`(?i)по адресу:\s*([^;\r\n]+)`)
	cityPattern    = regexp.MustCompile(`(?i)(?:^|[,\s])(?:г\.|город\s+)\s*([\p{L}][\p{L} -]*)(?:[,.;]|$)`)
)

func mapProperty(raw lotRaw, lot Lot) propertyDetails {
	values := make(map[string]string)
	areas := make(map[string]*float64)
	readCharacteristic := func(field attribute) {
		values[field.Code] = attributeText(field.CharacteristicValue)
		if field.Unit.Code == "055" || field.Unit.Code == "081" {
			areas[field.Code] = number(scalar(field.CharacteristicValue), 1e10)
		}
	}
	if len(raw.LotObjects) == 1 {
		for _, field := range raw.LotObjects[0].Characteristics {
			readCharacteristic(field)
		}
	}
	for _, field := range raw.Characteristics {
		if attributeText(field.CharacteristicValue) != "" {
			readCharacteristic(field)
		}
	}
	for _, field := range raw.NoticeAttributes {
		values[field.Code] = attributeText(field.Value)
	}
	for _, field := range raw.Attributes {
		if text := attributeText(field.Value); text != "" {
			values[field.Code] = text
		}
	}
	period := ""
	switch lot.TransactionType {
	case "sale":
		period = "once"
	case "rent":
		switch strings.ToLower(strings.ReplaceAll(values["DA_priceMinFor_1_EA(147)"], "ё", "е")) {
		case "арендный платеж за год":
			period = "year"
		case "арендный платеж за месяц":
			period = "month"
		}
	}
	area := areas["totalAreaRealty"]
	if lot.CategoryCode == "land" {
		area = areas["SquareZU"]
		if area == nil {
			area = areas["SquareZU_project"]
		}
	}
	address := strings.TrimSpace(raw.Address)
	if address == "" && len(raw.LotObjects) == 1 {
		address = strings.TrimSpace(raw.LotObjects[0].EstateAddress)
	}
	if address == "" {
		for _, field := range []string{lot.Title, lot.Description} {
			if match := addressPattern.FindStringSubmatch(field); match != nil {
				address = strings.TrimRight(strings.TrimSpace(match[1]), ".")
				break
			}
		}
	}
	vat := map[string]string{"excludingVAT": "excluded", "includedVAT": "included", "notAssessedVAT": "not_applicable"}[raw.LotVAT.Code]
	restrictions := make([]string, 0, 4)
	for _, key := range []string{"DA_limitations_EA(147)", "DA_limitations_EA(178)", "restrictionsEncumbrances", "typeRestrictionsEncumbrances"} {
		if value := values[key]; value != "" {
			restrictions = append(restrictions, value)
		}
	}
	smallBusiness := values["DA_forSmallBusiness_EA(147)"]
	if strings.EqualFold(smallBusiness, "да") || smallBusiness == "true" {
		restrictions = append(restrictions, "Только для субъектов МСП, плательщиков НПД или организаций инфраструктуры поддержки МСП")
	}
	// The snapshots have opaque image IDs. Only explicit HTTPS URLs on the source
	// are usable here pending confirmation of the media endpoint.
	images := []string{}
	for _, rawImage := range raw.LotImages {
		var ref struct{ URL string }
		address := scalar(rawImage)
		if address == "" && json.Unmarshal(rawImage, &ref) == nil {
			address = ref.URL
		}
		u, err := url.Parse(address)
		if err == nil && u.Scheme == "https" && u.Host == "torgi.gov.ru" && u.User == nil && u.Path != "" {
			images = append(images, u.String())
		}
	}
	first := func(keys ...string) string {
		for _, key := range keys {
			if values[key] != "" {
				return values[key]
			}
		}
		return ""
	}
	var sourceFields struct{ Characteristics json.RawMessage }
	_ = json.Unmarshal(lot.RawData, &sourceFields)
	return propertyDetails{
		PricePeriod: period, PaymentFrequency: values["DA_termsConditionsPayment_3_EA(147)"],
		VAT: vat, Address: address, Area: area, Images: images, Characteristics: sourceFields.Characteristics,
		CadastralNumber: first("cadastralNumberRealty", "CadastralNumber"),
		IntendedUse:     first("DA_intendedUse_EA(147)", "PermittedUse", "DA_PurposeProviding_IPS(ZK)", "typeNolivingQuarters"),
		Restrictions:    strings.Join(restrictions, "\n"),
	}
}
