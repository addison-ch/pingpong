package handlers

import (
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/notification"
	"github.com/addison-ch/pingpong/backend/internal/store"
)

// Ping looks up the user for {token} and sends them a push notification.
func Ping(s store.Store, notifier notification.Notifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")

		user, err := s.GetUserByToken(token)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// TODO: allow title/body to be customized via query params or request body.
		if err := notifier.Send(user.ExpoPushToken, "Ping!", "You've got a ping."); err != nil {
			http.Error(w, "failed to send notification", http.StatusBadGateway)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
