/**
 * Model Dieline: Straight Tuck End (STE)
 * Asumsi:
 * - glueFlap = 1.5 cm
 * - tuckLen = clamp(l * 0.55, 1.5, 2.5) cm
 * - dustFlapLen = l * 0.45 cm
 * - tebalBahan (mm) dikonversi ke cm untuk toleransi lipatan
 */
export function generateStraightTuckEnd(p, l, t, tebalBahanMm = 0.4) {
  const glueFlap = 1.5
  const tuckLen = Math.min(Math.max(l * 0.55, 1.5), 2.5)
  const dustLen = Math.max(l * 0.45, 1.2)
  const tol = (tebalBahanMm / 10) * 1.5

  const rect = (w, h, ox = 0, oy = 0) => [
    [ox, oy],
    [ox + w, oy],
    [ox + w, oy + h],
    [ox, oy + h]
  ]

  const panels = [
    {
      id: 'depan',
      nama: 'Depan',
      label: 'DEPAN',
      polygon: rect(p, t),
      offset: { x: 0, y: 0 },
      parent: null,
      engsel: { sumbu: 'y', sudutAkhir: 0, urutan: 0 }
    },
    {
      id: 'samping_kanan',
      nama: 'Samping Kanan',
      label: null,
      polygon: rect(l, t),
      offset: { x: p, y: 0 },
      parent: 'depan',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 1 }
    },
    {
      id: 'belakang',
      nama: 'Belakang',
      label: 'BELAKANG',
      polygon: rect(p, t),
      offset: { x: l, y: 0 },
      parent: 'samping_kanan',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'samping_kiri',
      nama: 'Samping Kiri',
      label: null,
      polygon: rect(l, t, -l, 0),
      offset: { x: 0, y: 0 },
      parent: 'depan',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 1 }
    },
    {
      id: 'glue_flap',
      nama: 'Lidah Lem',
      label: null,
      polygon: rect(glueFlap, t - 0.6, -glueFlap, 0.3),
      offset: { x: -l, y: 0 },
      parent: 'samping_kiri',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 2 }
    },
    {
      id: 'tutup_atas',
      nama: 'Tutup Atas',
      label: 'TUTUP',
      polygon: rect(p, l + tol),
      offset: { x: 0, y: t },
      parent: 'belakang',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 3 }
    },
    {
      id: 'tuck_atas',
      nama: 'Lidah Tutup Atas',
      label: null,
      polygon: rect(p - 0.4, tuckLen, 0.2, 0),
      offset: { x: 0, y: l + tol },
      parent: 'tutup_atas',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 4 }
    },
    {
      id: 'tutup_bawah',
      nama: 'Tutup Bawah',
      label: null,
      polygon: rect(p, l + tol, 0, -(l + tol)),
      offset: { x: 0, y: 0 },
      parent: 'depan',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 3 }
    },
    {
      id: 'tuck_bawah',
      nama: 'Lidah Tutup Bawah',
      label: null,
      polygon: rect(p - 0.4, tuckLen, 0.2, -tuckLen),
      offset: { x: 0, y: -(l + tol) },
      parent: 'tutup_bawah',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 4 }
    },
    {
      id: 'dust_atas_kanan',
      nama: 'Dust Flap Atas Kanan',
      label: null,
      polygon: rect(l - 0.3, dustLen, 0.15, 0),
      offset: { x: 0, y: t },
      parent: 'samping_kanan',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'dust_bawah_kanan',
      nama: 'Dust Flap Bawah Kanan',
      label: null,
      polygon: rect(l - 0.3, dustLen, 0.15, -dustLen),
      offset: { x: 0, y: 0 },
      parent: 'samping_kanan',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 2 }
    },
    {
      id: 'dust_atas_kiri',
      nama: 'Dust Flap Atas Kiri',
      label: null,
      polygon: rect(l - 0.3, dustLen, -l + 0.15, 0),
      offset: { x: 0, y: t },
      parent: 'samping_kiri',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'dust_bawah_kiri',
      nama: 'Dust Flap Bawah Kiri',
      label: null,
      polygon: rect(l - 0.3, dustLen, -l + 0.15, -dustLen),
      offset: { x: 0, y: 0 },
      parent: 'samping_kiri',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 2 }
    }
  ]

  const w = Number((2 * p + 2 * l + glueFlap).toFixed(2))
  const h = Number((t + 2 * (l + tol + tuckLen)).toFixed(2))

  return {
    panels,
    garisPotong: [],
    garisLipat: [],
    ukuranTotal: { w, h }
  }
}
