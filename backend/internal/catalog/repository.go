package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetAll(ctx context.Context) ([]Opportunity, error) {
	query := `
		SELECT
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
		FROM opportunities
		ORDER BY updated_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить возможности: %w", err)
	}
	defer rows.Close()

	opportunities := make([]Opportunity, 0)

	for rows.Next() {
		var item Opportunity

		err := rows.Scan(
			&item.ID,
			&item.SourceID,
			&item.CategoryID,
			&item.ExternalID,
			&item.Kind,
			&item.Title,
			&item.Description,
			&item.RegionCode,
			&item.City,
			&item.Status,
			&item.SourceStatus,
			&item.SourceURL,
			&item.PublishedAt,
			&item.DeadlineAt,
			&item.RawData,
			&item.LastSeenAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения записи: %w", err)
		}

		opportunities = append(opportunities, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора записей: %w", err)
	}

	return opportunities, nil
}
