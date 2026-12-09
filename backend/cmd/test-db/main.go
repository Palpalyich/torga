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

	testItem := investrb.Opportunity{
		ExternalID: "test-torga-001",
		Title:      "Тестовая мера поддержки",
		SourceURL:  "https://investrb.ru/",
		Spheres:    "Тестирование",
		Details: &investrb.MeasureDetails{
			Description:          "Тестовое описание меры поддержки",
			Recipients:           "Субъекты малого бизнеса",
			Conditions:           "Регистрация в Башкортостане",
			Requirements:         "Отсутствие налоговой задолженности",
			ApplicationProcedure: "Подать заявку оператору",
			Documents:            "Заявление и документы о регистрации",
			LegalBasis:           "Тестовый нормативный акт",
		},
	}

	item, err := investrb.ToCatalogOpportunity(testItem, 2)
	if err != nil {
		log.Fatal(err)
	}

	repo := investrb.NewRepository(db)

	details, err := investrb.ToSupportDetails(testItem)
	if err != nil {
		log.Fatal(err)
	}

	if err := repo.SaveWithDetails(ctx, item, details); err != nil {
		log.Fatal(err)
	}

	log.Println("Тестовая карточка и подробности успешно сохранены")
}
