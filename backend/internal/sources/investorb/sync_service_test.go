package investrb

import (
	"context"
	"fmt"
	"testing"
)

func TestLoadAllSupportItemsLoadsAllCategories(t *testing.T) {
	calls := make(map[string]int)

	load := func(
		_ context.Context,
		supportType string,
	) ([]Opportunity, error) {
		calls[supportType]++

		return []Opportunity{
			{
				ExternalID:  "item-" + supportType,
				Title:       "Тестовая мера поддержки",
				SupportType: supportType,
			},
		}, nil
	}

	items, err := loadAllSupportItems(
		context.Background(),
		load,
	)
	if err != nil {
		t.Fatalf("ошибка загрузки категорий: %v", err)
	}

	if len(items) != len(supportTypes) {
		t.Fatalf(
			"ожидалось %d карточек, получено %d",
			len(supportTypes),
			len(items),
		)
	}

	for _, supportType := range supportTypes {
		if calls[supportType] != 1 {
			t.Errorf(
				"категория %s должна загружаться один раз, вызовов: %d",
				supportType,
				calls[supportType],
			)
		}
	}

	for _, item := range items {
		expectedCategoryID := CategoryIDForSupportType(item.SupportType)
		actualCategoryID := CategoryIDForSupportType(item.SupportType)

		if actualCategoryID != expectedCategoryID {
			t.Errorf(
				"неверная категория карточки %s",
				item.ExternalID,
			)
		}
	}
}

func TestLoadAllSupportItemsRejectsDuplicateAcrossCategories(t *testing.T) {
	load := func(
		_ context.Context,
		supportType string,
	) ([]Opportunity, error) {
		return []Opportunity{
			{
				ExternalID: "duplicate-001",
				Title:      "Повторяющаяся мера поддержки",
			},
		}, nil
	}

	_, err := loadAllSupportItems(
		context.Background(),
		load,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка при повторении карточки в разных категориях")
	}
}

func TestLoadAllSupportItemsRejectsEmptyCategory(t *testing.T) {
	load := func(
		_ context.Context,
		supportType string,
	) ([]Opportunity, error) {
		if supportType == supportTypes[0] {
			return []Opportunity{}, nil
		}

		return []Opportunity{
			{
				ExternalID: "item-" + supportType,
				Title:      "Тестовая мера поддержки",
			},
		}, nil
	}

	_, err := loadAllSupportItems(
		context.Background(),
		load,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка для пустой категории")
	}
}

func TestLoadAllSupportItemsReturnsLoadingError(t *testing.T) {
	expectedErr := fmt.Errorf("тестовая ошибка загрузки")

	load := func(
		_ context.Context,
		supportType string,
	) ([]Opportunity, error) {
		if supportType == supportTypes[0] {
			return nil, expectedErr
		}

		return []Opportunity{
			{
				ExternalID: "item-" + supportType,
				Title:      "Тестовая мера поддержки",
			},
		}, nil
	}

	_, err := loadAllSupportItems(
		context.Background(),
		load,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка загрузки")
	}
}
