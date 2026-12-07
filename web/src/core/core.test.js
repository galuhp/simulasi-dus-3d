import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

import { generateDieline } from './dieline/registry.js'
import { calculateNesting } from './nesting.js'
import { calculatePrice } from './pricing.js'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const testdataDir = path.resolve(__dirname, '../../../testdata')

test('Dieline Straight Tuck End - 3 ukuran', () => {
  const cases = [
    { p: 10, l: 5, t: 15, expectedPanels: 13 },
    { p: 8, l: 4, t: 12, expectedPanels: 13 },
    { p: 15, l: 8, t: 20, expectedPanels: 13 }
  ]
  for (const c of cases) {
    const res = generateDieline('straight_tuck_end', c.p, c.l, c.t, 0.4)
    assert.equal(res.panels.length, c.expectedPanels)
    assert.ok(res.ukuranTotal.w > 2 * c.p + 2 * c.l)
    assert.ok(res.ukuranTotal.h > c.t + 2 * c.l)
  }
})

test('Dieline Mailer Box - 3 ukuran', () => {
  const cases = [
    { p: 20, l: 15, t: 6, expectedPanels: 9 },
    { p: 15, l: 10, t: 5, expectedPanels: 9 },
    { p: 30, l: 22, t: 8, expectedPanels: 9 }
  ]
  for (const c of cases) {
    const res = generateDieline('mailer_box', c.p, c.l, c.t, 0.4)
    assert.equal(res.panels.length, c.expectedPanels)
    assert.ok(res.ukuranTotal.w >= c.p + 2 * c.t)
    assert.ok(res.ukuranTotal.h > 2 * c.l + 2 * c.t)
  }
})

test('Dieline Kotak Tutup-Dasar - 3 ukuran', () => {
  const cases = [
    { p: 12, l: 12, t: 6, expectedPanels: 10 },
    { p: 20, l: 15, t: 8, expectedPanels: 10 },
    { p: 10, l: 8, t: 4, expectedPanels: 10 }
  ]
  for (const c of cases) {
    const res = generateDieline('lid_base_box', c.p, c.l, c.t, 0.4)
    assert.equal(res.panels.length, c.expectedPanels)
    assert.ok(res.ukuranTotal.w > 2 * c.p + 2 * c.t)
    assert.ok(res.ukuranTotal.h >= c.l + 2 * c.t)
  }
})

test('Nesting parity with /testdata/nesting_cases.json', () => {
  const cases = JSON.parse(fs.readFileSync(path.join(testdataDir, 'nesting_cases.json'), 'utf8'))
  for (const tc of cases) {
    const got = calculateNesting(tc.input)
    assert.equal(got.up, tc.expected.up, tc.name)
    assert.equal(got.cols, tc.expected.cols, tc.name)
    assert.equal(got.rows, tc.expected.rows, tc.name)
    assert.equal(got.rotated, tc.expected.rotated, tc.name)
    assert.equal(got.efficiency_pct, tc.expected.efficiency_pct, tc.name)
  }
})

test('Pricing parity with /testdata/pricing_cases.json', () => {
  const cases = JSON.parse(fs.readFileSync(path.join(testdataDir, 'pricing_cases.json'), 'utf8'))
  for (const tc of cases) {
    const got = calculatePrice(tc.input)
    assert.equal(got.sheets_needed, tc.expected.sheets_needed, tc.name)
    assert.equal(got.total_price, tc.expected.total_price, tc.name)
    assert.equal(got.price_per_pcs, tc.expected.price_per_pcs, tc.name)
  }
})
