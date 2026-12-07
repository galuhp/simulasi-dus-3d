import { generateStraightTuckEnd } from './straightTuckEnd.js'

export function generateAutoLockBottom(p, l, t, tebalBahanMm = 0.4) {
  return generateStraightTuckEnd(p, l, t, tebalBahanMm)
}
