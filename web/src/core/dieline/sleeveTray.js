import { generateLidBaseBox } from './lidBaseBox.js'

export function generateSleeveTray(p, l, t, tebalBahanMm = 0.4) {
  const base = generateLidBaseBox(p, l, t, tebalBahanMm)
  const w = Number(((2 * p + 2 * l + 1.5) + (p + 2 * t) + 2.0).toFixed(2))
  const h = Number(Math.max(t + 2.0, l + 2 * t).toFixed(2))
  return { ...base, ukuranTotal: { w, h } }
}
