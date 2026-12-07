package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"torga/backend/internal/catalog"
	"torga/backend/internal/database"
)

func main() {
	// Загружаем настройки из .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Не удалось загрузить .env: ", err)
	}

	// Подключаемся к PostgreSQL
	db, err := database.Connect(context.Background())
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL: ", err)
	}
	defer db.Close()

	log.Println("PostgreSQL подключен!")

	// Создаём репозиторий каталога
	catalogRepo := catalog.NewRepository(db)

	// Создаём Gin-сервер
	r := gin.Default()

	// Группа API-маршрутов
	api := r.Group("/api/v1")
	{
		// Профиль пользователя
		api.GET("/profile", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Profile endpoint",
			})
		})

		// Каталог возможностей из PostgreSQL
		api.GET("/opportunities", func(c *gin.Context) {
			opportunities, err := catalogRepo.GetAll(c.Request.Context())
			if err != nil {
				log.Println("Ошибка получения каталога:", err)

				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Не удалось получить каталог",
				})
				return
			}

			c.JSON(http.StatusOK, opportunities)
		})

		// Рекомендации
		api.GET("/recommendations", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Recommendations endpoint",
			})
		})

		// Избранное
		api.GET("/favorites", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Favorites endpoint",
			})
		})
	}

	// Запускаем сервер
	log.Println("Сервер запускается на порту 8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Ошибка запуска сервера: ", err)
	}
}
