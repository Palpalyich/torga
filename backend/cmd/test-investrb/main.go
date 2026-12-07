package main

import (
	"context"
	"fmt"
	"log"
	"time"

	investrb "torga/backend/internal/sources/investorb"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	fmt.Println("Загружаем каталог ИнвестРБ...")

	items, err := investrb.LoadCatalog(ctx)
	if err != nil {
		log.Fatal("Ошибка загрузки каталога: ", err)
	}

	fmt.Printf("Найдено карточек: %d\n\n", len(items))

	for i, item := range items {
		if i >= 5 {
			break
		}

		fmt.Printf("%d. %s\n", i+1, item.Title)
		fmt.Printf("   ID: %s\n", item.ExternalID)
		fmt.Printf("   URL: %s\n\n", item.SourceURL)
	}
}
