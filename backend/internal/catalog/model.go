package catalog

import "time"

type Opportunity struct {
	ID               string     `json:"id"`
	SourceID         int16      `json:"source_id"`
	CategoryID       int        `json:"category_id"`
	CategoryCode     string     `json:"-"`
	PreserveCategory bool       `json:"-"`
	ExternalID       string     `json:"external_id"`
	Kind             string     `json:"kind"`
	Title            string     `json:"title"`
	Description      *string    `json:"description"`
	RegionCode       *string    `json:"region_code"`
	City             *string    `json:"city"`
	Status           string     `json:"status"`
	SourceStatus     *string    `json:"source_status"`
	SourceURL        string     `json:"source_url"`
	PublishedAt      *time.Time `json:"published_at"`
	DeadlineAt       *time.Time `json:"deadline_at"`
	RawData          []byte     `json:"raw_data"`
	LastSeenAt       time.Time  `json:"last_seen_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
