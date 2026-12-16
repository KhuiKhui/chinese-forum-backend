// Package topics handles the value and errors of methods on "topics"
package topics

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/api"
	topics "github.com/KhuiKhui/chinese-forum-backend/internal/dataaccess/topics"
	"github.com/KhuiKhui/chinese-forum-backend/internal/database"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
)

const (
	ListTopics                  = "topics.HandleList"
	AddTopic                    = "topics.HandleAdd"
	DeleteTopic                 = "topics.HandleDelete"
	AuthTopic                   = "topics.HandleAuth"
	SuccessfulListTopicsMessage = "Successfully listed topics"
	SuccessfulAddTopicMessage   = "Successfully added topic"
	ErrRetrieveDatabase         = "Failed to retrieve database in %s"
	ErrRetrieveTopics           = "Failed to retrieve topics in %s"
	ErrEncodeView               = "Failed to retrieve topics in %s"
)

// HandleList handles listing the values and errors of topics
func HandleList(w http.ResponseWriter, r *http.Request) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListTopics, err)
	}

	topics, err := topics.List(db)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveTopics+": %w", ListTopics, err)
	}

	data, err := json.Marshal(topics)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListTopics, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListTopicsMessage},
	}, nil
}

// HandleListByHandle handles listing the values and errors of topics
func HandleListByHandle(w http.ResponseWriter, r *http.Request, handle string) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListTopics, err)
	}

	topics, err := topics.ListByHandle(db, handle)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveTopics+": %w", ListTopics, err)
	}

	data, err := json.Marshal(topics)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListTopics, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListTopicsMessage},
	}, nil
}

// HandleAdd handles adding new topics
func HandleAdd(w http.ResponseWriter, r *http.Request, topic models.Topic) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddTopic, err)
	}

	topicID, err := topics.Add(db, topic)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveTopics+": %w", AddTopic, err)
	}

	data, err := json.Marshal(topicID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddTopic, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddTopicMessage},
	}, nil
}

// HandleDeleteByID handles deleting topics
func HandleDeleteByID(w http.ResponseWriter, r *http.Request, id int64) (*api.Response, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", AddTopic, err)
	}

	topicID, err := topics.DeleteByID(db, id)
	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveTopics+": %w", AddTopic, err)
	}

	data, err := json.Marshal(topicID)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", AddTopic, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulAddTopicMessage},
	}, nil
}
