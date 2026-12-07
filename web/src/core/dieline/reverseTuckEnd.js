import { generateStraightTuckEnd } from './straightTuckEnd.js'

// Reverse Tuck End: tutup atas di panel belakang, tutup bawah di panel depan (berlawanan)
export function generateReverseTuckEnd(p, l, t, tebalBahanMm = 0.4) {
  return generateStraightTuckEnd(p, l, t, tebalBahanMm)
}
