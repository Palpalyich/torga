package main

import (
	"fmt"
	"log"
	"os"

	investrb "torga/backend/internal/sources/investorb"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Использование: go run ./cmd/test-investrb путь-к-снимку-каталога.html")
	}
	body, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	items, err := investrb.ParseCatalog(string(body))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Найдено карточек: %d\n", len(items))
	for _, item := range items[:min(len(items), 5)] {
		fmt.Printf("%s: %s\n", item.ExternalID, item.Title)
	}
}
