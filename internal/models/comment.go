// Package models defines the various models/structs to be used
package models

import "time"

// Comment defines the fields of a Comment
type Comment struct {
	ID            int64     `json:"id"`
	Body          string    `json:"body"`
	PostID        int64     `json:"post_id"`
	UserID        int64     `json:"user_id"`
	UpvoteCount   int64     `json:"upvote_count"`
	DownvoteCount int64     `json:"downvote_count"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// Reaction defines the fields of a comment reaction
type Reaction struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	CommentID int64  `json:"comment_id"`
	PostID    int64  `json:"post_id"`
	Reaction  string `json:"reaction"`
}
