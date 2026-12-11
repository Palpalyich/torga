package main

import (
	"context"
	"log"
	"time"

	"github.com/joho/godotenv"

	"torga/backend/internal/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Подключение к PostgreSQL успешно")

	var dbInfo string
	err = db.QueryRow(
		ctx,
		"SELECT current_database() || ' | ' || inet_server_addr()::text || ':' || inet_server_port()::text",
	).Scan(&dbInfo)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Подключённая база:", dbInfo)

	rows, err := db.Query(
		ctx,
		"SELECT id, code, name FROM sources ORDER BY id",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	count := 0

	for rows.Next() {
		var id int
		var code, name string

		if err := rows.Scan(&id, &code, &name); err != nil {
			log.Fatal(err)
		}

		log.Printf(
			"Источник: ID=%d, code=%s, name=%s",
			id, code, name,
		)
		count++
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	log.Printf("Всего найдено источников: %d", count)

}
