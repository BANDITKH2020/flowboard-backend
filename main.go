package main

import (
	"flowboard-backend/database"
	"flowboard-backend/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, FlowBoard API is running!")
	})

	app.Post("/api/register", handlers.UserRegister)
	app.Post("/api/login", handlers.UserLogin)
	app.Listen(":3000")
}
