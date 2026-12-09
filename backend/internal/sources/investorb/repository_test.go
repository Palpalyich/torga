package investrb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"torga/backend/internal/catalog"
	"torga/backend/internal/database"
)

func TestSaveWithDetailsToPostgres(t *testing.T) {
	// Загружаем настройки из .env.
	if err := godotenv.Load("../../../.env"); err != nil {
		t.Skipf("Не удалось загрузить .env: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx)
	if err != nil {
		t.Fatalf("Не удалось подключиться к PostgreSQL: %v", err)
	}
	defer db.Close()

	// Проверяем наличие источника ИнвестРБ.
	var sourceID int16
	err = db.QueryRow(ctx,
		`SELECT id FROM sources WHERE code = $1`,
		SourceCode,
	).Scan(&sourceID)
	if err != nil {
		t.Fatalf("Источник ИнвестРБ не найден: %v", err)
	}

	// Создаём тестовую карточку.
	item := catalog.Opportunity{
		ID:         uuid.NewString(),
		SourceID:   sourceID,
		CategoryID: CategoryIDForSupportType("692"),
		ExternalID: "test-" + uuid.NewString(),
		Kind:       "support",
		Title:      "Тестовая мера поддержки",
		Status:     "unknown",
		SourceURL:  "https://investrb.ru/",
		LastSeenAt: time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	supportType := "692"
	details := catalog.SupportDetails{
		SupportType: &supportType,
		Industries:  []string{},
	}

	repo := NewRepository(db)

	if err := repo.SaveWithDetails(ctx, item, details); err != nil {
		t.Fatalf("Не удалось сохранить тестовую карточку: %v", err)
	}

	// Проверяем сохранённое значение.
	var savedSupportType string
	err = db.QueryRow(ctx, `
		SELECT sd.support_type
		FROM support_details sd
		JOIN opportunities o ON o.id = sd.opportunity_id
		WHERE o.source_id = $1 AND o.external_id = $2
	`, sourceID, item.ExternalID).Scan(&savedSupportType)

	if err != nil {
		t.Fatalf("Не удалось прочитать сохранённую меру: %v", err)
	}

	if savedSupportType != "692" {
		t.Errorf("Сохранённый support_type = %q, ожидалось %q",
			savedSupportType, "692")
	}

	// Удаляем тестовую запись после проверки.
	_, err = db.Exec(ctx,
		`DELETE FROM opportunities WHERE source_id = $1 AND external_id = $2`,
		sourceID,
		item.ExternalID,
	)
	if err != nil {
		t.Errorf("Не удалось удалить тестовую запись: %v", err)
	}

	_ = os.Getenv("DB_HOST")
	_ = (*pgxpool.Pool)(nil)
}
