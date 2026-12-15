// Package security gives functions relating to authentication and authorization
package security

import (
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

// SignedResponse describes the signed data to return
type SignedResponse struct {
	Username    string `json:"username"`
	SignedToken string `json:"signedToken"`
}

// GetSignedJWT returns a signed JWT token
func GetSignedJWT(username string) (string, error) {
	err := godotenv.Load()
	if err != nil {
		return "", err
	}
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	claims := jwt.MapClaims{
		"Username": username,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return signedToken, err
}
