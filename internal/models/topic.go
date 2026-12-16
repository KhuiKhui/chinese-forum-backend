// Package models defines the various models/structs to be used
package models

import (
// "uuid"
)

// Topic defines the fields of a Topic
type Topic struct {
	ID          string `json:"id"`
	Handle      string `json:"handle"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}
