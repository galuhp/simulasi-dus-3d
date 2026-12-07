import { defineStore } from 'pinia'
import { generateDieline } from '../core/dieline/registry.js'
import { calculateNesting } from '../core/nesting.js'
import { calculatePrice } from '../core/pricing.js'

export const QTY_TIERS = [1000, 5000, 10000, 20000, 50000]

export const useSimulatorStore = defineStore('simulator', {
  state: () => ({
    loading: true,
    error: null,
    catalog: null,
    modelCode: 'straight_tuck_end',
    p: 10,
    l: 6,
    t: 15,
    qty: 1000,
    materialId: 1,
    planoId: 1,
    printRateId: 2,
    finishingId: 1,
    foldPct: 85
  }),
  getters: {
    selectedModel(state) {
      return state.catalog?.box_models?.find((m) => m.code === state.modelCode) || null
    },
    selectedMaterial(state) {
      return state.catalog?.materials?.find((m) => m.id === state.materialId) || null
    },
    selectedPlano(state) {
      return state.catalog?.plano_sizes?.find((p) => p.id === state.planoId) || null
    },
    selectedPrintRate(state) {
      return state.catalog?.print_rates?.find((r) => r.id === state.printRateId) || null
    },
    selectedFinishing(state) {
      return state.catalog?.finishing_rates?.find((f) => f.id === state.finishingId) || null
    },
    dimensionErrors(state) {
      const m = this.selectedModel
      if (!m) return {}
      const errs = {}
      if (state.p < m.min_p || state.p > m.max_p) errs.p = `Panjang harus ${m.min_p}–${m.max_p} cm`
      if (state.l < m.min_l || state.l > m.max_l) errs.l = `Lebar harus ${m.min_l}–${m.max_l} cm`
      if (state.t < m.min_t || state.t > m.max_t) errs.t = `Tinggi harus ${m.min_t}–${m.max_t} cm`
      if (state.qty < 100) errs.qty = 'Minimal 100 pcs'
      return errs
    },
    dieline(state) {
      const mat = this.selectedMaterial
      const tebal = mat ? mat.thickness_mm : 0.4
      try {
        return generateDieline(state.modelCode, state.p, state.l, state.t, tebal)
      } catch {
        return null
      }
    },
    nesting(state) {
      const dl = this.dieline
      const plano = this.selectedPlano
      const settings = state.catalog?.pricing_settings
      if (!dl || !plano || !settings) return null
      return calculateNesting({
        dieline_w: dl.ukuranTotal.w,
        dieline_h: dl.ukuranTotal.h,
        plano_w: plano.width_cm,
        plano_h: plano.height_cm,
        gripper_cm: settings.gripper_cm,
        kerf_cm: settings.kerf_cm
      })
    },
    tierPrices(state) {
      const n = this.nesting
      const m = this.selectedModel
      const pr = this.selectedPrintRate
      const fin = this.selectedFinishing
      const settings = state.catalog?.pricing_settings
      if (!n || n.up <= 0 || !m || !pr || !fin || !settings) return []

      const mp = state.catalog.material_plano_prices.find(
        (x) => x.material_id === state.materialId && x.plano_id === state.planoId
      )
      if (!mp) return []

      return QTY_TIERS.map((q) => {
        const res = calculatePrice({
          qty: q,
          up: n.up,
          waste_pct: settings.waste_pct,
          margin_pct: settings.margin_pct,
          price_per_sheet: mp.price_per_sheet,
          print_setup_cost: pr.setup_cost,
          print_rate_per_sheet: pr.rate_per_sheet,
          finishing_unit_type: fin.unit_type,
          finishing_rate: fin.rate,
          die_cut_base_cost: settings.die_cut_base_cost,
          die_cut_rate_per_sheet: settings.die_cut_rate_per_sheet,
          needs_glue: m.needs_glue,
          glue_fold_rate_per_pcs: settings.glue_fold_rate_per_pcs
        })
        return { qty: q, ...res }
      })
    },
    materialComparison(state) {
      const n = this.nesting
      const m = this.selectedModel
      const pr = this.selectedPrintRate
      const fin = this.selectedFinishing
      const settings = state.catalog?.pricing_settings
      if (!n || n.up <= 0 || !m || !pr || !fin || !settings || !state.catalog?.materials) return []

      return state.catalog.materials
        .map((mat) => {
          const mp = state.catalog.material_plano_prices.find(
            (x) => x.material_id === mat.id && x.plano_id === state.planoId
          )
          if (!mp) return null
          const res = calculatePrice({
            qty: state.qty,
            up: n.up,
            waste_pct: settings.waste_pct,
            margin_pct: settings.margin_pct,
            price_per_sheet: mp.price_per_sheet,
            print_setup_cost: pr.setup_cost,
            print_rate_per_sheet: pr.rate_per_sheet,
            finishing_unit_type: fin.unit_type,
            finishing_rate: fin.rate,
            die_cut_base_cost: settings.die_cut_base_cost,
            die_cut_rate_per_sheet: settings.die_cut_rate_per_sheet,
            needs_glue: m.needs_glue,
            glue_fold_rate_per_pcs: settings.glue_fold_rate_per_pcs
          })
          return { material: mat, ...res }
        })
        .filter(Boolean)
    }
  },
  actions: {
    async fetchCatalog() {
      this.loading = true
      this.error = null
      try {
        const res = await fetch('/api/catalog')
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        this.catalog = await res.json()
        if (this.catalog.box_models?.length) {
          this.modelCode = this.catalog.box_models[0].code
        }
        if (this.catalog.materials?.length) {
          this.materialId = this.catalog.materials[0].id
        }
        if (this.catalog.plano_sizes?.length) {
          this.planoId = this.catalog.plano_sizes[0].id
        }
        if (this.catalog.print_rates?.length) {
          this.printRateId = this.catalog.print_rates[1]?.id || this.catalog.print_rates[0].id
        }
        if (this.catalog.finishing_rates?.length) {
          this.finishingId = this.catalog.finishing_rates[0].id
        }
      } catch (err) {
        this.error = 'Gagal memuat data katalog: ' + err.message
      } finally {
        this.loading = false
      }
    }
  }
})
