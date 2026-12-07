package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/galuhp/simulasi-dus-3d/internal/db"
)

type CatalogHandler struct {
	DB *sql.DB
}

func (h *CatalogHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *CatalogHandler) GetCatalog(w http.ResponseWriter, r *http.Request) {
	cat, err := db.GetCatalog(r.Context(), h.DB)
	if err != nil {
		http.Error(w, "gagal memuat katalog: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cat)
}
