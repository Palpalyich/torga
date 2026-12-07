package main

import (
	"context"
	"log"
	"time"

	"github.com/joho/godotenv"

	"torga/backend/internal/database"
	investrb "torga/backend/internal/sources/investorb"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Не удалось загрузить .env: ", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL: ", err)
	}
	defer db.Close()

	log.Println("Подключение к PostgreSQL успешно")

	if err := investrb.SyncCatalog(ctx, db); err != nil {
		log.Fatal("Ошибка синхронизации: ", err)
	}

	log.Println("Синхронизация завершена")
}
