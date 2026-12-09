package syncer

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Start создаёт запись о начале синхронизации.
func (r *Repository) Start(
	ctx context.Context,
	sourceID int16,
	scope string,
) (int64, error) {
	var id int64

	err := r.db.QueryRow(ctx, `
		INSERT INTO sync_runs (
			source_id,
			scope,
			started_at,
			status
		)
		VALUES ($1, $2, $3, 'running')
		RETURNING id
	`, sourceID, scope, time.Now().UTC()).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("не удалось зарегистрировать запуск синхронизации: %w", err)
	}

	return id, nil
}

// Complete завершает синхронизацию успешно или частично.
func (r *Repository) Complete(
	ctx context.Context,
	id int64,
	status string,
	inserted int,
	updated int,
	skipped int,
) error {
	if status != "success" && status != "partial" {
		return fmt.Errorf("недопустимый статус завершения: %q", status)
	}

	if inserted < 0 || updated < 0 || skipped < 0 {
		return fmt.Errorf("счётчики синхронизации не могут быть отрицательными")
	}

	tag, err := r.db.Exec(ctx, `
		UPDATE sync_runs
		SET
			finished_at = $2,
			status = $3,
			inserted_count = $4,
			updated_count = $5,
			skipped_count = $6
		WHERE id = $1 AND status = 'running'
	`,
		id,
		time.Now().UTC(),
		status,
		inserted,
		updated,
		skipped,
	)

	if err != nil {
		return fmt.Errorf("не удалось завершить синхронизацию: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("запуск синхронизации %d не найден или уже завершён", id)
	}

	return nil
}

// Fail отмечает синхронизацию как неуспешную.
func (r *Repository) Fail(
	ctx context.Context,
	id int64,
	cause error,
	inserted int,
	updated int,
	skipped int,
) error {
	if cause == nil {
		return fmt.Errorf("необходимо указать причину ошибки")
	}

	if inserted < 0 || updated < 0 || skipped < 0 {
		return fmt.Errorf("счётчики синхронизации не могут быть отрицательными")
	}

	tag, err := r.db.Exec(ctx, `
		UPDATE sync_runs
		SET
			finished_at = $2,
			status = 'failed',
			inserted_count = $3,
			updated_count = $4,
			skipped_count = $5,
			error_message = $6
		WHERE id = $1 AND status = 'running'
	`,
		id,
		time.Now().UTC(),
		inserted,
		updated,
		skipped,
		cause.Error(),
	)

	if err != nil {
		return fmt.Errorf("не удалось записать ошибку синхронизации: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("запуск синхронизации %d не найден или уже завершён", id)
	}

	return nil
}
