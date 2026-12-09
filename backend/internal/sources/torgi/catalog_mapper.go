package torgi

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"torga/backend/internal/catalog"
)

const (
	TorgiSourceID             int16 = 1
	DefaultPropertyCategoryID       = 5
	TorgiCatalogURL                 = "https://torgi.gov.ru/new/public/lots/reg"
)

func ToCatalogOpportunity(lot Lot) (catalog.Opportunity, error) {
	if strings.TrimSpace(lot.ExternalID) == "" {
		return catalog.Opportunity{}, fmt.Errorf("у лота отсутствует внешний ID")
	}

	if strings.TrimSpace(lot.Title) == "" {
		return catalog.Opportunity{}, fmt.Errorf("у лота отсутствует название")
	}

	now := time.Now().UTC()

	return catalog.Opportunity{
		ID:           uuid.NewString(),
		SourceID:     TorgiSourceID,
		CategoryID:   DefaultPropertyCategoryID,
		ExternalID:   lot.ExternalID,
		Kind:         "property",
		Title:        lot.Title,
		Description:  optionalString(lot.Description),
		RegionCode:   optionalString(lot.RegionCode),
		City:         nil,
		Status:       lot.Status,
		SourceStatus: optionalString(lot.SourceStatus),
		SourceURL:    TorgiCatalogURL,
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
