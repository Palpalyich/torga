package investrb

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"torga/backend/internal/catalog"
)

const SourceCode = "investrb"

var categoryCodes = map[string]string{
	"692": "grant", "694": "tax_benefit", "2990": "rent_benefit",
	"693": "credit_guarantee", "679": "consulting", "2987": "training",
	"2988": "leasing", "2989": "export", "2991": "certification",
}

func CategoryCodeForSupportType(code string) string {
	if category, ok := categoryCodes[code]; ok {
		return category
	}
	return "other_support"
}

func ToCatalogOpportunity(item Opportunity, sourceID int16) (catalog.Opportunity, error) {
	now := time.Now().UTC()
	rawData, err := json.Marshal(item)
	if err != nil {
		return catalog.Opportunity{}, err
	}
	out := catalog.Opportunity{
		ID: uuid.NewString(), SourceID: sourceID, CategoryCode: CategoryCodeForSupportType(item.SupportType),
		PreserveCategory: item.PartialCatalog,
		ExternalID:       item.ExternalID, Kind: "support", Title: item.Title, Status: "unknown",
		SourceURL: item.SourceURL, RawData: rawData, LastSeenAt: now, UpdatedAt: now,
	}
	if item.Details != nil {
		if item.Details.Title != "" {
			out.Title = item.Details.Title
		}
		out.Description = stringPointer(item.Details.Description)
		out.SourceStatus = stringPointer(item.Details.ApplicationStatus)
		switch strings.ToLower(item.Details.ApplicationStatus) {
		case "приём заявок открыт", "прием заявок открыт", "идёт приём заявок", "идет прием заявок":
			out.Status = "open"
		case "приём заявок завершён", "прием заявок завершен", "приём заявок закрыт", "прием заявок закрыт":
			out.Status = "closed"
		}
		if strings.EqualFold(item.Details.Territory, "Республика Башкортостан") {
			out.RegionCode = stringPointer("02")
		}
	}
	return out, nil
}

func ToSupportDetails(item Opportunity) (catalog.SupportDetails, error) {
	industries := item.Industries
	if industries == nil {
		industries = []string{}
	}
	categories := []string{}
	for _, sourceCode := range item.SupportTypes {
		categories = append(categories, CategoryCodeForSupportType(sourceCode))
	}
	if len(categories) == 0 {
		categories = append(categories, CategoryCodeForSupportType(item.SupportType))
	}
	out := catalog.SupportDetails{
		SupportType: stringPointer(item.SupportType), Industries: industries, CategoryCodes: categories,
	}
	if d := item.Details; d != nil {
		out.Recipients = stringPointer(d.Recipients)
		out.Conditions = stringPointer(d.Conditions)
		out.Requirements = stringPointer(d.Requirements)
		out.ApplicationProcedure = stringPointer(d.ApplicationProcedure)
		out.Documents = stringPointer(d.Documents)
		out.LegalBasis = stringPointer(d.LegalBasis)
		out.Operator = stringPointer(d.Operator)
		out.Contacts = d.Contacts
		out.Territory = stringPointer(d.Territory)
		out.AmountMax = d.AmountMax
	}
	return out, nil
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
