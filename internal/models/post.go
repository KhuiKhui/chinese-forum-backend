// Package models defines the various models/structs to be used
package models

import (
// "uuid"
)

// Post defines the fields of a Post
type Post struct {
	ID          int64  `json:"id"`
	TopicHandle string `json:"topic_handle"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	UserID      int64  `json:"user_id"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}
