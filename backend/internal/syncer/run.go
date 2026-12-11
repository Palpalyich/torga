package syncer

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Result struct {
	ID                                 int64
	Status                             string
	Inserted, Updated, Skipped, Errors int
	problems                           map[string]int
}

func (r *Result) Record(problem string) {
	r.Errors++
	if r.problems == nil {
		r.problems = make(map[string]int)
	}
	r.problems[problem]++
}

func (r *Result) summary() string {
	parts := make([]string, 0, len(r.problems))
	for _, problem := range slices.Sorted(maps.Keys(r.problems)) {
		parts = append(parts, fmt.Sprintf("%s: %d", problem, r.problems[problem]))
	}
	return strings.Join(parts, ", ")
}

func (r *Result) Saved(inserted bool) {
	if inserted {
		r.Inserted++
	} else {
		r.Updated++
	}
}

type Import func(context.Context, int16, *Result) error

func Run(ctx context.Context, db *pgxpool.Pool, source, scope string, run Import) (Result, error) {
	var result Result
	conn, err := db.Acquire(ctx)
	if err != nil {
		return result, err
	}
	defer conn.Release()
	var id int16
	if err := conn.QueryRow(ctx, "SELECT id FROM sources WHERE code=$1", source).Scan(&id); err != nil {
		return result, err
	}
	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(617183402,$1::integer)", id).Scan(&locked); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = conn.Hijack().Close(cleanup)
		return result, err
	}
	if !locked {
		return result, fmt.Errorf("синхронизация %s уже выполняется", source)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(cleanup, "SELECT pg_advisory_unlock(617183402,$1::integer)", id); err != nil {
			_ = conn.Hijack().Close(cleanup)
		}
	}()

	if _, err := conn.Exec(ctx, `UPDATE sync_runs SET status='failed',finished_at=now(),
		error_count=error_count+1,error_message='Предыдущий процесс прерван'
		WHERE source_id=$1 AND status='running'`, id); err != nil {
		return result, err
	}
	repo := NewRepository(db)
	result.ID, err = repo.Start(ctx, id, scope)
	if err != nil {
		return result, err
	}
	importErr := run(ctx, id, &result)
	if importErr == nil {
		importErr = ctx.Err()
	}
	if importErr != nil && result.Errors == 0 {
		result.Record("прерванный запуск")
	}
	result.Status = "success"
	var summary *string
	if result.Errors > 0 {
		result.Status = "partial"
		if result.Inserted+result.Updated == 0 {
			result.Status = "failed"
		}
		msg := result.summary()
		summary = &msg
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, finishErr := conn.Exec(finish, `
		UPDATE sync_runs SET finished_at=now(),status=$2,inserted_count=$3,updated_count=$4,
		    skipped_count=$5,error_count=$6,error_message=$7 WHERE id=$1 AND status='running'`,
		result.ID, result.Status, result.Inserted, result.Updated, result.Skipped, result.Errors, summary,
	)
	if result.Errors > 0 && importErr == nil {
		importErr = fmt.Errorf("часть данных источника не обработана (%s)", result.summary())
	}
	return result, errors.Join(importErr, finishErr)
}
