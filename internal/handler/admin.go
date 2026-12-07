package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	DB        *sql.DB
	UploadDir string
}

func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")
	query := `
		SELECT o.id, o.order_number, o.quotation_id, q.quote_number, o.qty, o.total_price, o.price_per_pcs,
		       o.customer_name, o.customer_phone, o.shipping_address, o.payment_type, o.payment_amount,
		       COALESCE(o.payment_proof_path,''), COALESCE(o.design_file_path,''), o.status, COALESCE(o.revision_note,''),
		       o.created_at, q.spec_json
		FROM orders o
		JOIN quotations q ON q.id = o.quotation_id
	`
	var args []any
	if statusFilter != "" && statusFilter != "semua" {
		query += ` WHERE o.status = ?`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY o.id DESC`

	rows, err := h.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		http.Error(w, "Gagal memuat pesanan", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list := []OrderDTO{}
	for rows.Next() {
		var o OrderDTO
		var specStr string
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.QuotationID, &o.QuoteNumber, &o.Qty, &o.TotalPrice, &o.PricePerPcs,
			&o.CustomerName, &o.CustomerPhone, &o.ShippingAddress, &o.PaymentType, &o.PaymentAmount,
			&o.PaymentProofPath, &o.DesignFilePath, &o.Status, &o.RevisionNote, &o.CreatedAt, &specStr); err != nil {
			http.Error(w, "Gagal membaca pesanan", http.StatusInternalServerError)
			return
		}
		_ = json.Unmarshal([]byte(specStr), &o.Spec)

		hRows, err := h.DB.QueryContext(r.Context(), `SELECT status, COALESCE(note,''), created_at FROM order_status_history WHERE order_id = ? ORDER BY id ASC`, o.ID)
		if err == nil {
			for hRows.Next() {
				var hi OrderHistoryDTO
				if err := hRows.Scan(&hi.Status, &hi.Note, &hi.CreatedAt); err == nil {
					o.History = append(o.History, hi)
				}
			}
			hRows.Close()
		}
		list = append(list, o)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}
	var req struct {
		Status       string `json:"status"`
		RevisionNote string `json:"revision_note"`
		HistoryNote  string `json:"history_note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		http.Error(w, "Status wajib diisi", http.StatusBadRequest)
		return
	}

	_, err = h.DB.ExecContext(r.Context(), `UPDATE orders SET status = ?, revision_note = ? WHERE id = ?`, req.Status, req.RevisionNote, id)
	if err != nil {
		http.Error(w, "Gagal memperbarui status", http.StatusInternalServerError)
		return
	}

	note := req.HistoryNote
	if note == "" {
		note = "Status diubah oleh admin menjadi " + req.Status
		if req.RevisionNote != "" {
			note += " (" + req.RevisionNote + ")"
		}
	}
	_, _ = h.DB.ExecContext(r.Context(), `INSERT INTO order_status_history (order_id, status, note) VALUES (?, ?, ?)`, id, req.Status, note)

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (h *AdminHandler) ServeUpload(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(chi.URLParam(r, "filename"))
	http.ServeFile(w, r, filepath.Join(h.UploadDir, filename))
}

