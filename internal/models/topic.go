// Package models defines the various models/structs to be used
package models

import "time"

// Topic defines the fields of a Topic
type Topic struct {
	Handle      string    `json:"handle"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PostCount   int64     `json:"post_count"`
	UserID      int64     `json:"user_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
