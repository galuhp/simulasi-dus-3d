/**
 * Perhitungan harga dus (modul murni, tanpa dependensi DOM).
 * Rumus identik dengan backend Go (internal/pricing/pricing.go).
 */
export function calculatePrice({
  qty,
  up,
  waste_pct,
  margin_pct,
  price_per_sheet,
  print_setup_cost,
  print_rate_per_sheet,
  finishing_unit_type,
  finishing_rate,
  die_cut_base_cost,
  die_cut_rate_per_sheet,
  needs_glue,
  glue_fold_rate_per_pcs
}) {
  if (qty <= 0 || up <= 0) {
    return { sheets_needed: 0, total_price: 0, price_per_pcs: 0 }
  }

  // lembar_dibutuhkan = ceil(ceil(qty / up) * (1 + waste%))
  const baseSheets = Math.ceil(qty / up)
  const sheets_needed = Math.ceil(baseSheets * (1 + waste_pct))

  const biayaBahan = sheets_needed * price_per_sheet
  const biayaCetak = print_setup_cost + sheets_needed * print_rate_per_sheet
  const biayaFinishing =
    finishing_unit_type === 'per_pcs' ? qty * finishing_rate : sheets_needed * finishing_rate
  const biayaPisau = die_cut_base_cost + sheets_needed * die_cut_rate_per_sheet
  const biayaLemLipat = needs_glue ? qty * glue_fold_rate_per_pcs : 0

  const subtotal = biayaBahan + biayaCetak + biayaFinishing + biayaPisau + biayaLemLipat
  const total_price = Math.round(subtotal * (1 + margin_pct))
  const price_per_pcs = Math.round(total_price / qty)

  return {
    sheets_needed,
    total_price,
    price_per_pcs
  }
}
