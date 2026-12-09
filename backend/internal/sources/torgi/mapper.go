package torgi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

type CatalogResponse struct {
	TotalElements int      `json:"totalElements"`
	Content       []LotRaw `json:"content"`
}

type LotRaw struct {
	ID                                string          `json:"id"`
	LotName                           string          `json:"lotName"`
	LotDescription                    string          `json:"lotDescription"`
	SubjectRFCode                     string          `json:"subjectRFCode"`
	LotStatus                         string          `json:"lotStatus"`
	NoticeFirstVersionPublicationDate string          `json:"noticeFirstVersionPublicationDate"`
	BiddEndTime                       string          `json:"biddEndTime"`
	PriceMinExact                     json.RawMessage `json:"priceMinExact"`
	CurrencyCode                      string          `json:"currencyCode"`
	TypeTransaction                   string          `json:"typeTransaction"`
	IsStopped                         bool            `json:"isStopped"`
	IsAnnulled                        bool            `json:"isAnnulled"`
}

type Lot struct {
	ExternalID      string
	Title           string
	Description     string
	RegionCode      string
	Status          string
	SourceStatus    string
	PublishedAt     *time.Time
	DeadlineAt      *time.Time
	Price           *float64
	Currency        string
	TransactionType string
	IsStopped       bool
	IsAnnulled      bool
	RawData         json.RawMessage
}

func ParseCatalog(data []byte) ([]Lot, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))

	var response CatalogResponse
	if err := decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("не удалось разобрать JSON каталога: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("после JSON каталога обнаружены лишние данные")
	}

	if response.Content == nil {
		return nil, fmt.Errorf("в ответе отсутствует список content")
	}

	lots := make([]Lot, 0, len(response.Content))

	for index, raw := range response.Content {
		lot, err := mapLot(raw)
		if err != nil {
			return nil, fmt.Errorf("ошибка обработки лота с индексом %d: %w", index, err)
		}

		lots = append(lots, lot)
	}

	return lots, nil
}

func mapLot(raw LotRaw) (Lot, error) {
	if strings.TrimSpace(raw.ID) == "" {
		return Lot{}, fmt.Errorf("у лота отсутствует ID")
	}

	title := strings.TrimSpace(raw.LotName)
	if title == "" {
		return Lot{}, fmt.Errorf("у лота %s отсутствует название", raw.ID)
	}

	lot := Lot{
		ExternalID:      raw.ID,
		Title:           title,
		Description:     strings.TrimSpace(raw.LotDescription),
		RegionCode:      normalizeRegionCode(raw.SubjectRFCode),
		Status:          mapStatus(raw.LotStatus, raw.IsStopped, raw.IsAnnulled),
		SourceStatus:    raw.LotStatus,
		Currency:        mapCurrency(raw.CurrencyCode),
		TransactionType: strings.TrimSpace(raw.TypeTransaction),
		IsStopped:       raw.IsStopped,
		IsAnnulled:      raw.IsAnnulled,
	}

	var err error

	lot.PublishedAt, err = parseOptionalDate(raw.NoticeFirstVersionPublicationDate)
	if err != nil {
		return Lot{}, fmt.Errorf("ошибка даты публикации лота %s: %w", raw.ID, err)
	}

	lot.DeadlineAt, err = parseOptionalDate(raw.BiddEndTime)
	if err != nil {
		return Lot{}, fmt.Errorf("ошибка срока подачи заявок лота %s: %w", raw.ID, err)
	}

	lot.Price, err = parsePrice(raw.PriceMinExact)
	if err != nil {
		return Lot{}, fmt.Errorf("ошибка цены лота %s: %w", raw.ID, err)
	}

	rawJSON, err := json.Marshal(raw)
	if err != nil {
		return Lot{}, fmt.Errorf("не удалось сохранить исходные данные лота %s: %w", raw.ID, err)
	}
	lot.RawData = rawJSON

	return lot, nil
}

func normalizeRegionCode(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}

	if code == "2" {
		return "02"
	}

	return code
}

func mapStatus(sourceStatus string, stopped bool, annulled bool) string {
	if annulled {
		return "cancelled"
	}

	if stopped {
		return "unavailable"
	}

	switch sourceStatus {
	case "PUBLISHED":
		return "published"
	case "APPLICATIONS_SUBMISSION":
		return "open"
	default:
		return "unknown"
	}
}

func mapCurrency(code string) string {
	switch code {
	case "643":
		return "RUB"
	default:
		return ""
	}
}

func parseOptionalDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}

	parsed = parsed.UTC()
	return &parsed, nil
}

func parsePrice(value json.RawMessage) (*float64, error) {
	if len(value) == 0 || string(value) == "null" {
		return nil, nil
	}

	var priceString string
	if err := json.Unmarshal(value, &priceString); err == nil {
		priceString = strings.TrimSpace(priceString)
		if priceString == "" {
			return nil, nil
		}

		var price float64
		if _, err := fmt.Sscan(priceString, &price); err != nil {
			return nil, err
		}
		if price < 0 {
			return nil, fmt.Errorf("цена не может быть отрицательной")
		}
		return &price, nil
	}

	var price float64
	if err := json.Unmarshal(value, &price); err != nil {
		return nil, fmt.Errorf("неподдерживаемый формат цены: %s", string(value))
	}

	if price < 0 {
		return nil, fmt.Errorf("цена не может быть отрицательной")
	}

	return &price, nil
}
