// Package models defines the various models/structs to be used
package models

import (
	"fmt"
	// "uuid"
)

// User defines the fields of a forum User
type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// Greet says Hello with the User's username
func (user *User) Greet() string {
	return fmt.Sprintf("Hello, I am %s", user.Username)
}
