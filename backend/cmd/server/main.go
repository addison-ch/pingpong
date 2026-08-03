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

	s := store.NewMemoryStore()
	notifier := notification.NewExpoClient(cfg.ExpoAccessToken)
	router := api.NewRouter(s, notifier)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
