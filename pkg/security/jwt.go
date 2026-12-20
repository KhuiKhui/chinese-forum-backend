// Package security gives functions relating to authentication and authorization
package security

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

// SignedResponse describes the signed data to return
type SignedResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	SignedToken string `json:"signedToken"`
}

// CustomClaims defines a custom claims for JWT with expiry
type CustomClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GetSignedJWT returns a signed JWT token
func GetSignedJWT(username string) (string, error) {
	err := godotenv.Load()
	if err != nil {
		return "", err
	}
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

	claims := CustomClaims{
		username,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return signedToken, err
}

// VerifyJwt verifies the JWT token
func VerifyJwt(req *http.Request) error {
	err := godotenv.Load()
	if err != nil {
		return err
	}
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

	fmt.Println(req)

	cookie, err := req.Cookie("signedToken")
	if err != nil {
		return err
	}

	token, err := jwt.Parse(cookie.Value, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return err
	}

	if !token.Valid {
		return fmt.Errorf("Invalid token")
	}

	return nil
}
