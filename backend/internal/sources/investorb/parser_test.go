package investrb

import (
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestParseCatalog(t *testing.T) {
	html, err := os.ReadFile("testdata/catalog.html")
	if err != nil {
		t.Fatalf("Не удалось прочитать HTML-файл: %v", err)
	}

	items, err := ParseCatalog(string(html))
	if err != nil {
		t.Fatalf("ParseCatalog вернул ошибку: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("Ожидалось 3 карточки, получено: %d", len(items))
	}

	if items[0].ExternalID != "191644" {
		t.Errorf("Неверный ID первой карточки: %s", items[0].ExternalID)
	}

	if items[0].Title != "Субсидия для малого бизнеса" {
		t.Errorf("Неверное название первой карточки: %s", items[0].Title)
	}

	if items[1].ExternalID != "189748" {
		t.Errorf("Неверный ID второй карточки: %s", items[1].ExternalID)
	}

	if items[2].ExternalID != "188500" {
		t.Errorf("Неверный ID третьей карточки: %s", items[2].ExternalID)
	}

	if items[0].Spheres != "Производство" {
		t.Errorf("Неверная сфера деятельности: %s", items[0].Spheres)
	}

	if items[1].Spheres != "Торговля" {
		t.Errorf("Неверная сфера деятельности: %s", items[1].Spheres)
	}

	if items[2].Spheres != "Экспорт" {
		t.Errorf("Неверная сфера деятельности: %s", items[2].Spheres)
	}

}

func TestToCatalogOpportunity(t *testing.T) {
	item := Opportunity{
		ExternalID: "191644",
		Title:      "Субсидия для малого бизнеса",
		SourceURL:  "https://investrb.ru/ru/measures/191644/",
		Spheres:    "Производство",
	}

	result, err := ToCatalogOpportunity(item, 2)
	if err != nil {
		t.Fatalf("Ошибка преобразования карточки: %v", err)
	}

	if result.ExternalID != "191644" {
		t.Errorf("Неверный ExternalID: %s", result.ExternalID)
	}

	if result.Kind != "support" {
		t.Errorf("Неверный Kind: %s", result.Kind)
	}

	if result.Status != "unknown" {
		t.Errorf("Неверный Status: %s", result.Status)
	}

	if result.SourceID != 2 {
		t.Errorf("Неверный SourceID: %d", result.SourceID)
	}

	if result.CategoryCode != "other_support" {
		t.Errorf("Неверный CategoryCode: %s", result.CategoryCode)
	}

	if result.LastSeenAt.IsZero() || result.UpdatedAt.IsZero() {
		t.Error("Временные метки не должны быть пустыми")
	}

	if len(result.RawData) == 0 {
		t.Error("Исходные данные RawData не должны быть пустыми")
	}
}

func TestParseMeasureDetails(t *testing.T) {
	html, err := os.ReadFile("testdata/details/measure.html")
	if err != nil {
		t.Fatalf("не удалось прочитать HTML-файл: %v", err)
	}

	details, err := ParseMeasureDetails(string(html))
	if err != nil {
		t.Fatalf("ошибка парсинга деталей: %v", err)
	}

	if details.Title != "Субсидия для малого бизнеса" {
		t.Errorf("неверное название: %s", details.Title)
	}

	if details.Description == "" {
		t.Error("описание не найдено")
	}

	if details.Conditions == "" {
		t.Error("условия предоставления не найдены")
	}

	if details.Recipients == "" {
		t.Error("получатели не найдены")
	}

	if details.Requirements == "" {
		t.Error("требования не найдены")
	}

	if details.ApplicationProcedure == "" {
		t.Error("порядок получения поддержки не найден")
	}

	if details.Documents == "" {
		t.Error("документы не найдены")
	}

	if details.LegalBasis == "" {
		t.Error("правовая основа не найдена")
	}
}

func TestToSupportDetails(t *testing.T) {
	item := Opportunity{
		Details: &MeasureDetails{
			Recipients:           "Субъекты МСП",
			Conditions:           "Регистрация в Башкортостане",
			Requirements:         "Отсутствие налоговой задолженности",
			ApplicationProcedure: "Подать заявку",
			Documents:            "Заявление",
			LegalBasis:           "Нормативный акт",
		},
	}

	details, err := ToSupportDetails(item)
	if err != nil {
		t.Fatalf("ошибка преобразования: %v", err)
	}

	if details.Recipients == nil || *details.Recipients != "Субъекты МСП" {
		t.Error("неверно преобразованы получатели")
	}

	if details.Conditions == nil || *details.Conditions != "Регистрация в Башкортостане" {
		t.Error("неверно преобразованы условия")
	}

	if details.Requirements == nil {
		t.Error("неверно преобразованы требования")
	}

	if details.ApplicationProcedure == nil {
		t.Error("неверно преобразован порядок получения")
	}

	if details.Documents == nil {
		t.Error("неверно преобразованы документы")
	}

	if details.LegalBasis == nil {
		t.Error("неверно преобразована правовая основа")
	}
}

func TestExtractTextPreservesParagraphsAndLists(t *testing.T) {
	html := `
	<div id="test">
		<p>Первый абзац</p>
		<p>Второй абзац</p>
		<ul>
			<li>Первый пункт</li>
			<li>Второй пункт</li>
		</ul>
	</div>
	`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("ошибка чтения HTML: %v", err)
	}

	result := extractText(doc, "#test")

	expected := "Первый абзац\nВторой абзац\nПервый пункт\nВторой пункт"

	if result != expected {
		t.Errorf("ожидалось:\n%s\nполучено:\n%s", expected, result)
	}
}

func TestMeasureRequiresExplicitTotalLimit(t *testing.T) {
	const heading = `<h1>Субсидия</h1><div id="sf-support-measures-SHORT_DESCRIPTION">`
	recognized, err := ParseMeasureDetails(heading + `<p>Размер субсидии&nbsp;не может превышать
	20 млн. рублей на одного получателя субсидии.</p><p>Лизинговый платёж — не более 5 млн. рублей.</p></div>`)
	if err != nil || recognized.AmountMax == nil || *recognized.AmountMax != 20000000 || recognized.ApplicationStatus != "" {
		t.Fatalf("explicit subsidy cap: %+v %v", recognized, err)
	}
	unknown, err := ParseMeasureDetails(heading + `<p>Лизинговый платёж — не более 5 млн. рублей.</p></div>`)
	if err != nil || unknown.AmountMax != nil {
		t.Fatalf("component amount should not become total: %+v %v", unknown, err)
	}
}
