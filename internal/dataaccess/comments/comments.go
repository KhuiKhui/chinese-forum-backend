// Package comments defines CRUD methods relating to Comments
package comments

import (
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

// List lists out all the current comments
func List(db *database.Database) ([]models.Comment, error) {
	var comments []models.Comment
	rows, err := db.Records.Query("SELECT id, body, post_id, user_id, upvote_count, downvote_count FROM comments")
	if err != nil {
		return comments, err
	}
	defer rows.Close()

	for rows.Next() {
		var comment models.Comment
		if err := rows.Scan(&comment.ID, &comment.Body, &comment.PostID, &comment.UserID, &comment.UpvoteCount, &comment.DownvoteCount); err != nil {
			return comments, err
		}
		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return comments, err
	}

	return comments, nil
}

// ListByPostID lists out the comment based on their postID
func ListByPostID(db *database.Database, postID int64) ([]models.Comment, error) {
	var comments []models.Comment
	rows, err := db.Records.Query("SELECT id, body, post_id, user_id, upvote_count, downvote_count FROM comments WHERE post_id = ?", postID)
	if err != nil {
		return nil, err
	}

	for rows.Next() {

		var comment models.Comment
		if err := rows.Scan(&comment.ID, &comment.Body, &comment.PostID, &comment.UserID, &comment.UpvoteCount, &comment.DownvoteCount); err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

// Add creates new comments
func Add(db *database.Database, comment models.Comment) (int64, error) {
	result, err := db.Records.Exec("INSERT INTO comments (body, user_id, post_id) VALUES (?, ?, ?)", comment.Body, comment.UserID, comment.PostID)
	if err != nil {
		return -1, err
	}

	if _, err = db.Records.Exec("UPDATE posts SET comment_count = comment_count + 1 WHERE id = ?", comment.PostID); err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}

// DeleteByID deletes a comment using their ID
func DeleteByID(db *database.Database, id int64) (int64, error) {
	result, err := db.Records.Exec("DELETE FROM comments WHERE id = ?", id)
	if err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}
