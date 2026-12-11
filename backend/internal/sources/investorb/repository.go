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

func (r *Repository) Save(ctx context.Context, item catalog.Opportunity) error {
	return r.SaveWithDetails(ctx, item, catalog.SupportDetails{})
}

func (r *Repository) SaveWithDetails(ctx context.Context, item catalog.Opportunity, details catalog.SupportDetails) error {
	_, err := r.SaveWithDetailsAndResult(ctx, item, details)
	return err
}

func (r *Repository) SaveWithDetailsAndResult(ctx context.Context, item catalog.Opportunity, details catalog.SupportDetails) (bool, error) {
	if item.Kind != "support" {
		return false, fmt.Errorf("ожидалась мера поддержки, получен тип %q", item.Kind)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	id, inserted, err := catalog.Upsert(ctx, tx, item)
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO support_details(opportunity_id,support_type,amount_max,industries,recipients,conditions,
		    requirements,application_procedure,documents,legal_basis,operator,contacts,category_codes,territory)
		VALUES($1,$2,$3,coalesce($4,'{}'::text[]),$5,$6,$7,$8,$9,$10,$11,$12,coalesce($13,'{}'::text[]),$14)
		ON CONFLICT(opportunity_id) DO UPDATE SET
		    support_type=CASE WHEN $15 THEN support_details.support_type ELSE EXCLUDED.support_type END,
		    amount_max=EXCLUDED.amount_max,
		    industries=EXCLUDED.industries,recipients=EXCLUDED.recipients,conditions=EXCLUDED.conditions,
		    requirements=EXCLUDED.requirements,application_procedure=EXCLUDED.application_procedure,
		    documents=EXCLUDED.documents,legal_basis=EXCLUDED.legal_basis,operator=EXCLUDED.operator,
		    contacts=EXCLUDED.contacts,category_codes=CASE WHEN $15 THEN
		    ARRAY(SELECT DISTINCT code FROM unnest(support_details.category_codes || EXCLUDED.category_codes) code
		          WHERE code <> 'other_support' ORDER BY code)
		    ELSE EXCLUDED.category_codes END,territory=EXCLUDED.territory`,
		id, details.SupportType, details.AmountMax, details.Industries, details.Recipients, details.Conditions,
		details.Requirements, details.ApplicationProcedure, details.Documents, details.LegalBasis,
		details.Operator, details.Contacts, details.CategoryCodes, details.Territory, item.PreserveCategory,
	)
	if err != nil {
		return false, err
	}
	return inserted, tx.Commit(ctx)
}
