package investrb

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"torga/backend/internal/catalog"
)

const SourceCode = "investrb"

const UnknownSupportCategoryID = 15

// CategoryIDForSupportType определяет ID категории по коду TYPE_SUPPORT.
func CategoryIDForSupportType(supportType string) int {
	switch supportType {
	case "692":
		return 6
	case "694":
		return 7
	case "2990":
		return 8
	case "693":
		return 9
	case "679":
		return 10
	case "2987":
		return 11
	case "2988":
		return 12
	case "2989":
		return 13
	case "2991":
		return 14
	default:
		return UnknownSupportCategoryID
	}
}

// ToCatalogOpportunity преобразует карточку ИнвестРБ в модель каталога.
func ToCatalogOpportunity(
	item Opportunity,
	sourceID int16,
) (catalog.Opportunity, error) {
	now := time.Now().UTC()

	rawData, err := json.Marshal(item)
	if err != nil {
		return catalog.Opportunity{}, err
	}

	return catalog.Opportunity{
		ID:          uuid.NewString(),
		SourceID:    sourceID,
		CategoryID:  CategoryIDForSupportType(item.SupportType),
		ExternalID:  item.ExternalID,
		Kind:        "support",
		Title:       item.Title,
		Description: descriptionFromDetails(item.Details),
		Status:      "unknown",
		SourceURL:   item.SourceURL,
		RawData:     rawData,
		LastSeenAt:  now,
		UpdatedAt:   now,
	}, nil
}

// descriptionFromDetails возвращает описание меры поддержки.
func descriptionFromDetails(details *MeasureDetails) *string {
	if details == nil || details.Description == "" {
		return nil
	}

	return &details.Description
}

// ToSupportDetails преобразует подробности меры поддержки.
func ToSupportDetails(item Opportunity) (catalog.SupportDetails, error) {
	details := catalog.SupportDetails{
		SupportType: stringPointer(item.SupportType),
		Industries:  []string{},
	}

	if item.Details == nil {
		return details, nil
	}

	details.Recipients = stringPointer(item.Details.Recipients)
	details.Conditions = stringPointer(item.Details.Conditions)
	details.Requirements = stringPointer(item.Details.Requirements)
	details.ApplicationProcedure = stringPointer(item.Details.ApplicationProcedure)
	details.Documents = stringPointer(item.Details.Documents)
	details.LegalBasis = stringPointer(item.Details.LegalBasis)

	return details, nil
}

// stringPointer преобразует непустую строку в указатель.
func stringPointer(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
