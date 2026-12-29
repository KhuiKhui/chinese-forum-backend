// Package comments handles the value and errors of methods on "comments"
package comments

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/api"
	comments "github.com/KhuiKhui/chinese-forum-backend/internal/dataaccess/comments"
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

const (
	ListComments                  = "comments.HandleList"
	AddComment                    = "comments.HandleAdd"
	DeleteComment                 = "comments.HandleDelete"
	AuthComment                   = "comments.HandleAuth"
	SuccessfulListCommentsMessage = "Successfully listed comments"
	SuccessfulAddCommentMessage   = "Successfully added comment"
	ErrRetrieveDatabase           = "Failed to retrieve database in %s"
	ErrRetrieveComments           = "Failed to retrieve comments in %s"
	ErrEncodeView                 = "Failed to retrieve comments in %s"
)

// HandleList handles listing the values and errors of comments
func HandleList(w http.ResponseWriter, r *http.Request) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListComments, err)
	}

	comments, err := comments.List(db)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", ListComments, err)
	}

	data, err := json.Marshal(comments)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListComments, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListCommentsMessage},
	}, nil
}

// HandlerListByPostID handles listing the values of comments
func HandlerListByPostID(w http.ResponseWriter, r *http.Request, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListComments, err)
	}

	comments, err := comments.ListByPostID(db, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", ListComments, err)
	}

	data, err := json.Marshal(comments)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListComments, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListCommentsMessage},
	}, nil
}

// HandleAdd handles adding new comments
func HandleAdd(w http.ResponseWriter, r *http.Request, comment models.Comment) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	commentID, err := comments.Add(db, comment)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}

	data, err := json.Marshal(commentID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleDeleteByID handles deleting comments
func HandleDeleteByID(w http.ResponseWriter, r *http.Request, id int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	commentID, err := comments.DeleteByID(db, id)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}

	data, err := json.Marshal(commentID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleListReactionsByID handles getting the reaction from userID and commentID
func HandleListReactionsByID(w http.ResponseWriter, r *http.Request, userID int64, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	reactions, err := comments.ListReactionsByID(db, userID, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	data, err := json.Marshal(reactions)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleUpdateUpvoteCountByID updates the comment's upvote_count
func HandleUpdateUpvoteCountByID(w http.ResponseWriter, r *http.Request, userID int64, commentID int64, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	id, err := comments.UpdateUpvoteCountByID(db, userID, commentID, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}

	data, err := json.Marshal(id)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleUpdateDownvoteCountByID updates the comment's downvote_count
func HandleUpdateDownvoteCountByID(w http.ResponseWriter, r *http.Request, userID int64, commentID int64, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	id, err := comments.UpdateDownvoteCountByID(db, userID, commentID, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}
	data, err := json.Marshal(id)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleDeleteUpvoteByID deletes the comment's upvote
func HandleDeleteUpvoteByID(w http.ResponseWriter, r *http.Request, userID int64, commentID int64, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	id, err := comments.DeleteUpvoteByID(db, userID, commentID, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}

	data, err := json.Marshal(id)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}

// HandleDeleteDownvoteByID deletes the comment's downvote
func HandleDeleteDownvoteByID(w http.ResponseWriter, r *http.Request, userID int64, commentID int64, postID int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddComment, err)
	}

	id, err := comments.DeleteDownvoteByID(db, userID, commentID, postID)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveComments+": %w", AddComment, err)
	}
	data, err := json.Marshal(id)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddComment, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddCommentMessage},
	}, nil
}
