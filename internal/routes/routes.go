// Package routes defines route groups
package routes

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/topics"
	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/users"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"github.com/go-chi/chi/v5"
)

// GetRoutes defines the CRUD methods
func GetRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/login", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()
			var user models.User

			if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}

			response, err := users.HandleAuth(w, req, user.Username, user.Password)
			if err != nil {
				w.WriteHeader(401)
				w.Write([]byte(err.Error()))
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		r.Post("/signup", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()
			var user models.User

			if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}

			response, err := users.HandleAdd(w, req, user)
			if err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})

		r.Get("/users/{username}", func(w http.ResponseWriter, req *http.Request) {
			username := chi.URLParam(req, "username")
			response, err := users.HandleListByUsername(w, req, username)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Post("/users/add", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()
			var user models.User

			if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
				log.Fatalln(err)
			}

			response, err := users.HandleAdd(w, req, user)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Delete("/users/delete/{id}", func(w http.ResponseWriter, req *http.Request) {
			id, err := strconv.ParseInt(chi.URLParam(req, "id"), 10, 64) // conversion from string to int64

			response, err := users.HandleDeleteByID(w, req, id)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Get("/topics", func(w http.ResponseWriter, req *http.Request) {
			response, err := topics.HandleList(w, req)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
		r.Get("/topics/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")

			response, err := topics.HandleListByHandle(w, req, handle)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
	}
}

// AdminRoutes defines the CRUD methods for admins only
func AdminRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/users", func(w http.ResponseWriter, req *http.Request) {
			response, err := users.HandleList(w, req)
			if err != nil {
				log.Fatalln(err)
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
	}
}
