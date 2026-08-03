package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/store"
)

type registerRequest struct {
	ExpoPushToken string `json:"expoPushToken"`
}

type registerResponse struct {
	URL string `json:"url"`
}

// Register creates a user for the given device push token and returns
// their unique ping URL.
func Register(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		user, err := s.CreateUser(req.ExpoPushToken)
		if err != nil {
			http.Error(w, "could not create user", http.StatusInternalServerError)
			return
		}

		// TODO: derive base URL from config instead of hardcoding.
		json.NewEncoder(w).Encode(registerResponse{URL: "https://api.pingpong.app/ping/" + user.Token})
	}
}
