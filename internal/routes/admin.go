// Package routes defines route groups
package routes

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/KhuiKhui/chinese-forum-backend/internal/handlers/users"
	"github.com/go-chi/chi/v5"
)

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
