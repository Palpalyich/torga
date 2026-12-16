// Package recommendations contains deterministic, explainable matching rules.
package recommendations

import (
	"math"
	"strings"
	"time"
	"unicode"
)

type Profile struct {
	LegalForm, Industry, Stage, Region, City, Transaction string
	Goals                                                 []string
	MonthlyBudget, PurchaseBudget, AreaMin, AreaMax       *float64
}

type Offer struct {
	Kind, Status, Region, City, Transaction   string
	IntendedUse, Restrictions                 string
	Recipients, Industry, SupportType         string
	Category                                  string
	Industries, BusinessStages, CategoryCodes []string
	Price, MonthlyPrice, Area                 *float64
	Deadline                                  *time.Time
	VATStatus, Currency                       string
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

func intPtr(v int) *int { return &v }

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func containsAny(hay string, needles ...string) bool {
	h := normalize(hay)
	for _, n := range needles {
		if n != "" && strings.Contains(h, normalize(n)) {
			return true
		}
	}
	return false
}

func industryTerms(code string) []string {
	switch normalize(code) {
	case "trade services", "trade", "торговля", "торговля услуги":
		return []string{"торгов", "розничн", "оптов", "магазин", "общественное питание", "услуг", "сервис"}
	case "agriculture", "сельское хозяйство", "сельхоз":
		return []string{"сельск", "сельхоз", "фермер", "растениевод", "животновод", "аграр"}
	case "manufacturing", "производство":
		return []string{"производств", "промышлен", "изготовлен"}
	case "light industry", "легкая промышленность":
		return []string{"легкая промышлен", "текстил", "швейн", "одежд", "обув"}
	case "forestry", "лесное хозяйство":
		return []string{"лесн", "лесозаготов", "деревообработ"}
	case "tourism", "туризм":
		return []string{"туризм", "гостиниц", "гостинич", "экскурс", "турист"}
	case "it", "информационные технологии":
		return []string{"информационн", "it ", "разработк программ", "программирован", "цифров"}
	case "culture", "культура":
		return []string{"культур", "искусств", "творческ"}
	case "construction", "строительство":
		return []string{"строитель", "ремонт", "монтаж"}
	case "transport", "транспорт":
		return []string{"транспорт", "перевоз", "логист"}
	case "housing services", "жкх":
		return []string{"жилищ", "коммунальн", "жкх", "благоустройств"}
	default:
		return []string{normalize(code)}
	}
}

func industryMatches(code, text string, values []string) bool {
	terms := industryTerms(code)
	if len(terms) == 0 || normalize(code) == "" {
		return false
	}
	for _, value := range append(append([]string{}, values...), text) {
		n := normalize(value)
		for _, term := range terms {
			t := normalize(term)
			if t != "" && strings.Contains(n, t) {
				return true
			}
		}
	}
	// Some source adapters already provide the canonical industry code.
	for _, value := range values {
		if normalize(value) == normalize(code) {
			return true
		}
	}
	return false
}

func hasToken(hay, token string) bool {
	for _, part := range strings.Fields(normalize(hay)) {
		if part == normalize(token) {
			return true
		}
	}
	return false
}

func legalFormTerms(form string) []string {
	switch normalize(form) {
	case "ip", "ип", "индивидуальный предприниматель":
		return []string{"ип", "индивидуальный предприниматель"}
	case "company", "ооо", "организация", "юридическое лицо":
		return []string{"ооо", "ао", "юридическое лицо", "юридические лица"}
	case "self employed", "самозанятый":
		return []string{"самозанят"}
	case "nko", "нко", "некоммерческая организация":
		return []string{"нко", "некоммерческ организац"}
	case "farm", "крестьянское фермерское хозяйство", "кфх":
		return []string{"кфх", "крестьянск фермерск хозяйств"}
	case "individual", "физическое лицо":
		return []string{"физическ лицо", "граждан"}
	default:
		return nil
	}
}

func recipientState(form, recipients string) (string, string) {
	if normalize(form) == "" {
		return "unknown", "Форма получателя не указана в профиле"
	}
	if strings.TrimSpace(recipients) == "" {
		return "unknown", "Получатели меры поддержки не указаны"
	}
	terms := legalFormTerms(form)
	if len(terms) == 0 {
		return "unknown", "Условия для этой формы бизнеса требуют проверки"
	}
	r := normalize(recipients)
	// Resolve explicit exclusive forms before generic token matching.
	if state, reason, ok := exclusiveRecipient(form, r); ok {
		return state, reason
	}
	if containsAny(r, "некоммерческ", "социально ориентирован", "за исключением", "кроме ") || hasToken(r, "нко") {
		return "unknown", "Состав получателей и исключения требуют проверки"
	}
	for _, term := range terms {
		matched := false
		if !strings.Contains(term, " ") && len([]rune(term)) <= 3 {
			matched = hasToken(r, term)
		} else {
			matched = strings.Contains(r, normalize(term))
		}
		if matched {
			return "matched", "Форма бизнеса указана среди получателей поддержки"
		}
	}
	restricted := containsAny(r, "только", "исключительно")
	otherFormExplicit := false
	switch normalize(form) {
	case "ip", "ип", "индивидуальный предприниматель":
		otherFormExplicit = containsAny(r, "нко", "некоммерческ организац", "юридическ лиц", "ооо", "акционерн обществ", "самозанят", "кфх", "фермерск хозяйств")
	case "company", "ооо", "организация", "юридическое лицо":
		otherFormExplicit = hasToken(r, "ип") || containsAny(r, "индивидуальн предпринимател", "самозанят", "нко", "некоммерческ организац", "кфх", "фермерск хозяйств")
	case "self employed", "самозанятый":
		otherFormExplicit = hasToken(r, "ип") || containsAny(r, "индивидуальн предпринимател", "юридическ лиц", "ооо", "нко", "кфх")
	case "nko", "нко", "некоммерческая организация":
		otherFormExplicit = hasToken(r, "ип") || containsAny(r, "индивидуальн предпринимател", "только юридическ лиц", "только коммерческ организац", "самозанят", "кфх")
	case "farm", "крестьянское фермерское хозяйство", "кфх":
		otherFormExplicit = hasToken(r, "ип") || containsAny(r, "индивидуальн предпринимател", "юридическ лиц", "ооо", "нко", "самозанят")
	}
	if restricted && otherFormExplicit {
		return "mismatched", "Условия программы ограничивают круг получателей другой формой бизнеса"
	}
	return "unknown", "Совместимость формы бизнеса с получателями требует проверки"
}

func supportGoalMatches(goals []string, offer Offer) (bool, bool) {
	if len(goals) == 0 {
		return true, false
	}
	text := normalize(offer.SupportType + " " + offer.Category + " " + strings.Join(offer.CategoryCodes, " "))
	finance := containsAny(text, "grant", "субсид", "грант", "subsidy", "loan", "microloan",
		"льготн заем", "микрозаем", "налогов льгот", "tax benefit", "financial support",
		"финансов", "credit guarantee", "leasing", "rent benefit", "лизинг")
	knownOfferType := containsAny(text,
		"export", "экспорт", "consulting", "консультац", "консалт", "certification",
		"training", "обучен", "образован", "семинар", "повышен квалификац") || finance
	for _, goal := range goals {
		switch normalize(goal) {
		case "financial support":
			if finance {
				return true, true
			}
		case "export":
			if containsAny(text, "export", "экспорт", "внешнеэконом", "экспортн") {
				return true, true
			}
		case "consulting":
			if containsAny(text, "consulting", "консультац", "консалт", "сопровожд") {
				return true, true
			}
		case "training":
			if containsAny(text, "training", "обучен", "образован", "семинар", "повышен квалификац") {
				return true, true
			}
		case "rent property", "buy property", "land":
			// Ignore property-only goals while checking other selected goals.
		}
	}
	return false, knownOfferType
}

func propertyGoalMatches(goals []string, offer Offer) (bool, bool) {
	if len(goals) == 0 {
		return true, false
	}
	knownMismatch := false
	for _, goal := range goals {
		switch normalize(goal) {
		case "rent property":
			if offer.Transaction == "rent" {
				return true, true
			}
			if offer.Transaction != "" {
				knownMismatch = true
			}
		case "buy property":
			if offer.Transaction == "sale" {
				return true, true
			}
			if offer.Transaction != "" {
				knownMismatch = true
			}
		case "land":
			if containsAny(offer.Category, "land", "земель") {
				return true, true
			}
			if offer.Category != "" {
				knownMismatch = true
			}
		case "financial support", "export", "consulting", "training":
			// A support-only goal does not match a property offer.
			knownMismatch = true
		}
	}
	return false, knownMismatch
}

// MonthlyRent converts an explicitly monthly or yearly rental price into a
// monthly amount. Unknown/one-off periods deliberately return nil.
func MonthlyRent(price *float64, period string) *float64 {
	if price == nil {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "month":
		return price
	case "year":
		monthly := *price / 12
		return &monthly
	default:
		return nil
	}
}

func Evaluate(p Profile, o Offer, now time.Time) Match {
	reasons := make([]Reason, 0, 8)
	addReason := func(code, state, text string) {
		reasons = append(reasons, Reason{Code: code, State: state, Text: text})
	}

	status := normalize(o.Status)
	if status == "closed" || status == "cancelled" || status == "unavailable" || status == "stopped" ||
		(o.Deadline != nil && !o.Deadline.After(now)) {
		return Match{Eligibility: "ineligible", Coverage: 0, Reasons: []Reason{{
			Code: "availability", State: "mismatched", Text: "Предложение закрыто, недоступно или срок приёма истёк",
		}}}
	}

	hasMismatch, hasUnknown := false, false
	total, known, matched := 0, 0, 0
	add := func(code, text string, weight int, state string) {
		if weight > 0 {
			total += weight
			if state != "unknown" {
				known += weight
			}
			if state == "matched" {
				matched += weight
			}
		}
		if state == "mismatched" {
			hasMismatch = true
		}
		if state == "unknown" {
			hasUnknown = true
		}
		addReason(code, state, text)
	}

	if status != "open" {
		add("availability", "Статус приёма заявок требует уточнения", 0, "unknown")
	}

	if o.Kind == "property" {
		use := o.IntendedUse + " " + o.Restrictions
		nkoOnly := containsAny(use, "только для нко", "только социально ориентированных нко",
			"только для социально ориентированных некоммерческих организаций",
			"исключительно для некоммерческих организаций") ||
			(containsAny(use, "уставная деятельность", "уставной деятельности") && containsAny(use, "нко", "некоммерческ"))
		if nkoOnly {
			weight := 0
			if p.Industry != "" {
				weight = 25
			}
			switch p.LegalForm {
			case "":
				add("recipient", "Помещение только для НКО, форма заявителя не указана", weight, "unknown")
			case "nko":
				if containsAny(use, "социально ориентирован") {
					add("recipient", "Социальную ориентированность НКО нужно подтвердить", weight, "unknown")
				}
			default:
				add("recipient", "Имущество предназначено только для НКО", weight, "mismatched")
			}
		}
		if ok, applicable := propertyGoalMatches(p.Goals, o); applicable {
			if !ok {
				add("goal", "Тип недвижимости не соответствует выбранной цели бизнеса", 0, "mismatched")
			}
		}

		if p.City != "" || p.Region != "" {
			switch {
			case p.City != "" && o.City != "":
				if strings.EqualFold(strings.TrimSpace(p.City), strings.TrimSpace(o.City)) {
					add("location", "Предложение находится в выбранном городе", 25, "matched")
				} else {
					add("location", "Предложение находится в другом городе", 25, "mismatched")
				}
			case p.City != "" && o.City == "" && p.Region != "" && o.Region != "":
				if p.Region == o.Region {
					add("location", "Регион совпадает, город предложения не указан", 25, "unknown")
				} else {
					add("location", "Предложение находится в другом регионе", 25, "mismatched")
				}
			case p.Region != "" && o.Region != "":
				if p.Region == o.Region {
					add("location", "Совпадает регион", 25, "matched")
				} else {
					add("location", "Предложение находится в другом регионе", 25, "mismatched")
				}
			default:
				add("location", "Местоположение предложения указано не полностью", 25, "unknown")
			}
		}

		if p.Industry != "" && (!nkoOnly || p.LegalForm == "nko") {
			if strings.TrimSpace(o.IntendedUse) == "" && strings.TrimSpace(o.Restrictions) == "" {
				add("intended_use", "Назначение и ограничения имущества не указаны", 25, "unknown")
			} else if industryMatches(p.Industry, o.IntendedUse, nil) {
				add("intended_use", "Назначение имущества соответствует отрасли бизнеса", 25, "matched")
			} else {
				add("intended_use", "Совместимость назначения имущества с бизнесом требует проверки", 25, "unknown")
			}
		}

		if p.Transaction != "" && p.Transaction != "any" {
			if o.Transaction == "" {
				add("transaction", "Тип сделки в предложении не указан", 15, "unknown")
			} else if p.Transaction == o.Transaction {
				add("transaction", "Совпадает выбранный тип сделки", 15, "matched")
			} else {
				add("transaction", "Не совпадает выбранный тип сделки", 15, "mismatched")
			}
		}

		budget := p.MonthlyBudget
		price := o.MonthlyPrice
		if o.Transaction == "sale" {
			budget, price = p.PurchaseBudget, o.Price
		}
		if budget != nil {
			if o.Currency != "" && o.Currency != "RUB" {
				add("budget", "Валюта цены отличается от валюты бюджета", 20, "unknown")
			} else if price == nil {
				add("budget", "Цена не указана или период оплаты неизвестен", 20, "unknown")
			} else if *price <= 0 {
				add("budget", "Указана нулевая или неподтверждённая цена; требуется уточнение", 20, "unknown")
			} else if *price <= *budget {
				if o.VATStatus == "excluded" {
					add("budget", "Начальная цена в пределах бюджета без НДС; полная стоимость требует уточнения", 20, "unknown")
				} else if o.VATStatus == "" || o.VATStatus == "unknown" {
					add("budget", "Начальная цена в пределах бюджета, НДС требует уточнения", 20, "unknown")
				} else {
					add("budget", "Начальная цена в пределах бюджета", 20, "matched")
				}
			} else {
				add("budget", "Начальная цена выше указанного бюджета", 20, "mismatched")
			}
		}

		if p.AreaMin != nil || p.AreaMax != nil {
			if o.Area == nil {
				add("area", "Площадь объекта не указана", 15, "unknown")
			} else if (p.AreaMin == nil || *o.Area >= *p.AreaMin) && (p.AreaMax == nil || *o.Area <= *p.AreaMax) {
				add("area", "Площадь входит в выбранный диапазон", 15, "matched")
			} else {
				add("area", "Площадь не входит в выбранный диапазон", 15, "mismatched")
			}
		}
	} else if o.Kind == "support" {
		if ok, applicable := supportGoalMatches(p.Goals, o); applicable {
			if ok {
				add("goal", "Вид меры поддержки соответствует выбранной цели", 20, "matched")
			} else {
				add("goal", "Вид меры поддержки не соответствует выбранной цели", 20, "mismatched")
			}
		}

		if p.LegalForm != "" || strings.TrimSpace(o.Recipients) != "" {
			state, text := recipientState(p.LegalForm, o.Recipients)
			add("recipient", text, 30, state)
		}
		if p.Industry != "" {
			if len(o.Industries) == 0 && o.Industry == "" {
				add("industry", "Отраслевые ограничения программы не указаны", 25, "unknown")
			} else if industryMatches(p.Industry, o.Industry, o.Industries) {
				add("industry", "Отрасль бизнеса соответствует направлениям поддержки", 25, "matched")
			} else {
				add("industry", "Отраслевое соответствие требует проверки по условиям программы", 25, "unknown")
			}
		}
		if p.Stage != "" {
			if len(o.BusinessStages) == 0 {
				add("stage", "Ограничения по стадии бизнеса не структурированы", 15, "unknown")
			} else {
				found := false
				for _, stage := range o.BusinessStages {
					if strings.EqualFold(strings.TrimSpace(stage), strings.TrimSpace(p.Stage)) {
						found = true
						break
					}
				}
				if found {
					add("stage", "Стадия бизнеса входит в условия программы", 15, "matched")
				} else {
					add("stage", "Стадия бизнеса не входит в условия программы", 15, "mismatched")
				}
			}
		}
		if p.Region != "" {
			if o.Region == "" {
				add("territory", "Территория действия программы не указана", 10, "unknown")
			} else if p.Region == o.Region {
				add("territory", "Программа действует в выбранном регионе", 10, "matched")
			} else {
				add("territory", "Программа действует в другом регионе", 10, "mismatched")
			}
		}
	}

	coverage := 0
	var score *int
	if total > 0 {
		coverage = int(math.Round(100 * float64(known) / float64(total)))
	}
	if total > 0 && known > 0 {
		score = intPtr(int(math.Round(100 * float64(matched) / float64(total))))
	}
	eligibility := "needs_review"
	if hasMismatch {
		eligibility = "ineligible"
	} else if !hasUnknown && total > 0 {
		eligibility = "eligible"
	}
	return Match{Score: score, Coverage: coverage, Eligibility: eligibility, Reasons: reasons}
}

// A legal entity can also be a nonprofit. A profile has no social-status field.
func exclusiveRecipient(form, text string) (string, string, bool) {
	f := normalize(form)
	if f != "ip" && f != "company" && f != "nko" && f != "self employed" && f != "individual" {
		return "", "", false
	}
	allowed := false
	switch text {
	case "только нко", "только некоммерческие организации", "исключительно некоммерческие организации", "только для нко", "только для некоммерческих организаций":
		allowed = f == "nko"
	case "только социально ориентированные нко", "только социально ориентированные некоммерческие организации", "только для социально ориентированных нко":
		if f == "nko" {
			return "unknown", "Социальную ориентированность НКО нужно подтвердить", true
		}
	case "только юридические лица", "исключительно юридические лица", "только для юридических лиц":
		allowed = f == "company" || f == "nko"
	case "только ип", "только индивидуальные предприниматели":
		if f == "self employed" {
			return "unknown", "Статус ИП нужно подтвердить отдельно", true
		}
		allowed = f == "ip"
	default:
		return "", "", false
	}
	if allowed {
		return "matched", "Форма бизнеса указана среди получателей поддержки", true
	}
	return "mismatched", "Получатели ограничены другой организационной формой", true
}
