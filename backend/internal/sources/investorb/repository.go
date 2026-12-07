package investrb

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"torga/backend/internal/catalog"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Save(
	ctx context.Context,
	item catalog.Opportunity,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO opportunities (
			id,
			source_id,
			category_id,
			external_id,
			kind,
			title,
			description,
			region_code,
			city,
			status,
			source_status,
			source_url,
			published_at,
			deadline_at,
			raw_data,
			last_seen_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17
		)
		ON CONFLICT (source_id, external_id)
		DO UPDATE SET
			category_id = EXCLUDED.category_id,
			title = EXCLUDED.title,
			description = COALESCE(EXCLUDED.description, opportunities.description),
			region_code = COALESCE(EXCLUDED.region_code, opportunities.region_code),
			city = COALESCE(EXCLUDED.city, opportunities.city),
			status = CASE
				WHEN EXCLUDED.status = 'unknown'
				THEN opportunities.status
				ELSE EXCLUDED.status
			END,
			source_status = COALESCE(EXCLUDED.source_status, opportunities.source_status),
			source_url = EXCLUDED.source_url,
			published_at = COALESCE(EXCLUDED.published_at, opportunities.published_at),
			deadline_at = COALESCE(EXCLUDED.deadline_at, opportunities.deadline_at),
			raw_data = COALESCE(EXCLUDED.raw_data, opportunities.raw_data),
			last_seen_at = EXCLUDED.last_seen_at,
			updated_at = EXCLUDED.updated_at
	`

	_, err = tx.Exec(
		ctx,
		query,
		item.ID,
		item.SourceID,
		item.CategoryID,
		item.ExternalID,
		item.Kind,
		item.Title,
		item.Description,
		item.RegionCode,
		item.City,
		item.Status,
		item.SourceStatus,
		item.SourceURL,
		item.PublishedAt,
		item.DeadlineAt,
		item.RawData,
		item.LastSeenAt,
		item.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf(
			"не удалось сохранить карточку %s: %w",
			item.ExternalID,
			err,
		)
	}

	if item.Kind == "support" {
		_, err = tx.Exec(
			ctx,
			`
				INSERT INTO support_details (opportunity_id)
				VALUES ($1)
				ON CONFLICT (opportunity_id) DO NOTHING
			`,
			item.ID,
		)

		if err != nil {
			return fmt.Errorf(
				"не удалось сохранить подробности меры поддержки %s: %w",
				item.ExternalID,
				err,
			)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"не удалось завершить сохранение карточки %s: %w",
			item.ExternalID,
			err,
		)
	}

	return nil
}
