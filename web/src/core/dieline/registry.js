import { generateStraightTuckEnd } from './straightTuckEnd.js'
import { generateMailerBox } from './mailerBox.js'
import { generateLidBaseBox } from './lidBaseBox.js'

const registry = {
  straight_tuck_end: generateStraightTuckEnd,
  mailer_box: generateMailerBox,
  lid_base_box: generateLidBaseBox
}

export function generateDieline(modelCode, p, l, t, tebalBahanMm = 0.4) {
  const fn = registry[modelCode]
  if (!fn) {
    throw new Error(`Model dus tidak ditemukan: ${modelCode}`)
  }
  return fn(Number(p), Number(l), Number(t), Number(tebalBahanMm))
}

export function listRegisteredModels() {
  return Object.keys(registry)
}
