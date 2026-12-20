// Package posts defines CRUD methods relating to Posts
package posts

import (
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

// List lists out all the current posts
func List(db *database.Database) ([]models.Post, error) {
	var posts []models.Post
	rows, err := db.Records.Query("SELECT id, title, body, topic_handle, comment_count, user_id FROM posts")
	if err != nil {
		return posts, err
	}
	defer rows.Close()

	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Body, &post.TopicHandle, &post.CommentCount, &post.UserID); err != nil {
			return posts, err
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return posts, err
	}

	return posts, nil
}

// ListByPostID lists out the post based on their post_id
func ListByPostID(db *database.Database, postID int64) (models.Post, error) {
	var post models.Post

	row := db.Records.QueryRow("SELECT id, title, body, topic_handle, comment_count, user_id FROM posts WHERE id = ?", postID)

	if err := row.Scan(&post.ID, &post.Title, &post.Body, &post.TopicHandle, &post.CommentCount, &post.UserID); err != nil {
		return post, err
	}

	return post, nil
}

// ListByTopicHandle lists out the post based on their topic_handle
func ListByTopicHandle(db *database.Database, handle string) ([]models.Post, error) {
	var posts []models.Post
	rows, err := db.Records.Query("SELECT id, title, body, topic_handle, comment_count, user_id FROM posts WHERE topic_handle = ?", handle)
	if err != nil {
		return nil, err
	}

	for rows.Next() {

		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Body, &post.TopicHandle, &post.CommentCount, &post.UserID); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// Add creates new posts
func Add(db *database.Database, post models.Post) (int64, error) {
	result, err := db.Records.Exec("INSERT INTO posts (topic_handle, title, body, user_id) VALUES (?, ?, ?, ?)", post.TopicHandle, post.Title, post.Body, post.UserID)
	if err != nil {
		return -1, err
	}

	if _, err = db.Records.Exec("UPDATE topics SET post_count = post_count + 1 WHERE handle = ?", post.TopicHandle); err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}

// DeleteByID deletes a post using their ID
func DeleteByID(db *database.Database, id int64) (int64, error) {
	result, err := db.Records.Exec("DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}
