// Package topics defines CRUD methods relating to Topics
package topics

import (
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

// List lists out all the current topics
func List(db *database.Database) ([]models.Topic, error) {
	var topics []models.Topic
	rows, err := db.Records.Query("SELECT handle, title, description, post_count, status FROM topics")
	if err != nil {
		return topics, err
	}
	defer rows.Close()

	for rows.Next() {
		var topic models.Topic
		if err := rows.Scan(&topic.Handle, &topic.Title, &topic.Description, &topic.PostCount, &topic.Status); err != nil {
			return topics, err
		}
		topics = append(topics, topic)
	}

	if err := rows.Err(); err != nil {
		return topics, err
	}

	return topics, nil
}

// ListByHandle lists out the topic based on their handle
func ListByHandle(db *database.Database, handle string) (models.Topic, error) {
	row := db.Records.QueryRow("SELECT handle, title, description, post_count, status FROM topics WHERE handle = ?", handle)
	var topic models.Topic
	if err := row.Scan(&topic.Handle, &topic.Title, &topic.Description, &topic.PostCount, &topic.Status); err != nil {
		return topic, err
	}

	if err := row.Err(); err != nil {
		return topic, err
	}

	return topic, nil
}

// Add creates new topics
func Add(db *database.Database, topic models.Topic) (int64, error) {
	result, err := db.Records.Exec("INSERT INTO topics (handle, title, description) VALUES (?, ?, ?)", topic.Handle, topic.Title, topic.Description)
	if err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}

// DeleteByID deletes a topic using their ID
func DeleteByID(db *database.Database, id int64) (int64, error) {
	result, err := db.Records.Exec("DELETE FROM topics WHERE id = ?", id)
	if err != nil {
		return -1, err
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return rowID, nil
}
