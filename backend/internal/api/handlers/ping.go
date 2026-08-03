package handlers

import (
	"log"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/notification"
	"github.com/addison-ch/pingpong/backend/internal/store"
)

// Ping resolves {token} to an account and notifies every device on it.
func Ping(s store.Store, notifier notification.Notifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		log.Printf("ping: request received method=%s token=%s", r.Method, token)

		account, err := s.GetAccountByToken(token)
		if err != nil {
			log.Printf("ping: account not found for token=%s: %v", token, err)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		devices, err := s.ListDevices(account.ID)
		if err != nil {
			log.Printf("ping: list devices failed for account=%s: %v", account.ID, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		// TODO: allow title/body to be customized via query params or request body.
		var sent int
		for _, d := range devices {
			if err := notifier.Send(d.ExpoPushToken, "Ping!", "Get back to work son"); err != nil {
				log.Printf("ping: send failed for device=%s: %v", d.ID, err)
				continue
			}
			sent++
		}

		// Partial delivery still counts as success; only a total failure is an error.
		if sent == 0 && len(devices) > 0 {
			http.Error(w, "failed to send notification", http.StatusBadGateway)
			return
		}

		log.Printf("ping: notified %d/%d devices for account=%s", sent, len(devices), account.ID)
		w.WriteHeader(http.StatusNoContent)
	}
}
