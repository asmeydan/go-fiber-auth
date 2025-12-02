package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestGenerateJWT(t *testing.T) {
	token, err := GenerateJWT("testuser")
	assert.Nil(t, err, "Expected no error")
	assert.NotEmpty(t, token, "Expected token to be not empty")
}

func TestValidateJWT(t *testing.T) {
	// 1. Valid Token
	tokenString, _ := GenerateJWT("testuser")
	token, err := ValidateJWT(tokenString)
	assert.Nil(t, err, "Expected no error for valid token")
	assert.True(t, token.Valid, "Expected token to be valid")

	// 2. Invalid Token (Tampered)
	invalidTokenString := tokenString + "invalid"
	_, err = ValidateJWT(invalidTokenString)
	assert.NotNil(t, err, "Expected error for invalid token")

	// 3. Expired Token (Manually created for test)
	expiredToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "testuser",
		"exp":      time.Now().Add(-time.Hour).Unix(), // Expired 1 hour ago
	})
	expiredString, _ := expiredToken.SignedString(SecretKey)
	_, err = ValidateJWT(expiredString)
	assert.NotNil(t, err, "Expected error for expired token")
}
