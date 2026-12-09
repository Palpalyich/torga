// Package recommendations contains deterministic, explainable matching rules.
package recommendations

import (
	"math"
	"strings"
	"time"
)

type Profile struct {
	LegalForm, Industry, Stage, Region, City, Transaction string
	Goals                                                 []string
	MonthlyBudget, PurchaseBudget, AreaMin, AreaMax       *float64
}
type Offer struct {
	Kind, Status, Region, City, Transaction, IntendedUse, Recipients, Industry string
	Price, MonthlyPrice, Area                                                  *float64
	Deadline                                                                   *time.Time
	VATStatus                                                                  string
}
type Reason struct {
	Code  string `json:"code"`
	State string `json:"state"`
	Text  string `json:"text"`
}
type Match struct {
	Score       *int     `json:"score"`
	Coverage    int      `json:"coverage"`
	Eligibility string   `json:"eligibility"`
	Reasons     []Reason `json:"reasons"`
}
type criterion struct {
	code, text string
	weight     int
	state      string
}

func ptr(v int) *int { return &v }
func containsFold(hay, needle string) bool {
	return needle != "" && strings.Contains(strings.ToLower(hay), strings.ToLower(needle))
}
func Evaluate(p Profile, o Offer, now time.Time) Match {
	if o.Status == "closed" || o.Status == "cancelled" || o.Status == "unavailable" || (o.Deadline != nil && o.Deadline.Before(now)) {
		return Match{Eligibility: "ineligible", Coverage: 0, Reasons: []Reason{{Code: "availability", State: "mismatched", Text: "Предложение закрыто или срок приёма истёк"}}}
	}
	cs := []criterion{}
	if o.Status == "published" || o.Status == "unknown" {
		cs = append(cs, criterion{code: "availability", text: "Статус приёма заявок требует уточнения", weight: 0, state: "unknown"})
	}
	add := func(code, text string, w int, state string) { cs = append(cs, criterion{code, text, w, state}) }
	if o.Kind == "property" {
		if p.City != "" {
			if o.City == "" {
				add("location", "Город предложения не указан", 25, "unknown")
			} else if strings.EqualFold(p.City, o.City) {
				add("location", "В выбранном городе", 25, "matched")
			} else {
				add("location", "Предложение находится в другом городе", 25, "mismatched")
			}
		}
		if p.Industry != "" {
			if o.IntendedUse == "" {
				add("intended_use", "Назначение имущества требует уточнения", 25, "unknown")
			} else if strings.EqualFold(p.LegalForm, "ip") && containsFold(o.IntendedUse, "нко") && (containsFold(o.IntendedUse, "уставн") || containsFold(o.IntendedUse, "социально ориент") || containsFold(o.IntendedUse, "только")) {
				add("intended_use", "Назначение ограничено деятельностью НКО", 25, "mismatched")
			} else if containsFold(o.IntendedUse, p.Industry) || containsFold(p.Industry, o.IntendedUse) {
				add("intended_use", "Назначение требует ручной проверки", 25, "unknown")
			} else {
				add("intended_use", "Назначение может не подходить бизнесу", 25, "unknown")
			}
		}
		if o.Transaction != "" && (p.Transaction != "" && p.Transaction != "any") {
			if strings.EqualFold(p.Transaction, o.Transaction) {
				add("transaction", "Совпадает тип сделки", 15, "matched")
			} else {
				add("transaction", "Не совпадает тип сделки", 15, "mismatched")
			}
		}
		budget := p.MonthlyBudget
		if o.Transaction == "sale" {
			budget = p.PurchaseBudget
		}
		if budget != nil {
			price := o.MonthlyPrice
			if o.Transaction == "sale" {
				price = o.Price
			}
			if price == nil {
				add("budget", "Цена не указана или её период неизвестен", 20, "unknown")
			} else if *price <= *budget {
				state := "matched"
				text := "Начальная цена в пределах бюджета"
				if o.VATStatus == "unknown" {
					state = "unknown"
					text = "Цена в пределах бюджета, НДС требует уточнения"
				}
				add("budget", text, 20, state)
			} else {
				add("budget", "Начальная цена выше бюджета", 20, "mismatched")
			}
		}
		if p.AreaMin != nil || p.AreaMax != nil {
			if o.Area == nil {
				add("area", "Площадь не указана", 15, "unknown")
			} else if (p.AreaMin == nil || *o.Area >= *p.AreaMin) && (p.AreaMax == nil || *o.Area <= *p.AreaMax) {
				add("area", "Площадь в выбранном диапазоне", 15, "matched")
			} else {
				add("area", "Площадь вне выбранного диапазона", 15, "mismatched")
			}
		}
	} else {
		if p.LegalForm != "" {
			if o.Recipients == "" {
				add("recipient", "Получатели требуют уточнения", 30, "unknown")
			} else if strings.EqualFold(p.LegalForm, "ip") && containsFold(o.Recipients, "только") && containsFold(o.Recipients, "нко") {
				add("recipient", "Программа предназначена только для НКО", 30, "mismatched")
			} else if strings.EqualFold(p.LegalForm, "nko") && containsFold(o.Recipients, "только") && containsFold(o.Recipients, "ип") {
				add("recipient", "Программа предназначена только для ИП", 30, "mismatched")
			} else if containsFold(o.Recipients, p.LegalForm) {
				add("recipient", "Форма получателя указана в условиях", 30, "matched")
			} else {
				add("recipient", "Форма получателя может не подходить", 30, "unknown")
			}
		}
		if p.Industry != "" {
			if o.Industry == "" {
				add("industry", "Отраслевые ограничения не определены", 25, "unknown")
			} else if containsFold(o.Industry, p.Industry) {
				add("industry", "Отрасль указана среди направлений поддержки", 25, "matched")
			} else {
				add("industry", "Отраслевое соответствие требует проверки", 25, "unknown")
			}
		}
		if len(p.Goals) > 0 {
			add("goal", "Цель поддержки требует сопоставления с условиями программы", 20, "unknown")
		}
		if p.Stage != "" {
			add("stage", "Ограничения по стадии бизнеса требуют проверки", 15, "unknown")
		}
		if p.Region != "" {
			if o.Region == "" {
				add("territory", "Территория действия не указана", 10, "unknown")
			} else if p.Region == o.Region {
				add("territory", "Совпадает регион", 10, "matched")
			} else {
				add("territory", "Другой регион действия", 10, "mismatched")
			}
		}
	}
	total, known, matched := 0, 0, 0
	reasons := make([]Reason, 0, len(cs))
	hasMismatch, hasUnknown := false, false
	for _, c := range cs {
		total += c.weight
		if c.state != "unknown" {
			known += c.weight
		}
		if c.state == "matched" {
			matched += c.weight
		}
		if c.state == "mismatched" {
			hasMismatch = true
		}
		if c.state == "unknown" {
			hasUnknown = true
		}
		reasons = append(reasons, Reason{c.code, c.state, c.text})
	}
	coverage := 0
	var score *int
	if total > 0 {
		coverage = int(math.Round(100 * float64(known) / float64(total)))
	}
	if total > 0 && known > 0 {
		score = ptr(int(math.Round(100 * float64(matched) / float64(total))))
	}
	eligibility := "needs_review"
	if hasMismatch {
		eligibility = "ineligible"
	} else if !hasUnknown && len(cs) > 0 {
		eligibility = "eligible"
	}
	return Match{Score: score, Coverage: coverage, Eligibility: eligibility, Reasons: reasons}
}
