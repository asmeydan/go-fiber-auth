package main

import (
	"auth_app/controller"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	controller.AuthController(app)
	controller.ProtectedController(app)

	app.Listen(":3000")

}
