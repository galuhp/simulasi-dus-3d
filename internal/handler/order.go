package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/galuhp/simulasi-dus-3d/internal/auth"
	"github.com/galuhp/simulasi-dus-3d/internal/db"
	"github.com/galuhp/simulasi-dus-3d/internal/payment"
	"github.com/galuhp/simulasi-dus-3d/internal/pricing"
	"github.com/galuhp/simulasi-dus-3d/internal/upload"
	"github.com/go-chi/chi/v5"
)

type OrderHandler struct {
	DB        *sql.DB
	UploadDir string
	Payment   payment.PaymentProvider
}

type OrderHistoryDTO struct {
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderDTO struct {
	ID               int                         `json:"id"`
	OrderNumber      string                      `json:"order_number"`
	QuotationID      int                         `json:"quotation_id"`
	QuoteNumber      string                      `json:"quote_number"`
	Qty              int                         `json:"qty"`
	TotalPrice       float64                     `json:"total_price"`
	PricePerPcs      float64                     `json:"price_per_pcs"`
	CustomerName     string                      `json:"customer_name"`
	CustomerPhone    string                      `json:"customer_phone"`
	ShippingAddress  string                      `json:"shipping_address"`
	PaymentType      string                      `json:"payment_type"`
	PaymentAmount    float64                     `json:"payment_amount"`
	PaymentProofPath string                      `json:"payment_proof_path"`
	DesignFilePath   string                      `json:"design_file_path"`
	Status           string                      `json:"status"`
	RevisionNote     string                      `json:"revision_note"`
	CreatedAt        time.Time                   `json:"created_at"`
	Spec             QuotationSpec               `json:"spec"`
	PaymentInfo      *payment.PaymentInstruction `json:"payment_info,omitempty"`
	History          []OrderHistoryDTO           `json:"history"`
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		QuotationID     int    `json:"quotation_id"`
		Qty             int    `json:"qty"`
		CustomerName    string `json:"customer_name"`
		CustomerPhone   string `json:"customer_phone"`
		ShippingAddress string `json:"shipping_address"`
		PaymentType     string `json:"payment_type"` // "dp" | "lunas"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.QuotationID <= 0 || req.CustomerName == "" || req.CustomerPhone == "" || req.ShippingAddress == "" {
		http.Error(w, "Data pemesanan tidak lengkap", http.StatusBadRequest)
		return
	}
	if req.PaymentType != "dp" && req.PaymentType != "lunas" {
		req.PaymentType = "dp"
	}

	var qStatus, specStr string
	var qModelCode string
	var qP, qL, qT float64
	var qMatID, qPlanoID, qPrintID, qFinID int
	var qExpires time.Time
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT status, expires_at, model_code, p, l, t, material_id, plano_id, print_rate_id, finishing_id, spec_json
		FROM quotations WHERE id = ? AND user_id = ?
	`, req.QuotationID, u.ID).Scan(&qStatus, &qExpires, &qModelCode, &qP, &qL, &qT, &qMatID, &qPlanoID, &qPrintID, &qFinID, &specStr)
	if err != nil {
		http.Error(w, "Penawaran tidak ditemukan", http.StatusNotFound)
		return
	}
	if qStatus == "kedaluwarsa" || time.Now().After(qExpires) {
		_, _ = h.DB.ExecContext(r.Context(), `UPDATE quotations SET status='kedaluwarsa' WHERE id=?`, req.QuotationID)
		http.Error(w, "Penawaran sudah kedaluwarsa, silakan buat penawaran baru", http.StatusBadRequest)
		return
	}
	if qStatus == "dipesan" {
		http.Error(w, "Penawaran ini sudah dipesan", http.StatusBadRequest)
		return
	}

	// Hitung ulang harga di server untuk qty yang dipilih
	cat, err := db.GetCatalog(r.Context(), h.DB)
	if err != nil {
		http.Error(w, "Gagal memuat master tarif", http.StatusInternalServerError)
		return
	}
	var needsGlue bool
	for _, m := range cat.BoxModels {
		if m.Code == qModelCode {
			needsGlue = m.NeedsGlue
			break
		}
	}
	var thick float64 = 0.4
	for _, m := range cat.Materials {
		if m.ID == qMatID {
			thick = m.ThicknessMm
			break
		}
	}
	var planoW, planoH float64
	for _, pl := range cat.PlanoSizes {
		if pl.ID == qPlanoID {
			planoW, planoH = pl.WidthCm, pl.HeightCm
			break
		}
	}
	var pricePerSheet float64
	for _, mp := range cat.MaterialPlanoPrices {
		if mp.MaterialID == qMatID && mp.PlanoID == qPlanoID {
			pricePerSheet = mp.PricePerSheet
			break
		}
	}
	var printSetup, printRate float64
	for _, pr := range cat.PrintRates {
		if pr.ID == qPrintID {
			printSetup, printRate = pr.SetupCost, pr.RatePerSheet
			break
		}
	}
	var finType string
	var finRate float64
	for _, f := range cat.FinishingRates {
		if f.ID == qFinID {
			finType, finRate = f.UnitType, f.Rate
			break
		}
	}

	dlW, dlH, _ := pricing.ComputeDielineBounds(qModelCode, qP, qL, qT, thick)
	nest := pricing.CalculateNesting(pricing.NestingInput{
		DielineW: dlW, DielineH: dlH, PlanoW: planoW, PlanoH: planoH,
		GripperCm: cat.PricingSettings.GripperCm, KerfCm: cat.PricingSettings.KerfCm,
	})
	priceRes := pricing.CalculatePrice(pricing.PricingInput{
		Qty:                req.Qty,
		Up:                 nest.Up,
		WastePct:           cat.PricingSettings.WastePct,
		MarginPct:          cat.PricingSettings.MarginPct,
		PricePerSheet:      pricePerSheet,
		PrintSetupCost:     printSetup,
		PrintRatePerSheet:  printRate,
		FinishingUnitType:  finType,
		FinishingRate:      finRate,
		DieCutBaseCost:     cat.PricingSettings.DieCutBaseCost,
		DieCutRatePerSheet: cat.PricingSettings.DieCutRatePerSheet,
		NeedsGlue:          needsGlue,
		GlueFoldRatePerPcs: cat.PricingSettings.GlueFoldRatePerPcs,
	})

	payAmount := priceRes.TotalPrice
	if req.PaymentType == "dp" {
		payAmount = priceRes.TotalPrice * 0.5
	}

	prefix := "ORD-" + time.Now().Format("200601") + "-"
	var count int
	_ = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM orders WHERE order_number LIKE ?`, prefix+"%").Scan(&count)
	orderNumber := fmt.Sprintf("%s%04d", prefix, count+1)

	res, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO orders (order_number, quotation_id, user_id, qty, total_price, price_per_pcs, customer_name, customer_phone, shipping_address, payment_type, payment_amount, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'menunggu_bayar')
	`, orderNumber, req.QuotationID, u.ID, req.Qty, priceRes.TotalPrice, priceRes.PricePerPcs, req.CustomerName, req.CustomerPhone, req.ShippingAddress, req.PaymentType, payAmount)
	if err != nil {
		http.Error(w, "Gagal membuat pesanan: "+err.Error(), http.StatusInternalServerError)
		return
	}
	oid, _ := res.LastInsertId()

	_, _ = h.DB.ExecContext(r.Context(), `INSERT INTO order_status_history (order_id, status, note) VALUES (?, 'menunggu_bayar', 'Pesanan dibuat, menunggu pembayaran')`, oid)
	_, _ = h.DB.ExecContext(r.Context(), `UPDATE quotations SET status='dipesan' WHERE id=?`, req.QuotationID)

	payInfo, _ := h.Payment.CreatePayment(r.Context(), payment.PaymentRequest{
		OrderNumber: orderNumber,
		Amount:      payAmount,
		Customer:    req.CustomerName,
	})

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":           oid,
		"order_number": orderNumber,
		"total_price":  priceRes.TotalPrice,
		"payment_info": payInfo,
	})
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT o.id, o.order_number, o.quotation_id, q.quote_number, o.qty, o.total_price, o.price_per_pcs,
		       o.customer_name, o.customer_phone, o.shipping_address, o.payment_type, o.payment_amount,
		       COALESCE(o.payment_proof_path,''), COALESCE(o.design_file_path,''), o.status, COALESCE(o.revision_note,''),
		       o.created_at, q.spec_json
		FROM orders o
		JOIN quotations q ON q.id = o.quotation_id
		WHERE o.user_id = ?
		ORDER BY o.id DESC
	`, u.ID)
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
		o.PaymentInfo, _ = h.Payment.CreatePayment(r.Context(), payment.PaymentRequest{
			OrderNumber: o.OrderNumber, Amount: o.PaymentAmount, Customer: o.CustomerName,
		})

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

