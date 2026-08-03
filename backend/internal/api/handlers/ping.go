package handlers

import (
	"log"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/notification"
	"github.com/addison-ch/pingpong/backend/internal/store"
)

// Ping looks up the user for {token} and sends them a push notification.
func Ping(s store.Store, notifier notification.Notifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		log.Printf("ping: request received method=%s token=%s", r.Method, token)

		user, err := s.GetUserByToken(token)
		if err != nil {
			log.Printf("ping: user not found for token=%s: %v", token, err)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// TODO: allow title/body to be customized via query params or request body.
		if err := notifier.Send(user.ExpoPushToken, "Ping!", "Get back to work son"); err != nil {
			log.Printf("ping: send failed for token=%s: %v", token, err)
			http.Error(w, "failed to send notification", http.StatusBadGateway)
			return
		}

		log.Printf("ping: notification sent for token=%s user=%s", token, user.ID)
		w.WriteHeader(http.StatusNoContent)
	}
}
