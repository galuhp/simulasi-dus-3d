package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/galuhp/simulasi-dus-3d/internal/config"
	"github.com/galuhp/simulasi-dus-3d/internal/db"
	"github.com/galuhp/simulasi-dus-3d/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg := config.Load()

	sqlDB, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer sqlDB.Close()

	for i := 0; i < 30; i++ {
		if err := sqlDB.Ping(); err == nil {
			break
		}
		log.Printf("menunggu MariaDB siap (%d/30)...", i+1)
		time.Sleep(2 * time.Second)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("koneksi MariaDB gagal: %v", err)
	}

	if err := db.RunMigrations(sqlDB); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	catH := &handler.CatalogHandler{DB: sqlDB}
	r.Route("/api", func(r chi.Router) {
		r.Get("/health", catH.Health)
		r.Get("/catalog", catH.GetCatalog)
	})

	// Serve Vue SPA static files
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		reqPath := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		fullPath := filepath.Join(cfg.StaticDir, reqPath)
		if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
			http.ServeFile(w, r, fullPath)
			return
		}
		http.ServeFile(w, r, filepath.Join(cfg.StaticDir, "index.html"))
	})

	log.Printf("Server berjalan di :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
