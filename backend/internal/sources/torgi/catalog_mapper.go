package torgi

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"torga/backend/internal/catalog"
)

const SourceCode = "torgi"

func ToCatalogOpportunity(lot Lot) (catalog.Opportunity, error) {
	if strings.TrimSpace(lot.ExternalID) == "" {
		return catalog.Opportunity{}, fmt.Errorf("у лота отсутствует внешний ID")
	}

	if strings.TrimSpace(lot.Title) == "" {
		return catalog.Opportunity{}, fmt.Errorf("у лота отсутствует название")
	}

	now := time.Now().UTC()
	category := lot.CategoryCode
	if category == "" {
		category = "other_property"
	}

	return catalog.Opportunity{
		ID:           uuid.NewString(),
		CategoryCode: category,
		ExternalID:   lot.ExternalID,
		Kind:         "property",
		Title:        lot.Title,
		Description:  optionalString(lot.Description),
		RegionCode:   optionalString(lot.RegionCode),
		City:         optionalString(lot.City),
		Status:       lot.Status,
		SourceStatus: optionalString(lot.SourceStatus),
		SourceURL:    "https://torgi.gov.ru/new/public/lots/lot/" + url.PathEscape(lot.ExternalID),
		PublishedAt:  lot.PublishedAt,
		DeadlineAt:   lot.DeadlineAt,
		RawData:      lot.RawData,
		LastSeenAt:   now,
		UpdatedAt:    now,
	}, nil
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
