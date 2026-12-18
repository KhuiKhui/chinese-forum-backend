// Package models defines the various models/structs to be used
package models

// "uuid"

// Topic defines the fields of a Topic
type Topic struct {
	Handle      string `json:"handle"`
	Title       string `json:"title"`
	Description string `json:"description"`
	UserID      int64  `json:"user_id"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}
