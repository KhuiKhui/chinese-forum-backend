package users

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/api"
	users "github.com/KhuiKhui/chinese-forum-backend/internal/dataaccess"
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
)

const (
	ListUsers = "users.HandleList"

	SuccessfulListUsersMessage = "Successfully listed users"
	ErrRetrieveDatabase        = "Failed to retrieve database in %s"
	ErrRetrieveUsers           = "Failed to retrieve users in %s"
	ErrEncodeView              = "Failed to retrieve users in %s"
)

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
