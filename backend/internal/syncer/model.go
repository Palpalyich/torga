package syncer

import "time"

type SyncRun struct {
	ID            int64      `json:"id"`
	SourceID      int16      `json:"source_id"`
	Scope         string     `json:"scope"`
	StartedAt     time.Time  `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	Status        string     `json:"status"`
	InsertedCount int        `json:"inserted_count"`
	UpdatedCount  int        `json:"updated_count"`
	SkippedCount  int        `json:"skipped_count"`
	ErrorMessage  *string    `json:"error_message"`
}
