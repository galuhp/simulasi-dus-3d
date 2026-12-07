package pricing

import "math"

// ComputeDielineBounds menghitung ukuranTotal (w, h) dieline di server
// menggunakan rumus yang sama persis dengan /web/src/core/dieline/*.js.
func ComputeDielineBounds(modelCode string, p, l, t, tebalBahanMm float64) (w, h float64, ok bool) {
	tol := (tebalBahanMm / 10.0) * 1.5
	switch modelCode {
	case "straight_tuck_end":
		glueFlap := 1.5
		tuckLen := math.Min(math.Max(l*0.55, 1.5), 2.5)
		w = math.Round((2*p+2*l+glueFlap)*100) / 100
		h = math.Round((t+2*(l+tol+tuckLen))*100) / 100
		return w, h, true
	case "mailer_box":
		tuckLen := math.Min(math.Max(t*0.6, 1.5), 3.0)
		earLen := math.Min(math.Max(l*0.25, 1.5), 3.0)
		w = math.Round((p+2*math.Max(t, earLen))*100) / 100
		h = math.Round((2*l+2*t+tol+tuckLen)*100) / 100
		return w, h, true
	case "lid_base_box":
		gap := (tebalBahanMm / 10.0) * 2.0
		tLid := math.Round(math.Min(t*0.45, 4.0)*100) / 100
		pLid := math.Round((p+gap)*100) / 100
		lLid := math.Round((l+gap)*100) / 100
		w = math.Round(((p+2*t)+(pLid+2*tLid)+2.0)*100) / 100
		h = math.Round(math.Max(l+2*t, lLid+2*tLid)*100) / 100
		return w, h, true
	case "reverse_tuck_end", "snap_lock_bottom", "auto_lock_bottom":
		glueFlap := 1.5
		tuckLen := math.Min(math.Max(l*0.55, 1.5), 2.5)
		w = math.Round((2*p+2*l+glueFlap)*100) / 100
		h = math.Round((t+2*(l+tol+tuckLen))*100) / 100
		return w, h, true
	case "sleeve_tray":
		w = math.Round(((2*p+2*l+1.5)+(p+2*t)+2.0)*100) / 100
		h = math.Round(math.Max(t+2.0, l+2*t)*100) / 100
		return w, h, true
	case "lunch_box":
		w = math.Round((p+2*t+2.0)*100) / 100
		h = math.Round((2*l+2*t+2.5)*100) / 100
		return w, h, true
	default:
		return 0, 0, false
	}
}
