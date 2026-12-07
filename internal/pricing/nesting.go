package pricing

import "math"

type NestingInput struct {
	DielineW  float64 `json:"dieline_w"`
	DielineH  float64 `json:"dieline_h"`
	PlanoW    float64 `json:"plano_w"`
	PlanoH    float64 `json:"plano_h"`
	GripperCm float64 `json:"gripper_cm"`
	KerfCm    float64 `json:"kerf_cm"`
}

type NestingResult struct {
	Up            int     `json:"up"`
	Cols          int     `json:"cols"`
	Rows          int     `json:"rows"`
	Rotated       bool    `json:"rotated"`
	ItemW         float64 `json:"item_w"`
	ItemH         float64 `json:"item_h"`
	EfficiencyPct float64 `json:"efficiency_pct"`
	WasteAreaCm2  float64 `json:"waste_area_cm2"`
}

// CalculateNesting menyusun bounding-box dieline dalam baris dengan rotasi 0/90 derajat
// dan memilih susunan dengan jumlah up terbanyak.
func CalculateNesting(in NestingInput) NestingResult {
	usableW := in.PlanoW - in.GripperCm
	usableH := in.PlanoH - in.GripperCm
	if usableW <= 0 || usableH <= 0 || in.DielineW <= 0 || in.DielineH <= 0 {
		return NestingResult{}
	}

	calcGrid := func(w, h float64) (cols, rows, up int) {
		cols = int(math.Floor((usableW + in.KerfCm) / (w + in.KerfCm)))
		rows = int(math.Floor((usableH + in.KerfCm) / (h + in.KerfCm)))
		if cols < 0 {
			cols = 0
		}
		if rows < 0 {
			rows = 0
		}
		return cols, rows, cols * rows
	}

	cols0, rows0, up0 := calcGrid(in.DielineW, in.DielineH)
	cols90, rows90, up90 := calcGrid(in.DielineH, in.DielineW)

	rotated := false
	cols, rows, up := cols0, rows0, up0
	itemW, itemH := in.DielineW, in.DielineH
	if up90 > up0 {
		rotated = true
		cols, rows, up = cols90, rows90, up90
		itemW, itemH = in.DielineH, in.DielineW
	}

	planoArea := in.PlanoW * in.PlanoH
	usedArea := float64(up) * in.DielineW * in.DielineH
	eff := 0.0
	if planoArea > 0 {
		eff = math.Round((usedArea/planoArea)*10000) / 100
	}
	waste := math.Round((planoArea-usedArea)*100) / 100

	return NestingResult{
		Up:            up,
		Cols:          cols,
		Rows:          rows,
		Rotated:       rotated,
		ItemW:         itemW,
		ItemH:         itemH,
		EfficiencyPct: eff,
		WasteAreaCm2:  waste,
	}
}
