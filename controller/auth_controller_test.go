package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestAuthController(t *testing.T) {
	app := fiber.New()
	AuthController(app)

	t.Run("Login Success", func(t *testing.T) {
		payload := map[string]string{
			"username": "admin",
			"password": "admin",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)

		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Login Failure", func(t *testing.T) {
		payload := map[string]string{
			"username": "wrong",
			"password": "wrong",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)

		assert.Nil(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}
