import { generateMailerBox } from './mailerBox.js'

export function generateLunchBox(p, l, t, tebalBahanMm = 0.4) {
  const base = generateMailerBox(p, l, t, tebalBahanMm)
  const w = Number((p + 2 * t + 2.0).toFixed(2))
  const h = Number((2 * l + 2 * t + 2.5).toFixed(2))
  return { ...base, ukuranTotal: { w, h } }
}
