package controller

import (
	"auth_app/middleware"

	"github.com/gofiber/fiber/v2"
)

func ProtectedController(app *fiber.App) {
	app.Get("/protected", middleware.AuthMiddleware, func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
}
