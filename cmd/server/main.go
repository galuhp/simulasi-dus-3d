package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/galuhp/simulasi-dus-3d/internal/auth"
	"github.com/galuhp/simulasi-dus-3d/internal/config"
	"github.com/galuhp/simulasi-dus-3d/internal/db"
	"github.com/galuhp/simulasi-dus-3d/internal/handler"
	"github.com/galuhp/simulasi-dus-3d/internal/payment"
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

	authSvc := auth.NewService(sqlDB, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.AppBaseURL)
	loginLimiter := auth.NewRateLimiter(15, 1*time.Minute)
	uploadLimiter := auth.NewRateLimiter(20, 1*time.Minute)

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "/data/uploads"
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(authSvc.Middleware)

	catH := &handler.CatalogHandler{DB: sqlDB}
	quoteH := &handler.QuotationHandler{DB: sqlDB}
	orderH := &handler.OrderHandler{
		DB:        sqlDB,
		UploadDir: uploadDir,
		Payment:   &payment.ManualTransferProvider{},
	}
	adminH := &handler.AdminHandler{DB: sqlDB, UploadDir: uploadDir}

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", catH.Health)
		r.Get("/catalog", catH.GetCatalog)

		r.Get("/auth/me", authSvc.HandleMe)
		r.With(loginLimiter.Middleware).Post("/auth/register", authSvc.HandleRegister)
		r.With(loginLimiter.Middleware).Post("/auth/login", authSvc.HandleLogin)
		r.Post("/auth/logout", authSvc.HandleLogout)
		r.Get("/auth/google/login", authSvc.HandleGoogleLogin)
		r.Get("/auth/google/callback", authSvc.HandleGoogleCallback)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAuth)
			r.Post("/quotations", quoteH.Create)
			r.Get("/quotations", quoteH.List)
			r.Get("/quotations/{id}/pdf", quoteH.DownloadPDF)

			r.Post("/orders", orderH.Create)
			r.Get("/orders", orderH.List)
			r.With(uploadLimiter.Middleware).Post("/orders/{id}/design", orderH.UploadDesign)
			r.With(uploadLimiter.Middleware).Post("/orders/{id}/payment-proof", orderH.UploadPaymentProof)
			r.Get("/orders/{id}/dieline-template", orderH.DownloadDielineTemplate)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(auth.RequireAdmin)
			r.Get("/orders", adminH.ListOrders)
			r.Patch("/orders/{id}/status", adminH.UpdateOrderStatus)
			r.Get("/uploads/{filename}", adminH.ServeUpload)
			r.Get("/customers", adminH.ListCustomers)
			r.Get("/master/{resource}", adminH.MasterList)
			r.Post("/master/{resource}", adminH.MasterSave)
			r.Put("/master/{resource}/{id}", adminH.MasterSave)
			r.Delete("/master/{resource}/{id}", adminH.MasterDelete)
		})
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
