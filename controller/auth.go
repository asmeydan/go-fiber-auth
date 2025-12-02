package controller

import (
	"auth_app/utils"

	"github.com/gofiber/fiber/v2"
)

func AuthController(app *fiber.App) {

	app.Post("/login", func(c *fiber.Ctx) error {
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&input); err != nil {
			return err
		}
		// verify credentials
		if input.Username == "admin" && input.Password == "admin" {
			token, err := utils.GenerateJWT(input.Username)
			if err != nil {
				return c.SendStatus(fiber.StatusInternalServerError)
			}
			return c.JSON(fiber.Map{
				"token": "Bearer " + token,
			})
		}
		return c.SendStatus(fiber.StatusUnauthorized)
	})

	app.Post("/register", func(c *fiber.Ctx) error {
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&input); err != nil {
			return err
		}
		// save user to database
		token, err := utils.GenerateJWT(input.Username)
		if err != nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		return c.JSON(fiber.Map{
			"token": "Bearer " + token,
		})
	})
}
