/**
 * Nesting bounding-box dieline pada plano dengan rotasi 0/90 derajat.
 * Memilih susunan dengan jumlah up terbanyak.
 */
export function calculateNesting({ dieline_w, dieline_h, plano_w, plano_h, gripper_cm, kerf_cm }) {
  const usableW = plano_w - gripper_cm
  const usableH = plano_h - gripper_cm
  if (usableW <= 0 || usableH <= 0 || dieline_w <= 0 || dieline_h <= 0) {
    return { up: 0, cols: 0, rows: 0, rotated: false, item_w: 0, item_h: 0, efficiency_pct: 0, waste_area_cm2: 0 }
  }

  const calcGrid = (w, h) => {
    const cols = Math.max(0, Math.floor((usableW + kerf_cm) / (w + kerf_cm)))
    const rows = Math.max(0, Math.floor((usableH + kerf_cm) / (h + kerf_cm)))
    return { cols, rows, up: cols * rows }
  }

  const g0 = calcGrid(dieline_w, dieline_h)
  const g90 = calcGrid(dieline_h, dieline_w)

  let rotated = false
  let { cols, rows, up } = g0
  let item_w = dieline_w
  let item_h = dieline_h

  if (g90.up > g0.up) {
    rotated = true
    cols = g90.cols
    rows = g90.rows
    up = g90.up
    item_w = dieline_h
    item_h = dieline_w
  }

  const planoArea = plano_w * plano_h
  const usedArea = up * dieline_w * dieline_h
  const efficiency_pct = planoArea > 0 ? Math.round((usedArea / planoArea) * 10000) / 100 : 0
  const waste_area_cm2 = Math.round((planoArea - usedArea) * 100) / 100

  return {
    up,
    cols,
    rows,
    rotated,
    item_w,
    item_h,
    efficiency_pct,
    waste_area_cm2
  }
}
