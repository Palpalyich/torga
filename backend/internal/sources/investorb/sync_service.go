package investrb

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	InvestRBSourceID  = int16(2)
	UnknownCategoryID = 15
)

// SyncCatalog загружает, преобразует и сохраняет карточки.
func SyncCatalog(ctx context.Context, db *pgxpool.Pool) error {
	items, err := LoadCatalog(ctx)
	if err != nil {
		return fmt.Errorf("ошибка загрузки каталога: %w", err)
	}

	repo := NewRepository(db)

	for _, item := range items {
		opportunity, err := ToCatalogOpportunity(
			item,
			InvestRBSourceID,
			UnknownCategoryID,
		)
		if err != nil {
			return fmt.Errorf(
				"ошибка преобразования карточки %s: %w",
				item.ExternalID,
				err,
			)
		}

		if err := repo.Save(ctx, opportunity); err != nil {
			return err
		}
	}

	return nil
}
