package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/comments"
	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/posts"
	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/topics"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"github.com/KhuiKhui/chinese-forum-backend/pkg/security"
	"github.com/go-chi/chi/v5"
)

// ContentRoutes defines endpoints for content-related queries
func ContentRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, req *http.Request) {
			response, err := topics.HandleList(w, req)
			if err != nil {
				fmt.Println(err)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		// r.Get("/{handle}", func(w http.ResponseWriter, req *http.Request) {
		// 	handle := chi.URLParam(req, "handle")
		//
		// 	response, err := topics.HandleListByHandle(w, req, handle)
		// 	if err != nil {
		// 		fmt.Println(err)
		// 	}
		//
		// 	w.Header().Set("Content-Type", "application/json")
		// 	json.NewEncoder(w).Encode(response)
		// })

		r.Get("/z/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")

			response, err := posts.HandlerListByTopicHandle(w, req, handle)
			if err != nil {
				fmt.Println(err)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		r.Post("/z/{handle}", func(w http.ResponseWriter, req *http.Request) {
			err := security.VerifyJwt(req)
			if err != nil {
				fmt.Println(err)
				return
			}

			defer req.Body.Close()

			var post models.Post

			if err := json.NewDecoder(req.Body).Decode(&post); err != nil {
				fmt.Println(err)
				return
			}

			response, err := posts.HandleAdd(w, req, post)
			if err != nil {
				fmt.Println(err)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Get("/z/{handle}/{post_id}", func(w http.ResponseWriter, req *http.Request) {
			postID, err := strconv.ParseInt(chi.URLParam(req, "post_id"), 10, 64)
			if err != nil {
				fmt.Println(err)
				return
			}

			response, err := posts.HandleListByPostID(w, req, postID)

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Get("/z/{handle}/{post_id}/comments", func(w http.ResponseWriter, req *http.Request) {
			postID, err := strconv.ParseInt(chi.URLParam(req, "post_id"), 10, 64)
			if err != nil {
				fmt.Println(err)
				return
			}

			response, err := comments.HandlerListByPostID(w, req, postID)
			if err != nil {
				fmt.Println(err)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		r.Post("/z/{handle}/{post_id}/comments", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()

			if err := security.VerifyJwt(req); err != nil {
				fmt.Println(err)
				return
			}

			var comment models.Comment

			if err := json.NewDecoder(req.Body).Decode(&comment); err != nil {
				fmt.Println(err)
				return
			}

			response, err := comments.HandleAdd(w, req, comment)
			if err != nil {
				fmt.Println(err)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
	}
}
