package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"torga/backend/internal/database"
	"torga/backend/internal/httpapi"
)

func main() {
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET должен содержать не менее 32 символов")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = database.Migrate(ctx, db); err != nil {
		log.Fatal("миграции: ", err)
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	api := httpapi.New(db, secret)
	log.Printf("Торга API слушает %s", addr)
	if err = api.Router().Run(addr); err != nil {
		log.Fatal(err)
	}
}
