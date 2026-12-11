package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"torga/backend/internal/database"
	"torga/backend/internal/sources"
	investrb "torga/backend/internal/sources/investorb"
	"torga/backend/internal/sources/torgi"
	"torga/backend/internal/syncer"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()
	source := flag.String("source", "all", "torgi, investrb или all")
	interval := flag.Duration("interval", 0, "интервал между запусками; 0 — один запуск")
	maxPages := flag.Int("torgi-pages", 200, "максимум страниц ГИС Торги за запуск")
	timeout := flag.Duration("timeout", 15*time.Minute, "максимальное время импорта одного источника")
	flag.Parse()
	if *interval < 0 || (*interval > 0 && *interval < time.Minute) || *maxPages < 1 || *maxPages > 500 || *timeout <= 0 {
		return errors.New("проверьте interval (от 1m или 0), torgi-pages (1–500) и timeout")
	}
	codes := []string{*source}
	switch *source {
	case "all":
		codes = []string{"torgi", "investrb"}
	case "torgi", "investrb":
	default:
		return fmt.Errorf("неизвестный источник %q", *source)
	}
	for _, code := range codes {
		approved := map[string]string{"torgi": "SYNC_TORGI_ENABLED", "investrb": "SYNC_INVESTRB_ENABLED"}[code]
		if os.Getenv(approved) != "true" {
			return fmt.Errorf("%s: импорт отключён (%s)", code, approved)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	start, cancel := context.WithTimeout(ctx, 30*time.Second)
	db, err := database.Connect(start)
	if err == nil {
		defer db.Close()
		err = database.Migrate(start, db)
	}
	cancel()
	if err != nil {
		return err
	}
	torgiClient := sources.Client()
	if *source != "investrb" && os.Getenv("SYNC_TORGI_CA_FILE") != "" {
		torgiClient, err = sources.ClientWithCA(os.Getenv("SYNC_TORGI_CA_FILE"))
		if err != nil {
			return err
		}
	}
	importers := map[string]syncer.Import{
		"torgi":    torgi.Import(db, torgiClient, torgi.SearchURL, *maxPages),
		"investrb": investrb.Import(db, sources.Client(), investrb.CatalogURL),
	}
	for {
		err := runSources(ctx, db, codes, importers, *timeout)
		if ctx.Err() != nil {
			return nil
		}
		if *interval == 0 {
			return err
		}
		timer := time.NewTimer(*interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func runSources(ctx context.Context, db *pgxpool.Pool, codes []string, importers map[string]syncer.Import, timeout time.Duration) error {
	var failures []error
	for _, code := range codes {
		runCtx, cancel := context.WithTimeout(ctx, timeout)
		result, err := syncer.Run(runCtx, db, code, "02", importers[code])
		cancel()
		log.Printf("%s: запуск=%d статус=%s добавлено=%d обновлено=%d пропущено=%d ошибок=%d",
			code, result.ID, result.Status, result.Inserted, result.Updated, result.Skipped, result.Errors)
		if err != nil {
			log.Printf("%s: %v", code, err)
			failures = append(failures, fmt.Errorf("%s: %w", code, err))
		}
	}
	return errors.Join(failures...)
}