func (h *OrderHandler) UploadDesign(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var status string
	if err := h.DB.QueryRowContext(r.Context(), `SELECT status FROM orders WHERE id=? AND user_id=?`, id, u.ID).Scan(&status); err != nil {
		http.Error(w, "Pesanan tidak ditemukan", http.StatusNotFound)
		return
	}

	if err := r.ParseMultipartForm(upload.MaxDesignSize); err != nil {
		http.Error(w, "File terlalu besar (maks 50 MB)", http.StatusBadRequest)
		return
	}
	_, fh, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File desain wajib diunggah", http.StatusBadRequest)
		return
	}

	savedName, err := upload.SaveDesignFile(h.UploadDir, fh)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if status == "revisi_desain" {
		_, _ = h.DB.ExecContext(r.Context(), `UPDATE orders SET design_file_path=?, status='cek_desain' WHERE id=?`, savedName, id)
		_, _ = h.DB.ExecContext(r.Context(), `INSERT INTO order_status_history (order_id, status, note) VALUES (?, 'cek_desain', 'Pelanggan mengunggah ulang desain revisi')`, id)
	} else {
		_, _ = h.DB.ExecContext(r.Context(), `UPDATE orders SET design_file_path=? WHERE id=?`, savedName, id)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"file": savedName})
}

