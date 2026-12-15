// Package security gives functions relating to authentication and authorization
package security

import (
	"golang.org/x/crypto/bcrypt"
)

// GetHashedPassword hashes a plaintext into a hashed string using bcrypt
func GetHashedPassword(plainText string) ([]byte, error) {
	hashedPw, err := bcrypt.GenerateFromPassword([]byte(plainText), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return hashedPw, nil
}

// CompareHashedPassword assess whether a plaintext is equivalent to a hashed string
func CompareHashedPassword(plaintext string, hashedPw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPw), []byte(plaintext))
}
