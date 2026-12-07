package config

import "os"

type Config struct {
	Port      string
	DBDSN     string
	StaticDir string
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
	return Config{
		Port:      port,
		DBDSN:     dsn,
		StaticDir: staticDir,
	}
}
