package main

import (
	"log"
	"net/http"

	"github.com/addison-ch/pingpong/backend/internal/api"
	"github.com/addison-ch/pingpong/backend/internal/config"
	"github.com/addison-ch/pingpong/backend/internal/notification"
	"github.com/addison-ch/pingpong/backend/internal/store"
)

func main() {
	cfg := config.Load()

	// Falls back to the in-memory store when DATABASE_URL is unset.
	var s store.Store = store.NewMemoryStore()
	if cfg.DatabaseURL != "" {
		pg, err := store.NewPostgresStore(cfg.DatabaseURL)
		if err != nil {
			log.Fatal(err)
		}
		s = pg
	}

	notifier := notification.NewExpoClient(cfg.ExpoAccessToken)
	router := api.NewRouter(s, notifier)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