func (h *OrderHandler) UploadPaymentProof(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var status string
	if err := h.DB.QueryRowContext(r.Context(), `SELECT status FROM orders WHERE id=? AND user_id=?`, id, u.ID).Scan(&status); err != nil {
		http.Error(w, "Pesanan tidak ditemukan", http.StatusNotFound)
		return
	}

	if err := r.ParseMultipartForm(upload.MaxProofSize); err != nil {
		http.Error(w, "File terlalu besar (maks 10 MB)", http.StatusBadRequest)
		return
	}
	_, fh, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Bukti bayar wajib diunggah", http.StatusBadRequest)
		return
	}

	savedName, err := upload.SavePaymentProof(h.UploadDir, fh)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if status == "menunggu_bayar" {
		_, _ = h.DB.ExecContext(r.Context(), `UPDATE orders SET payment_proof_path=?, status='cek_desain' WHERE id=?`, savedName, id)
		_, _ = h.DB.ExecContext(r.Context(), `INSERT INTO order_status_history (order_id, status, note) VALUES (?, 'cek_desain', 'Bukti bayar diunggah, menunggu verifikasi & cek desain')`, id)
	} else {
		_, _ = h.DB.ExecContext(r.Context(), `UPDATE orders SET payment_proof_path=? WHERE id=?`, savedName, id)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"file": savedName})
}

func (h *OrderHandler) DownloadDielineTemplate(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var orderNum, specStr string
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT o.order_number, q.spec_json
		FROM orders o JOIN quotations q ON q.id = o.quotation_id
		WHERE o.id=? AND o.user_id=?
	`, id, u.ID).Scan(&orderNum, &specStr)
	if err != nil {
		http.Error(w, "Pesanan tidak ditemukan", http.StatusNotFound)
		return
	}
	var spec QuotationSpec
	_ = json.Unmarshal([]byte(specStr), &spec)

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%.1fcm" height="%.1fcm" viewBox="0 0 %.2f %.2f">
  <rect x="0" y="0" width="%.2f" height="%.2f" fill="none" stroke="#e11d48" stroke-width="0.1"/>
  <text x="%.2f" y="%.2f" font-size="1.2" text-anchor="middle" fill="#334155">%s — %s (%.1f x %.1f x %.1f cm)</text>
</svg>`, spec.DielineW, spec.DielineH, spec.DielineW, spec.DielineH, spec.DielineW, spec.DielineH, spec.DielineW/2, spec.DielineH/2, orderNum, spec.ModelName, spec.P, spec.L, spec.T)

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=template-%s.svg", orderNum))
	_, _ = w.Write([]byte(svg))
}
