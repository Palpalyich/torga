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
	return &Repository{db: db}
}

// Save оставляем для совместимости со старым кодом.
func (r *Repository) Save(
	ctx context.Context,
	item catalog.Opportunity,
) error {
	return r.SaveWithDetails(ctx, item, catalog.SupportDetails{
		Industries: []string{},
	})
}

// SaveWithDetails сохраняет карточку и подробности одной транзакцией.
func (r *Repository) SaveWithDetails(
	ctx context.Context,
	item catalog.Opportunity,
	details catalog.SupportDetails,
) error {
	_, err := r.SaveWithDetailsAndResult(ctx, item, details)
	return err
}

// SaveWithDetailsAndResult сохраняет карточку и возвращает признак новой записи.
func (r *Repository) SaveWithDetailsAndResult(
	ctx context.Context,
	item catalog.Opportunity,
	details catalog.SupportDetails,
) (bool, error) {
	if item.Kind != "support" {
		return false, fmt.Errorf(
			"ожидалась мера поддержки, получен тип %q",
			item.Kind,
		)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO opportunities (
			id, source_id, category_id, external_id, kind,
			title, description, region_code, city, status,
			source_status, source_url, published_at, deadline_at,
			raw_data, last_seen_at, updated_at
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
		RETURNING id, (xmax = 0) AS inserted
	`

	var savedID string
	var inserted bool

	err = tx.QueryRow(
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
	).Scan(&savedID, &inserted)

	if err != nil {
		return false, fmt.Errorf(
			"не удалось сохранить карточку %s: %w",
			item.ExternalID,
			err,
		)
	}

	detailsQuery := `
		INSERT INTO support_details (
			opportunity_id,
			support_type,
			amount_max,
			industries,
			recipients,
			conditions,
			requirements,
			application_procedure,
			documents,
			legal_basis,
			operator
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (opportunity_id)
		DO UPDATE SET
			support_type = COALESCE(EXCLUDED.support_type, support_details.support_type),
			amount_max = COALESCE(EXCLUDED.amount_max, support_details.amount_max),
			industries = CASE
				WHEN cardinality(EXCLUDED.industries) > 0
				THEN EXCLUDED.industries
				ELSE support_details.industries
			END,
			recipients = COALESCE(EXCLUDED.recipients, support_details.recipients),
			conditions = COALESCE(EXCLUDED.conditions, support_details.conditions),
			requirements = COALESCE(EXCLUDED.requirements, support_details.requirements),
			application_procedure = COALESCE(EXCLUDED.application_procedure, support_details.application_procedure),
			documents = COALESCE(EXCLUDED.documents, support_details.documents),
			legal_basis = COALESCE(EXCLUDED.legal_basis, support_details.legal_basis),
			operator = COALESCE(EXCLUDED.operator, support_details.operator)
	`

	_, err = tx.Exec(
		ctx,
		detailsQuery,
		savedID,
		details.SupportType,
		details.AmountMax,
		details.Industries,
		details.Recipients,
		details.Conditions,
		details.Requirements,
		details.ApplicationProcedure,
		details.Documents,
		details.LegalBasis,
		details.Operator,
	)

	if err != nil {
		return false, fmt.Errorf(
			"не удалось сохранить подробности меры %s: %w",
			item.ExternalID,
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf(
			"не удалось завершить сохранение %s: %w",
			item.ExternalID,
			err,
		)
	}

	return inserted, nil
}
