// Package routes defines route groups
package routes

import (
	"encoding/json"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/users"
	"github.com/KhuiKhui/chinese-forum-backend/internal/models"
	"github.com/go-chi/chi/v5"
)

// AuthRoutes provides endpoints relating to auth
func AuthRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/login", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()
			var user models.User

			if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}

			response, token, err := users.HandleAuth(w, req, user.Username, user.Password)
			if err != nil {
				w.WriteHeader(401)
				w.Write([]byte(err.Error()))
			}

			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Authorization", "Bearer "+token)
			w.Header().Set("Access-Control-Expose-Headers", "Authorization")
			json.NewEncoder(w).Encode(response)
		})

		r.Post("/signup", func(w http.ResponseWriter, req *http.Request) {
			defer req.Body.Close()
			var user models.User

			if err := json.NewDecoder(req.Body).Decode(&user); err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}

			response, token, err := users.HandleAdd(w, req, user)
			if err != nil {
				w.WriteHeader(404)
				w.Write([]byte(err.Error()))
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Authorization", "Bearer "+token)
			w.Header().Set("Access-Control-Expose-Headers", "Authorization")
			json.NewEncoder(w).Encode(response)
		})
	}
}
