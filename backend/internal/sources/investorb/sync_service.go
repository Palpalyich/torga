package investrb

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"torga/backend/internal/syncer"
)

const InvestRBSourceID = int16(2)

const investRBSourceScope = "all_support_types"

var supportTypes = []string{
	"692",
	"694",
	"2990",
	"693",
	"679",
	"2987",
	"2988",
	"2989",
	"2991",
}

func SyncCatalog(ctx context.Context, db *pgxpool.Pool) error {
	runRepo := syncer.NewRepository(db)

	runID, err := runRepo.Start(
		ctx,
		InvestRBSourceID,
		investRBSourceScope,
	)
	if err != nil {
		return fmt.Errorf("не удалось начать синхронизацию: %w", err)
	}

	var insertedCount int
	var updatedCount int

	fail := func(cause error) error {
		saveErr := runRepo.Fail(
			ctx,
			runID,
			cause,
			insertedCount,
			updatedCount,
			0,
		)

		if saveErr != nil {
			return fmt.Errorf(
				"%w; дополнительно не удалось записать ошибку синхронизации: %v",
				cause,
				saveErr,
			)
		}

		return cause
	}

	items, err := loadAllSupportItems(ctx, LoadCatalogBySupportType)
	if err != nil {
		return fail(fmt.Errorf("ошибка загрузки каталога ИнвестРБ: %w", err))
	}

	repo := NewRepository(db)

	for _, item := range items {
		opportunity, err := ToCatalogOpportunity(item, InvestRBSourceID)
		if err != nil {
			return fail(fmt.Errorf(
				"ошибка преобразования карточки %s: %w",
				item.ExternalID,
				err,
			))
		}

		details, err := ToSupportDetails(item)
		if err != nil {
			return fail(fmt.Errorf(
				"ошибка преобразования подробностей карточки %s: %w",
				item.ExternalID,
				err,
			))
		}

		inserted, err := repo.SaveWithDetailsAndResult(
			ctx,
			opportunity,
			details,
		)
		if err != nil {
			return fail(fmt.Errorf(
				"ошибка сохранения карточки %s: %w",
				item.ExternalID,
				err,
			))
		}

		if inserted {
			insertedCount++
		} else {
			updatedCount++
		}
	}

	if err := runRepo.Complete(
		ctx,
		runID,
		"success",
		insertedCount,
		updatedCount,
		0,
	); err != nil {
		return fmt.Errorf("карточки сохранены, но не удалось завершить запись синхронизации: %w", err)
	}

	return nil
}

type supportCatalogLoader func(context.Context, string) ([]Opportunity, error)

func loadAllSupportItems(
	ctx context.Context,
	load supportCatalogLoader,
) ([]Opportunity, error) {
	var allItems []Opportunity

	seenItems := make(map[string]string)

	for _, supportType := range supportTypes {
		items, err := load(ctx, supportType)
		if err != nil {
			return nil, fmt.Errorf(
				"ошибка загрузки категории %s: %w",
				supportType,
				err,
			)
		}

		if len(items) == 0 {
			return nil, fmt.Errorf(
				"категория %s вернула пустой список",
				supportType,
			)
		}

		for _, item := range items {
			if item.ExternalID == "" {
				return nil, fmt.Errorf(
					"категория %s содержит карточку без внешнего ID",
					supportType,
				)
			}

			previousType, exists := seenItems[item.ExternalID]
			if exists {
				if previousType != supportType {
					return nil, fmt.Errorf(
						"карточка %s найдена в нескольких категориях: %s и %s",
						item.ExternalID,
						previousType,
						supportType,
					)
				}

				continue
			}

			item.SupportType = supportType
			seenItems[item.ExternalID] = supportType
			allItems = append(allItems, item)
		}
	}

	return allItems, nil
}
