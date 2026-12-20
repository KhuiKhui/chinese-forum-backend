// Package models defines the various models/structs to be used
package models

import "time"

// Post defines the fields of a Post
type Post struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	TopicHandle  string    `json:"topic_handle"`
	CommentCount int64     `json:"comment_count"`
	UserID       int64     `json:"user_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}
