// Package users defines CRUD methods relating to Users
package users

import (
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"github.com/KhuiKhui/chinese-forum-backend/pkg/security"
)

const (
	ROLE_USER  = "USER"
	ROLE_ADMIN = "ADMIN"
)

// List lists out all the current users
func List(db *database.Database) ([]models.User, error) {
	var users []models.User
	rows, err := db.Records.Query("SELECT id, username, password, role FROM users")
	if err != nil {
		return users, err
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.Role); err != nil {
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
	row := db.Records.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username)
	var user models.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role); err != nil {
		return user, err
	}

	if err := row.Err(); err != nil {
		return user, err
	}

	return user, nil
}

// ListByUserID lists out the user based on their ID
func ListByUserID(db *database.Database, id int64) (models.User, error) {
	row := db.Records.QueryRow("SELECT id, username, password, role FROM users WHERE id = ?", id)
	var user models.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role); err != nil {
		return user, err
	}

	if err := row.Err(); err != nil {
		return user, err
	}

	return user, nil
}

// Add creates new users
func Add(db *database.Database, user models.User) (*security.SignedResponse, string, error) {
	hashedPw, err := security.GetHashedPassword(user.Password)
	if err != nil {
		return nil, "", err
	}

	_, err = db.Records.Exec("INSERT INTO users (username, password) VALUES (?, ?)", user.Username, hashedPw)
	if err != nil {
		return nil, "", err
	}

	token, err := security.GetSignedJWT(user.Username)
	if err != nil {
		return nil, "", err
	}

	return &security.SignedResponse{ID: user.ID, Username: user.Username}, token, nil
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
func Authenticate(db *database.Database, username string, password string) (*security.SignedResponse, string, error) {
	var user models.User

	row := db.Records.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username)
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role); err != nil {
		return nil, "", err
	}

	if err := row.Err(); err != nil {
		return nil, "", err
	}

	hashedPw := user.Password
	if err := security.CompareHashedPassword(password, hashedPw); err != nil {
		return nil, "", err
	}

	token, err := security.GetSignedJWT(user.Username)
	if err != nil {
		return nil, "", err
	}

	return &security.SignedResponse{ID: user.ID, Username: username}, token, nil
}
