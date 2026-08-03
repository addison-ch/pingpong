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

// Register creates an account for the given push token and returns its
// unique ping identifier.
func Register(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("register: request received")
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("register: invalid body: %v", err)
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		account, err := s.CreateAccount(req.ExpoPushToken)
		if err != nil {
			log.Printf("register: create account failed: %v", err)
			http.Error(w, "could not create account", http.StatusInternalServerError)
			return
		}

		log.Printf("register: created account id=%s identifier=%s", account.ID, account.Token)
		json.NewEncoder(w).Encode(registerResponse{Identifier: account.Token})
	}
}
