package torgi

import (
	"os"
	"testing"
)

func TestParseCatalog(t *testing.T) {
	data, err := os.ReadFile("testdata/catalog.json")
	if err != nil {
		t.Fatalf("не удалось прочитать тестовый JSON: %v", err)
	}

	lots, err := ParseCatalog(data)
	if err != nil {
		t.Fatalf("ParseCatalog вернул ошибку: %v", err)
	}

	if len(lots) != 1 {
		t.Fatalf("ожидался 1 лот, получено: %d", len(lots))
	}

	lot := lots[0]

	if lot.ExternalID != "22000010600000000399_2" {
		t.Errorf("неверный ID: %s", lot.ExternalID)
	}

	if lot.RegionCode != "02" {
		t.Errorf("ожидался код региона 02, получен: %s", lot.RegionCode)
	}

	if lot.Status != "open" {
		t.Errorf("ожидался статус open, получен: %s", lot.Status)
	}

	if lot.Currency != "RUB" {
		t.Errorf("ожидалась валюта RUB, получена: %s", lot.Currency)
	}

	if lot.Price == nil || *lot.Price != 110943 {
		t.Errorf("неверная цена: %v", lot.Price)
	}

	if lot.DeadlineAt == nil {
		t.Error("не заполнен срок окончания")
	}

	if len(lot.RawData) == 0 {
		t.Error("не сохранены исходные данные лота")
	}
}

func TestParseCatalogInvalidJSON(t *testing.T) {
	_, err := ParseCatalog([]byte(`{"totalElements":`))
	if err == nil {
		t.Error("ожидалась ошибка для неправильного JSON")
	}
}

func TestParseCatalogMissingID(t *testing.T) {
	data := []byte(`{
		"totalElements": 1,
		"content": [
			{
				"lotName": "Нежилое помещение",
				"subjectRFCode": "2"
			}
		]
	}`)

	_, err := ParseCatalog(data)
	if err == nil {
		t.Error("ожидалась ошибка при отсутствии ID")
	}
}

func TestParseCatalogMissingTitle(t *testing.T) {
	data := []byte(`{
		"totalElements": 1,
		"content": [
			{
				"id": "12345",
				"subjectRFCode": "2"
			}
		]
	}`)

	_, err := ParseCatalog(data)
	if err == nil {
		t.Error("ожидалась ошибка при отсутствии названия")
	}
}

func TestToCatalogOpportunity(t *testing.T) {
	lot := Lot{
		ExternalID:   "12345",
		Title:        "Нежилое помещение в Уфе",
		Description:  "Аренда помещения",
		RegionCode:   "02",
		Status:       "open",
		SourceStatus: "APPLICATIONS_SUBMISSION",
		RawData:      []byte(`{"id":"12345"}`),
	}

	opportunity, err := ToCatalogOpportunity(lot)
	if err != nil {
		t.Fatalf("ошибка преобразования: %v", err)
	}

	if opportunity.SourceID != 1 {
		t.Errorf("ожидался SourceID 1, получен %d", opportunity.SourceID)
	}

	if opportunity.CategoryID != 5 {
		t.Errorf("ожидался CategoryID 5, получен %d", opportunity.CategoryID)
	}

	if opportunity.Kind != "property" {
		t.Errorf("ожидался kind property, получен %s", opportunity.Kind)
	}

	if opportunity.ExternalID != "12345" {
		t.Errorf("неверный ExternalID: %s", opportunity.ExternalID)
	}

	if opportunity.Status != "open" {
		t.Errorf("неверный Status: %s", opportunity.Status)
	}

	if opportunity.ID == "" {
		t.Error("UUID не должен быть пустым")
	}

	if opportunity.LastSeenAt.IsZero() || opportunity.UpdatedAt.IsZero() {
		t.Error("временные поля должны быть заполнены")
	}
}
