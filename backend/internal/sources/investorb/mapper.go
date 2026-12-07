package investrb

import (
	"encoding/json"
	"time"

	"torga/backend/internal/catalog"

	"github.com/google/uuid"
)

const SourceCode = "investrb"

func ToCatalogOpportunity(
	item Opportunity,
	sourceID int16,
	categoryID int,
) (catalog.Opportunity, error) {
	now := time.Now().UTC()

	rawData, err := json.Marshal(item)
	if err != nil {
		return catalog.Opportunity{}, err
	}

	return catalog.Opportunity{
		ID:          uuid.NewString(),
		SourceID:    sourceID,
		CategoryID:  categoryID,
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

func descriptionFromDetails(details *MeasureDetails) *string {

	if details == nil || details.Description == "" {
		return nil
	}

	return &details.Description
}

func ToSupportDetails(item Opportunity) (catalog.SupportDetails, error) {
	details := catalog.SupportDetails{}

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

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
