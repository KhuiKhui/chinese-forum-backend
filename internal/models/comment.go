// Package models defines the various models/structs to be used
package models

import (
// "uuid"
)

// Comment defines the fields of a Comment
type Comment struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	UserID    int64  `json:"user_id"`
	PostID    int64  `json:"post_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}
