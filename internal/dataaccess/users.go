// Package users defines CRUD methods relating to Users
package users

import (
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// List lists out all the current users
func List(db *database.Database) ([]models.User, error) {
	var users []models.User
	rows, err := db.Records.Query("SELECT * FROM users")
	if err != nil {
		return users, err
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password); err != nil {
			return users, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return users, err
	}

	return users, nil
}

// ListByUsername lists out the user based on their username
func ListByUsername(db *database.Database, username string) (models.User, error) {
	row := db.Records.QueryRow("SELECT * FROM users WHERE username = ?", username)
	var user models.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password); err != nil {
		return user, err
	}

	if err := row.Err(); err != nil {
		return user, err
	}

	return user, nil
}

// Add creates new users
func Add(db *database.Database, user models.User) (int64, error) {
	hashed_pw, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return -1, err
	}

	result, err := db.Records.Exec("INSERT INTO users (username, password) VALUES (?, ?)", user.Username, hashed_pw)
	if err != nil {
		return -1, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return id, nil
}

// DeleteByID deletes a user using their ID
func DeleteByID(db *database.Database, id int64) (models.User, error) {
	var user models.User
	_, err := db.Records.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

// Authenticate checks whether the entered credentials matches those on the DB
func Authenticate(db *database.Database, username string, password string) (models.User, error) {
	var user models.User

	row := db.Records.QueryRow("SELECT * FROM users WHERE username = ?", username)
	if err := row.Scan(&user.ID, &user.Username, &user.Password); err != nil {
		return models.User{}, err
	}

	if err := row.Err(); err != nil {
		return models.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return models.User{}, err
	}

	return user, nil
}
