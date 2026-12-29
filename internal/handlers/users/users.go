// Package users handles the value and errors of methods on "users"
package users

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/api"
	users "github.com/KhuiKhui/chinese-forum-backend/internal/dataaccess/users"
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

const (
	ListUsers                  = "users.HandleList"
	AddUser                    = "users.HandleAdd"
	DeleteUser                 = "users.HandleDelete"
	AuthUser                   = "users.HandleAuth"
	SuccessfulListUsersMessage = "Successfully listed users"
	SuccessfulAddUserMessage   = "Successfully added user"
	ErrRetrieveDatabase        = "Failed to retrieve database in %s"
	ErrRetrieveUsers           = "Failed to retrieve users in %s"
	ErrEncodeView              = "Failed to retrieve users in %s"
)

// HandleList handles listing the values and errors of users
func HandleList(w http.ResponseWriter, r *http.Request) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListUsers, err)
	}

	users, err := users.List(db)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveUsers+": %w", ListUsers, err)
	}

	data, err := json.Marshal(users)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListUsers, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListUsersMessage},
	}, nil
}

// HandleListByUsername handles listing the values and errors of users
func HandleListByUsername(w http.ResponseWriter, r *http.Request, username string) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListUsers, err)
	}

	users, err := users.ListByUsername(db, username)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveUsers+": %w", ListUsers, err)
	}

	data, err := json.Marshal(users)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListUsers, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListUsersMessage},
	}, nil
}

// HandleListByUserID handles listing the values and errors of users by user ID
func HandleListByUserID(w http.ResponseWriter, r *http.Request, userID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListUsers, err)
	}

	users, err := users.ListByUserID(db, userID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveUsers+": %w", ListUsers, err)
	}

	data, err := json.Marshal(users)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListUsers, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListUsersMessage},
	}, nil
}

// HandleAdd handles adding new users
func HandleAdd(w http.ResponseWriter, r *http.Request, user models.User) (*api.Response, string, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, "", fmt.Errorf(ErrRetrieveDatabase+": %w", AddUser, err)
	}

	response, token, err := users.Add(db, user)
	if err != nil {
		return nil, "", fmt.Errorf(ErrRetrieveUsers+": %w", AddUser, err)
	}

	data, err := json.Marshal(response)
	if err != nil {
		return nil, "", fmt.Errorf(ErrEncodeView+": %w", AddUser, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddUserMessage},
	}, token, nil
}

// HandleDeleteByID handles deleting users
func HandleDeleteByID(w http.ResponseWriter, r *http.Request, id int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddUser, err)
	}

	userID, err := users.DeleteByID(db, id)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveUsers+": %w", AddUser, err)
	}

	data, err := json.Marshal(userID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddUser, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddUserMessage},
	}, nil
}

// HandleAuth handles authenticating users
func HandleAuth(w http.ResponseWriter, r *http.Request, username string, password string) (*api.Response, string, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, "", fmt.Errorf(ErrRetrieveDatabase+": %w", AuthUser, err)
	}

	signedRes, token, err := users.Authenticate(db, username, password)
	if err != nil {
		return nil, "", fmt.Errorf(ErrRetrieveUsers+": %w", AuthUser, err)
	}

	data, err := json.Marshal(signedRes)
	if err != nil {
		return nil, "", fmt.Errorf(ErrEncodeView+": %w", AuthUser, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddUserMessage},
	}, token, nil
}
