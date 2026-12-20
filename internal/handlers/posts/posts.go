// Package posts handles the value and errors of methods on "posts"
package posts

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/api"
	posts "github.com/KhuiKhui/chinese-forum-backend/internal/dataaccess/posts"
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

const (
	ListPosts                  = "posts.HandleList"
	AddPost                    = "posts.HandleAdd"
	DeletePost                 = "posts.HandleDelete"
	AuthPost                   = "posts.HandleAuth"
	SuccessfulListPostsMessage = "Successfully listed posts"
	SuccessfulAddPostMessage   = "Successfully added post"
	ErrRetrieveDatabase        = "Failed to retrieve database in %s"
	ErrRetrievePosts           = "Failed to retrieve posts in %s"
	ErrEncodeView              = "Failed to retrieve posts in %s"
)

// HandleList handles listing the values and errors of posts
func HandleList(w http.ResponseWriter, r *http.Request) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListPosts, err)
	}

	posts, err := posts.List(db)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrievePosts+": %w", ListPosts, err)
	}

	data, err := json.Marshal(posts)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListPosts, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListPostsMessage},
	}, nil
}

// HandleListByPostID handles listing the values and errors of posts by their postID
func HandleListByPostID(w http.ResponseWriter, r *http.Request, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListPosts, err)
	}

	posts, err := posts.ListByPostID(db, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrievePosts+": %w", ListPosts, err)
	}

	data, err := json.Marshal(posts)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListPosts, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListPostsMessage},
	}, nil
}

// HandlerListByTopicHandle handles listing the values of posts
func HandlerListByTopicHandle(w http.ResponseWriter, r *http.Request, handle string) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListPosts, err)
	}

	posts, err := posts.ListByTopicHandle(db, handle)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrievePosts+": %w", ListPosts, err)
	}

	data, err := json.Marshal(posts)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListPosts, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListPostsMessage},
	}, nil
}

// HandleAdd handles adding new posts
func HandleAdd(w http.ResponseWriter, r *http.Request, post models.Post) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddPost, err)
	}

	postID, err := posts.Add(db, post)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrievePosts+": %w", AddPost, err)
	}

	data, err := json.Marshal(postID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddPost, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddPostMessage},
	}, nil
}

// HandleDeleteByID handles deleting posts
func HandleDeleteByID(w http.ResponseWriter, r *http.Request, id int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddPost, err)
	}

	postID, err := posts.DeleteByID(db, id)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrievePosts+": %w", AddPost, err)
	}

	data, err := json.Marshal(postID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddPost, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddPostMessage},
	}, nil
}
