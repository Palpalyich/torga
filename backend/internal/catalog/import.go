package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Upsert writes an opportunity in the same transaction as the source details.
func Upsert(ctx context.Context, tx pgx.Tx, item Opportunity) (id string, inserted bool, err error) {
	err = tx.QueryRow(ctx, `
		INSERT INTO opportunities (
		    id, source_id, category_id, external_id, kind, title, description,
		    region_code, city, status, source_status, source_url, published_at,
		    deadline_at, raw_data, last_seen_at, updated_at
		) VALUES ($1,$2,(SELECT id FROM categories WHERE code=$3 AND kind=$5),
		          $4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		ON CONFLICT (source_id,external_id) DO UPDATE SET
		    category_id=CASE WHEN $18 THEN opportunities.category_id ELSE EXCLUDED.category_id END,
		    title=EXCLUDED.title, description=EXCLUDED.description,
		    region_code=EXCLUDED.region_code, city=EXCLUDED.city, status=EXCLUDED.status,
		    source_status=EXCLUDED.source_status, source_url=EXCLUDED.source_url,
		    published_at=EXCLUDED.published_at, deadline_at=EXCLUDED.deadline_at,
		    raw_data=EXCLUDED.raw_data, last_seen_at=EXCLUDED.last_seen_at, updated_at=EXCLUDED.updated_at
		WHERE opportunities.kind=EXCLUDED.kind
		RETURNING id, (xmax=0)`,
		item.ID, item.SourceID, item.CategoryCode, item.ExternalID, item.Kind, item.Title,
		item.Description, item.RegionCode, item.City, item.Status, item.SourceStatus,
		item.SourceURL, item.PublishedAt, item.DeadlineAt, item.RawData, item.LastSeenAt, item.UpdatedAt, item.PreserveCategory,
	).Scan(&id, &inserted)
	if err != nil {
		return "", false, fmt.Errorf("upsert opportunity: %w", err)
	}
	return id, inserted, nil
}
