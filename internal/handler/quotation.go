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
	"github.com/galuhp/simulasi-dus-3d/internal/pricing"
	"github.com/go-chi/chi/v5"
	"github.com/jung-kurt/gofpdf"
)

type QuotationHandler struct {
	DB *sql.DB
}

var qtyTiers = []int{1000, 5000, 10000, 20000, 50000}

type QuotationSpec struct {
	ModelCode     string  `json:"model_code"`
	ModelName     string  `json:"model_name"`
	P             float64 `json:"p"`
	L             float64 `json:"l"`
	T             float64 `json:"t"`
	Qty           int     `json:"qty"`
	MaterialID    int     `json:"material_id"`
	MaterialName  string  `json:"material_name"`
	PlanoID       int     `json:"plano_id"`
	PlanoName     string  `json:"plano_name"`
	PrintRateID   int     `json:"print_rate_id"`
	PrintName     string  `json:"print_name"`
	FinishingID   int     `json:"finishing_id"`
	FinishingName string  `json:"finishing_name"`
	DielineW      float64 `json:"dieline_w"`
	DielineH      float64 `json:"dieline_h"`
	Up            int     `json:"up"`
}

type TierPrice struct {
	Qty         int     `json:"qty"`
	TotalPrice  float64 `json:"total_price"`
	PricePerPcs float64 `json:"price_per_pcs"`
}

type QuotationDTO struct {
	ID          int           `json:"id"`
	QuoteNumber string        `json:"quote_number"`
	Status      string        `json:"status"`
	TotalPrice  float64       `json:"total_price"`
	PricePerPcs float64       `json:"price_per_pcs"`
	ExpiresAt   time.Time     `json:"expires_at"`
	CreatedAt   time.Time     `json:"created_at"`
	Spec        QuotationSpec `json:"spec"`
	TierPrices  []TierPrice   `json:"tier_prices"`
}

