package syncer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"torga/backend/internal/database"
)

func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("не удалось загрузить .env: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx)
	if err != nil {
		t.Fatalf("не удалось подключиться к PostgreSQL: %v", err)
	}

	repo := NewRepository(db)

	t.Cleanup(func() {
		db.Close()
	})

	return repo
}

func cleanupTestRun(t *testing.T, repo *Repository, id int64) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := repo.db.Exec(ctx,
			`DELETE FROM sync_runs WHERE id = $1`,
			id,
		)
		if err != nil {
			t.Errorf("не удалось удалить тестовую запись: %v", err)
		}
	})
}

func TestStart(t *testing.T) {
	repo := newTestRepository(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, err := repo.Start(ctx, 2, "test_syncer_start")
	if err != nil {
		t.Fatalf("Start вернул ошибку: %v", err)
	}

	cleanupTestRun(t, repo, id)

	var sourceID int16
	var scope string
	var status string

	err = repo.db.QueryRow(ctx, `
		SELECT source_id, scope, status
		FROM sync_runs
		WHERE id = $1
	`, id).Scan(&sourceID, &scope, &status)

	if err != nil {
		t.Fatalf("не удалось прочитать запуск: %v", err)
	}

	if sourceID != 2 {
		t.Errorf("ожидался source_id 2, получен %d", sourceID)
	}

	if scope != "test_syncer_start" {
		t.Errorf("неожиданный scope: %s", scope)
	}

	if status != "running" {
		t.Errorf("ожидался статус running, получен %s", status)
	}
}

func TestComplete(t *testing.T) {
	repo := newTestRepository(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, err := repo.Start(ctx, 2, "test_syncer_complete")
	if err != nil {
		t.Fatalf("Start вернул ошибку: %v", err)
	}

	cleanupTestRun(t, repo, id)

	err = repo.Complete(ctx, id, "success", 3, 2, 1)
	if err != nil {
		t.Fatalf("Complete вернул ошибку: %v", err)
	}

	var status string
	var inserted int
	var updated int
	var skipped int
	var finishedAt *time.Time

	err = repo.db.QueryRow(ctx, `
		SELECT status, inserted_count, updated_count,
		       skipped_count, finished_at
		FROM sync_runs
		WHERE id = $1
	`, id).Scan(
		&status,
		&inserted,
		&updated,
		&skipped,
		&finishedAt,
	)

	if err != nil {
		t.Fatalf("не удалось прочитать результат: %v", err)
	}

	if status != "success" {
		t.Errorf("ожидался success, получен %s", status)
	}

	if inserted != 3 || updated != 2 || skipped != 1 {
		t.Errorf(
			"неверные счётчики: inserted=%d updated=%d skipped=%d",
			inserted,
			updated,
			skipped,
		)
	}

	if finishedAt == nil {
		t.Error("finished_at не должен быть NULL")
	}
}

func TestFail(t *testing.T) {
	repo := newTestRepository(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, err := repo.Start(ctx, 2, "test_syncer_fail")
	if err != nil {
		t.Fatalf("Start вернул ошибку: %v", err)
	}

	cleanupTestRun(t, repo, id)

	expectedError := errors.New("тестовая ошибка синхронизации")

	err = repo.Fail(ctx, id, expectedError, 1, 2, 3)
	if err != nil {
		t.Fatalf("Fail вернул ошибку: %v", err)
	}

	var status string
	var errorMessage string
	var inserted int
	var updated int
	var skipped int

	err = repo.db.QueryRow(ctx, `
		SELECT status, error_message, inserted_count,
		       updated_count, skipped_count
		FROM sync_runs
		WHERE id = $1
	`, id).Scan(
		&status,
		&errorMessage,
		&inserted,
		&updated,
		&skipped,
	)

	if err != nil {
		t.Fatalf("не удалось прочитать результат: %v", err)
	}

	if status != "failed" {
		t.Errorf("ожидался failed, получен %s", status)
	}

	if errorMessage != expectedError.Error() {
		t.Errorf("неверное описание ошибки: %s", errorMessage)
	}

	if inserted != 1 || updated != 2 || skipped != 3 {
		t.Errorf(
			"неверные счётчики: inserted=%d updated=%d skipped=%d",
			inserted,
			updated,
			skipped,
		)
	}
}
