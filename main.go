package main

import (
	"os"

	"finance-api-go/config"
	"finance-api-go/handlers"
	"finance-api-go/repositories"
	"finance-api-go/routes"
	"finance-api-go/services"
	"fmt"
	"github.com/gofiber/fiber/v2"
)

func main() {

	db, _ := config.ConnectDB()
	var dbName string
db.Raw("SELECT current_database()").Scan(&dbName)
fmt.Println("Connected database:", dbName)
	repo := repositories.NewTransactionRepository(db)

	service := services.NewTransactionService(repo)

	handler := handlers.NewTransactionHandler(service)

	app := fiber.New()

	routes.SetupRoutes(app, handler)

	port := os.Getenv("APP_PORT")

	if port == "" {
		port = "3000"
	}

	app.Listen(":" + port)
}
