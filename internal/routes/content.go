package routes

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/posts"
	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/topics"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"github.com/go-chi/chi/v5"
)

// ContentRoutes defines endpoints for content-related queries
func ContentRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, req *http.Request) {
			response, err := topics.HandleList(w, req)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		// r.Get("/{handle}", func(w http.ResponseWriter, req *http.Request) {
		// 	handle := chi.URLParam(req, "handle")
		//
		// 	response, err := topics.HandleListByHandle(w, req, handle)
		// 	if err != nil {
		// 		log.Fatalln(err)
		// 	}
		//
		// 	w.Header().Set("Content-Type", "application/json")
		// 	json.NewEncoder(w).Encode(response)
		// })

		r.Get("/z/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")

			response, err := posts.HandlerListByTopicHandle(w, req, handle)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		r.Post("/z/{handle}", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()

			var post models.Post

			if err := json.NewDecoder(req.Body).Decode(&post); err != nil {
				log.Fatalln(err)
			}

			response, err := posts.HandleAdd(w, req, post)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
	}
}
