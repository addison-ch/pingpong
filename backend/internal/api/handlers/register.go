package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/store"
)

type registerRequest struct {
	ExpoPushToken string `json:"expoPushToken"`
}

type registerResponse struct {
	Identifier string `json:"identifier"`
}

// Register creates a user for the given device push token and returns
// their unique ping URL.
func Register(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("register: request received")
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("register: invalid body: %v", err)
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		user, err := s.CreateUser(req.ExpoPushToken)
		if err != nil {
			log.Printf("register: create user failed: %v", err)
			http.Error(w, "could not create user", http.StatusInternalServerError)
			return
		}

		log.Printf("register: created user id=%s identifier=%s", user.ID, user.Token)
		json.NewEncoder(w).Encode(registerResponse{Identifier: user.Token})
	}
}
