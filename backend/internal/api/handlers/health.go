package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/store"
)

type healthResponse struct {
	Status string `json:"status"`
}

// Health reports whether the API is up.
func Health(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if count, err := s.UserCount(); err != nil {
			log.Printf("health: user count failed: %v", err)
		} else {
			log.Printf("health: ok, users=%d", count)
		}

		json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
	}
}
