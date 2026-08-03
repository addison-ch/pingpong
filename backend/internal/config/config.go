package config

import "os"

type Config struct {
	Port            string
	ExpoAccessToken string
	DatabaseURL     string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8080"),
		ExpoAccessToken: os.Getenv("EXPO_ACCESS_TOKEN"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
