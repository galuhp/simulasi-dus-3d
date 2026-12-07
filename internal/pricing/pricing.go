package pricing

import "math"

type PricingInput struct {
	Qty                int     `json:"qty"`
	Up                 int     `json:"up"`
	WastePct           float64 `json:"waste_pct"`
	MarginPct          float64 `json:"margin_pct"`
	PricePerSheet      float64 `json:"price_per_sheet"`
	PrintSetupCost     float64 `json:"print_setup_cost"`
	PrintRatePerSheet  float64 `json:"print_rate_per_sheet"`
	FinishingUnitType  string  `json:"finishing_unit_type"` // "per_sheet" | "per_pcs"
	FinishingRate      float64 `json:"finishing_rate"`
	DieCutBaseCost     float64 `json:"die_cut_base_cost"`
	DieCutRatePerSheet float64 `json:"die_cut_rate_per_sheet"`
	NeedsGlue          bool    `json:"needs_glue"`
	GlueFoldRatePerPcs float64 `json:"glue_fold_rate_per_pcs"`
}

type PricingResult struct {
	SheetsNeeded  int     `json:"sheets_needed"`
	TotalPrice    float64 `json:"total_price"`
	PricePerPcs   float64 `json:"price_per_pcs"`
}

// CalculatePrice menghitung harga final dan harga per pcs berdasarkan rumus standar percetakan.
func CalculatePrice(in PricingInput) PricingResult {
	if in.Qty <= 0 || in.Up <= 0 {
		return PricingResult{}
	}

	// lembar_dibutuhkan = ceil(ceil(qty / up) * (1 + waste%))
	baseSheets := math.Ceil(float64(in.Qty) / float64(in.Up))
	sheets := int(math.Ceil(baseSheets * (1.0 + in.WastePct)))

	biayaBahan := float64(sheets) * in.PricePerSheet
	biayaCetak := in.PrintSetupCost + float64(sheets)*in.PrintRatePerSheet

	var biayaFinishing float64
	if in.FinishingUnitType == "per_pcs" {
		biayaFinishing = float64(in.Qty) * in.FinishingRate
	} else {
		biayaFinishing = float64(sheets) * in.FinishingRate
	}

	biayaPisau := in.DieCutBaseCost + float64(sheets)*in.DieCutRatePerSheet

	var biayaLemLipat float64
	if in.NeedsGlue {
		biayaLemLipat = float64(in.Qty) * in.GlueFoldRatePerPcs
	}

	subtotal := biayaBahan + biayaCetak + biayaFinishing + biayaPisau + biayaLemLipat
	hargaFinal := math.Round(subtotal * (1.0 + in.MarginPct))
	hargaPerPcs := math.Round(hargaFinal / float64(in.Qty))

	return PricingResult{
		SheetsNeeded: sheets,
		TotalPrice:   hargaFinal,
		PricePerPcs:  hargaPerPcs,
	}
}
