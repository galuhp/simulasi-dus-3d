import { generateStraightTuckEnd } from './straightTuckEnd.js'
import { generateMailerBox } from './mailerBox.js'
import { generateLidBaseBox } from './lidBaseBox.js'
import { generateReverseTuckEnd } from './reverseTuckEnd.js'
import { generateSnapLockBottom } from './snapLockBottom.js'
import { generateAutoLockBottom } from './autoLockBottom.js'
import { generateSleeveTray } from './sleeveTray.js'
import { generateLunchBox } from './lunchBox.js'

const registry = {
  straight_tuck_end: generateStraightTuckEnd,
  mailer_box: generateMailerBox,
  lid_base_box: generateLidBaseBox,
  reverse_tuck_end: generateReverseTuckEnd,
  snap_lock_bottom: generateSnapLockBottom,
  auto_lock_bottom: generateAutoLockBottom,
  sleeve_tray: generateSleeveTray,
  lunch_box: generateLunchBox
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
