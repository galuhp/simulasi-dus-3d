package config

import "os"

type Config struct {
	Port               string
	DBDSN              string
	StaticDir          string
	GoogleClientID     string
	GoogleClientSecret string
	AppBaseURL         string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "app:app@tcp(localhost:3306)/simulasi_dus?parseTime=true&multiStatements=true"
	}
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./web/dist"
	}
	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:" + port
	}
	return Config{
		Port:               port,
		DBDSN:              dsn,
		StaticDir:          staticDir,
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		AppBaseURL:         baseURL,
	}
}