func (h *AdminHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT u.id, u.name, u.email, u.role, u.created_at, COUNT(o.id) AS total_orders
		FROM users u
		LEFT JOIN orders o ON o.user_id = u.id
		GROUP BY u.id
		ORDER BY u.id DESC
	`)
	if err != nil {
		http.Error(w, "Gagal memuat pelanggan", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type customerRow struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Email       string `json:"email"`
		Role        string `json:"role"`
		CreatedAt   string `json:"created_at"`
		TotalOrders int    `json:"total_orders"`
	}
	list := []customerRow{}
	for rows.Next() {
		var c customerRow
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Role, &c.CreatedAt, &c.TotalOrders); err == nil {
			list = append(list, c)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (h *AdminHandler) MasterList(w http.ResponseWriter, r *http.Request) {
	res := chi.URLParam(r, "resource")
	w.Header().Set("Content-Type", "application/json")
	switch res {
	case "materials":
		rows, _ := h.DB.QueryContext(r.Context(), `SELECT id, code, name, gramasi, thickness_mm, active FROM materials ORDER BY id`)
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id, gramasi int
			var code, name string
			var thick float64
			var active bool
			_ = rows.Scan(&id, &code, &name, &gramasi, &thick, &active)
			out = append(out, map[string]any{"id": id, "code": code, "name": name, "gramasi": gramasi, "thickness_mm": thick, "active": active})
		}
		_ = json.NewEncoder(w).Encode(out)
	case "plano_sizes":
		rows, _ := h.DB.QueryContext(r.Context(), `SELECT id, name, width_cm, height_cm, active FROM plano_sizes ORDER BY id`)
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id int
			var name string
			var wcm, hcm float64
			var active bool
			_ = rows.Scan(&id, &name, &wcm, &hcm, &active)
			out = append(out, map[string]any{"id": id, "name": name, "width_cm": wcm, "height_cm": hcm, "active": active})
		}
		_ = json.NewEncoder(w).Encode(out)
	case "print_rates":
		rows, _ := h.DB.QueryContext(r.Context(), `SELECT id, code, name, setup_cost, rate_per_sheet, active FROM print_rates ORDER BY id`)
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id int
			var code, name string
			var setup, rate float64
			var active bool
			_ = rows.Scan(&id, &code, &name, &setup, &rate, &active)
			out = append(out, map[string]any{"id": id, "code": code, "name": name, "setup_cost": setup, "rate_per_sheet": rate, "active": active})
		}
		_ = json.NewEncoder(w).Encode(out)
	case "finishing_rates":
		rows, _ := h.DB.QueryContext(r.Context(), `SELECT id, code, name, unit_type, rate, active FROM finishing_rates ORDER BY id`)
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id int
			var code, name, unit string
			var rate float64
			var active bool
			_ = rows.Scan(&id, &code, &name, &unit, &rate, &active)
			out = append(out, map[string]any{"id": id, "code": code, "name": name, "unit_type": unit, "rate": rate, "active": active})
		}
		_ = json.NewEncoder(w).Encode(out)
	case "pricing_settings":
		var m, wPct, g, k, dBase, dRate, glue float64
		_ = h.DB.QueryRowContext(r.Context(), `SELECT margin_pct, waste_pct, gripper_cm, kerf_cm, die_cut_base_cost, die_cut_rate_per_sheet, glue_fold_rate_per_pcs FROM pricing_settings WHERE id=1`).
			Scan(&m, &wPct, &g, &k, &dBase, &dRate, &glue)
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"id": 1, "margin_pct": m, "waste_pct": wPct, "gripper_cm": g, "kerf_cm": k,
			"die_cut_base_cost": dBase, "die_cut_rate_per_sheet": dRate, "glue_fold_rate_per_pcs": glue,
		}})
	default:
		http.Error(w, "Resource tidak dikenal", http.StatusNotFound)
	}
}

func (h *AdminHandler) MasterSave(w http.ResponseWriter, r *http.Request) {
	res := chi.URLParam(r, "resource")
	idStr := chi.URLParam(r, "id")
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Body tidak valid", http.StatusBadRequest)
		return
	}

	var err error
	switch res {
	case "materials":
		if idStr == "" {
			_, err = h.DB.ExecContext(r.Context(), `INSERT INTO materials (code, name, gramasi, thickness_mm, active) VALUES (?, ?, ?, ?, 1)`,
				body["code"], body["name"], body["gramasi"], body["thickness_mm"])
		} else {
			_, err = h.DB.ExecContext(r.Context(), `UPDATE materials SET code=?, name=?, gramasi=?, thickness_mm=? WHERE id=?`,
				body["code"], body["name"], body["gramasi"], body["thickness_mm"], idStr)
		}
	case "plano_sizes":
		if idStr == "" {
			_, err = h.DB.ExecContext(r.Context(), `INSERT INTO plano_sizes (name, width_cm, height_cm, active) VALUES (?, ?, ?, 1)`,
				body["name"], body["width_cm"], body["height_cm"])
		} else {
			_, err = h.DB.ExecContext(r.Context(), `UPDATE plano_sizes SET name=?, width_cm=?, height_cm=? WHERE id=?`,
				body["name"], body["width_cm"], body["height_cm"], idStr)
		}
	case "print_rates":
		if idStr == "" {
			_, err = h.DB.ExecContext(r.Context(), `INSERT INTO print_rates (code, name, setup_cost, rate_per_sheet, active) VALUES (?, ?, ?, ?, 1)`,
				body["code"], body["name"], body["setup_cost"], body["rate_per_sheet"])
		} else {
			_, err = h.DB.ExecContext(r.Context(), `UPDATE print_rates SET code=?, name=?, setup_cost=?, rate_per_sheet=? WHERE id=?`,
				body["code"], body["name"], body["setup_cost"], body["rate_per_sheet"], idStr)
		}
	case "finishing_rates":
		if idStr == "" {
			_, err = h.DB.ExecContext(r.Context(), `INSERT INTO finishing_rates (code, name, unit_type, rate, active) VALUES (?, ?, ?, ?, 1)`,
				body["code"], body["name"], body["unit_type"], body["rate"])
		} else {
			_, err = h.DB.ExecContext(r.Context(), `UPDATE finishing_rates SET code=?, name=?, unit_type=?, rate=? WHERE id=?`,
				body["code"], body["name"], body["unit_type"], body["rate"], idStr)
		}
	case "pricing_settings":
		_, err = h.DB.ExecContext(r.Context(), `UPDATE pricing_settings SET margin_pct=?, waste_pct=?, gripper_cm=?, kerf_cm=?, die_cut_base_cost=?, die_cut_rate_per_sheet=?, glue_fold_rate_per_pcs=? WHERE id=1`,
			body["margin_pct"], body["waste_pct"], body["gripper_cm"], body["kerf_cm"], body["die_cut_base_cost"], body["die_cut_rate_per_sheet"], body["glue_fold_rate_per_pcs"])
	default:
		http.Error(w, "Resource tidak dikenal", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Gagal menyimpan: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (h *AdminHandler) MasterDelete(w http.ResponseWriter, r *http.Request) {
	res := chi.URLParam(r, "resource")
	idStr := chi.URLParam(r, "id")
	tableMap := map[string]string{
		"materials":       "materials",
		"plano_sizes":     "plano_sizes",
		"print_rates":     "print_rates",
		"finishing_rates": "finishing_rates",
	}
	tbl, ok := tableMap[res]
	if !ok {
		http.Error(w, "Tidak dapat menghapus resource ini", http.StatusBadRequest)
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), "DELETE FROM "+tbl+" WHERE id=?", idStr); err != nil {
		http.Error(w, "Gagal menghapus: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}