func (h *QuotationHandler) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		ModelCode   string  `json:"model_code"`
		P           float64 `json:"p"`
		L           float64 `json:"l"`
		T           float64 `json:"t"`
		Qty         int     `json:"qty"`
		MaterialID  int     `json:"material_id"`
		PlanoID     int     `json:"plano_id"`
		PrintRateID int     `json:"print_rate_id"`
		FinishingID int     `json:"finishing_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Input tidak valid", http.StatusBadRequest)
		return
	}

	cat, err := db.GetCatalog(r.Context(), h.DB)
	if err != nil {
		http.Error(w, "Gagal memuat master tarif", http.StatusInternalServerError)
		return
	}

	var model *db.BoxModel
	for i := range cat.BoxModels {
		if cat.BoxModels[i].Code == req.ModelCode {
			model = &cat.BoxModels[i]
			break
		}
	}
	if model == nil {
		http.Error(w, "Model dus tidak ditemukan", http.StatusBadRequest)
		return
	}
	if req.P < model.MinP || req.P > model.MaxP || req.L < model.MinL || req.L > model.MaxL || req.T < model.MinT || req.T > model.MaxT || req.Qty < 100 {
		http.Error(w, "Ukuran atau jumlah di luar batas yang diizinkan", http.StatusBadRequest)
		return
	}

	var mat *db.Material
	for i := range cat.Materials {
		if cat.Materials[i].ID == req.MaterialID {
			mat = &cat.Materials[i]
			break
		}
	}
	var plano *db.PlanoSize
	for i := range cat.PlanoSizes {
		if cat.PlanoSizes[i].ID == req.PlanoID {
			plano = &cat.PlanoSizes[i]
			break
		}
	}
	var pr *db.PrintRate
	for i := range cat.PrintRates {
		if cat.PrintRates[i].ID == req.PrintRateID {
			pr = &cat.PrintRates[i]
			break
		}
	}
	var fin *db.FinishingRate
	for i := range cat.FinishingRates {
		if cat.FinishingRates[i].ID == req.FinishingID {
			fin = &cat.FinishingRates[i]
			break
		}
	}
	if mat == nil || plano == nil || pr == nil || fin == nil {
		http.Error(w, "Pilihan bahan, plano, cetak, atau finishing tidak valid", http.StatusBadRequest)
		return
	}

	var pricePerSheet float64
	foundPrice := false
	for _, mp := range cat.MaterialPlanoPrices {
		if mp.MaterialID == mat.ID && mp.PlanoID == plano.ID {
			pricePerSheet = mp.PricePerSheet
			foundPrice = true
			break
		}
	}
	if !foundPrice {
		http.Error(w, "Harga bahan untuk plano ini tidak tersedia", http.StatusBadRequest)
		return
	}

	dlW, dlH, ok := pricing.ComputeDielineBounds(model.Code, req.P, req.L, req.T, mat.ThicknessMm)
	if !ok {
		http.Error(w, "Gagal menghitung dieline", http.StatusBadRequest)
		return
	}

	nest := pricing.CalculateNesting(pricing.NestingInput{
		DielineW:  dlW,
		DielineH:  dlH,
		PlanoW:    plano.WidthCm,
		PlanoH:    plano.HeightCm,
		GripperCm: cat.PricingSettings.GripperCm,
		KerfCm:    cat.PricingSettings.KerfCm,
	})
	if nest.Up <= 0 {
		http.Error(w, "Ukuran dus melebihi kapasitas plano", http.StatusBadRequest)
		return
	}

	calcForQty := func(q int) pricing.PricingResult {
		return pricing.CalculatePrice(pricing.PricingInput{
			Qty:                q,
			Up:                 nest.Up,
			WastePct:           cat.PricingSettings.WastePct,
			MarginPct:          cat.PricingSettings.MarginPct,
			PricePerSheet:      pricePerSheet,
			PrintSetupCost:     pr.SetupCost,
			PrintRatePerSheet:  pr.RatePerSheet,
			FinishingUnitType:  fin.UnitType,
			FinishingRate:      fin.Rate,
			DieCutBaseCost:     cat.PricingSettings.DieCutBaseCost,
			DieCutRatePerSheet: cat.PricingSettings.DieCutRatePerSheet,
			NeedsGlue:          model.NeedsGlue,
			GlueFoldRatePerPcs: cat.PricingSettings.GlueFoldRatePerPcs,
		})
	}

	mainRes := calcForQty(req.Qty)
	var tiers []TierPrice
	for _, q := range qtyTiers {
		r := calcForQty(q)
		tiers = append(tiers, TierPrice{Qty: q, TotalPrice: r.TotalPrice, PricePerPcs: r.PricePerPcs})
	}

	spec := QuotationSpec{
		ModelCode:     model.Code,
		ModelName:     model.Name,
		P:             req.P,
		L:             req.L,
		T:             req.T,
		Qty:           req.Qty,
		MaterialID:    mat.ID,
		MaterialName:  mat.Name,
		PlanoID:       plano.ID,
		PlanoName:     plano.Name,
		PrintRateID:   pr.ID,
		PrintName:     pr.Name,
		FinishingID:   fin.ID,
		FinishingName: fin.Name,
		DielineW:      dlW,
		DielineH:      dlH,
		Up:            nest.Up,
	}

	specBytes, _ := json.Marshal(spec)
	tiersBytes, _ := json.Marshal(tiers)

	// Nomor otomatis: QT-YYYYMM-0001
	prefix := "QT-" + time.Now().Format("200601") + "-"
	var count int
	_ = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM quotations WHERE quote_number LIKE ?`, prefix+"%").Scan(&count)
	quoteNumber := fmt.Sprintf("%s%04d", prefix, count+1)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	res, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO quotations (quote_number, user_id, model_code, p, l, t, qty, material_id, plano_id, print_rate_id, finishing_id, spec_json, tier_prices_json, total_price, price_per_pcs, status, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'aktif', ?)
	`, quoteNumber, u.ID, model.Code, req.P, req.L, req.T, req.Qty, mat.ID, plano.ID, pr.ID, fin.ID, string(specBytes), string(tiersBytes), mainRes.TotalPrice, mainRes.PricePerPcs, expiresAt)
	if err != nil {
		http.Error(w, "Gagal menyimpan penawaran: "+err.Error(), http.StatusInternalServerError)
		return
	}
	qid, _ := res.LastInsertId()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(QuotationDTO{
		ID:          int(qid),
		QuoteNumber: quoteNumber,
		Status:      "aktif",
		TotalPrice:  mainRes.TotalPrice,
		PricePerPcs: mainRes.PricePerPcs,
		ExpiresAt:   expiresAt,
		CreatedAt:   time.Now(),
		Spec:        spec,
		TierPrices:  tiers,
	})
}

func (h *QuotationHandler) List(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Auto-expire
	_, _ = h.DB.ExecContext(r.Context(), `UPDATE quotations SET status='kedaluwarsa' WHERE status='aktif' AND expires_at < NOW()`)

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, quote_number, status, total_price, price_per_pcs, expires_at, created_at, spec_json, tier_prices_json
		FROM quotations WHERE user_id = ? ORDER BY id DESC
	`, u.ID)
	if err != nil {
		http.Error(w, "Gagal memuat penawaran", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list := []QuotationDTO{}
	for rows.Next() {
		var q QuotationDTO
		var specStr, tiersStr string
		if err := rows.Scan(&q.ID, &q.QuoteNumber, &q.Status, &q.TotalPrice, &q.PricePerPcs, &q.ExpiresAt, &q.CreatedAt, &specStr, &tiersStr); err != nil {
			http.Error(w, "Gagal membaca data", http.StatusInternalServerError)
			return
		}
		_ = json.Unmarshal([]byte(specStr), &q.Spec)
		_ = json.Unmarshal([]byte(tiersStr), &q.TierPrices)
		list = append(list, q)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (h *QuotationHandler) DownloadPDF(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	var q QuotationDTO
	var specStr, tiersStr string
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT id, quote_number, status, total_price, price_per_pcs, expires_at, created_at, spec_json, tier_prices_json
		FROM quotations WHERE id = ? AND user_id = ?
	`, id, u.ID).Scan(&q.ID, &q.QuoteNumber, &q.Status, &q.TotalPrice, &q.PricePerPcs, &q.ExpiresAt, &q.CreatedAt, &specStr, &tiersStr)
	if err != nil {
		http.Error(w, "Penawaran tidak ditemukan", http.StatusNotFound)
		return
	}
	_ = json.Unmarshal([]byte(specStr), &q.Spec)
	_ = json.Unmarshal([]byte(tiersStr), &q.TierPrices)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Header / Logo
	pdf.SetFillColor(37, 99, 235)
	pdf.Rect(15, 12, 12, 12, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 11)
	pdf.SetXY(15, 15)
	pdf.CellFormat(12, 6, "D3", "", 0, "C", false, 0, "")

	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Arial", "B", 16)
	pdf.SetXY(30, 12)
	pdf.Cell(0, 7, "PENAWARAN HARGA KEMASAN")
	pdf.SetFont("Arial", "", 10)
	pdf.SetXY(30, 19)
	pdf.Cell(0, 5, fmt.Sprintf("No: %s  |  Berlaku s/d: %s  |  Status: %s", q.QuoteNumber, q.ExpiresAt.Format("02 Jan 2006"), q.Status))

	// Ringkasan Spesifikasi
	pdf.Ln(14)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(0, 7, "Ringkasan Spesifikasi")
	pdf.Ln(7)
	pdf.SetFont("Arial", "", 10)
	specs := [][]string{
		{"Model Dus", q.Spec.ModelName},
		{"Ukuran (P x L x T)", fmt.Sprintf("%.1f x %.1f x %.1f cm", q.Spec.P, q.Spec.L, q.Spec.T)},
		{"Bahan & Gramasi", q.Spec.MaterialName},
		{"Plano & Kapasitas", fmt.Sprintf("%s (%d up)", q.Spec.PlanoName, q.Spec.Up)},
		{"Warna Cetak", q.Spec.PrintName},
		{"Finishing", q.Spec.FinishingName},
	}
	for _, row := range specs {
		pdf.CellFormat(50, 6, row[0], "1", 0, "L", false, 0, "")
		pdf.CellFormat(130, 6, row[1], "1", 1, "L", false, 0, "")
	}

	// Sketsa Dieline
	pdf.Ln(5)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(0, 7, fmt.Sprintf("Sketsa Ukuran Bentangan Dieline (%.1f x %.1f cm)", q.Spec.DielineW, q.Spec.DielineH))
	pdf.Ln(8)
	boxW := 70.0
	boxH := 35.0
	if q.Spec.DielineW > 0 {
		boxH = boxW * (q.Spec.DielineH / q.Spec.DielineW)
		if boxH > 45 {
			boxH = 45
		}
	}
	yPos := pdf.GetY()
	pdf.SetDrawColor(37, 99, 235)
	pdf.SetFillColor(239, 246, 255)
	pdf.Rect(15, yPos, boxW, boxH, "DF")
	pdf.SetXY(15, yPos+boxH/2-3)
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(boxW, 6, fmt.Sprintf("%.1f x %.1f cm", q.Spec.DielineW, q.Spec.DielineH), "", 1, "C", false, 0, "")
	pdf.SetY(yPos + boxH + 6)

	// Tabel Tier Qty
	pdf.SetDrawColor(200, 200, 200)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(0, 7, "Daftar Harga per Jumlah (Tier Qty)")
	pdf.Ln(7)
	pdf.SetFillColor(241, 245, 249)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(50, 7, "Jumlah (pcs)", "1", 0, "L", true, 0, "")
	pdf.CellFormat(60, 7, "Harga / pcs", "1", 0, "R", true, 0, "")
	pdf.CellFormat(70, 7, "Total Harga", "1", 1, "R", true, 0, "")

	pdf.SetFont("Arial", "", 10)
	for _, t := range q.TierPrices {
		pdf.CellFormat(50, 6, fmt.Sprintf("%d pcs", t.Qty), "1", 0, "L", false, 0, "")
		pdf.CellFormat(60, 6, fmt.Sprintf("Rp %.0f", t.PricePerPcs), "1", 0, "R", false, 0, "")
		pdf.CellFormat(70, 6, fmt.Sprintf("Rp %.0f", t.TotalPrice), "1", 1, "R", false, 0, "")
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.pdf", q.QuoteNumber))
	_ = pdf.Output(w)
}
