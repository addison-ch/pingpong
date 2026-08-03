package api

import (
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/api/handlers"
	"github.com/addison-ch/pingpong/backend/internal/notification"
	"github.com/addison-ch/pingpong/backend/internal/store"
)

func NewRouter(s store.Store, notifier notification.Notifier) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", handlers.Register(s))
	mux.HandleFunc("POST /ping/{token}", handlers.Ping(s, notifier))
	mux.HandleFunc("GET /ping/{token}", handlers.Ping(s, notifier))
	mux.HandleFunc("GET /health", handlers.Health(s))

	return mux
}
