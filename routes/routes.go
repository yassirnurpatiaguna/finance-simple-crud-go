package routes

import (
	"finance-api-go/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, h *handlers.TransactionHandler) {

	app.Post("/transactions", h.Create)

	app.Get("/transactions", h.List)

	app.Get("/transactions/:id", h.Detail)

	app.Put("/transactions/:id", h.Update)

	app.Delete("/transactions/:id", h.Delete)

	app.Get("/transactions-summary", h.Summary)
}
