/**
 * Model Dieline: Mailer Box (Corrugated / Kraft / Ivory tebal)
 * Base panel: alas (P x L)
 */
export function generateMailerBox(p, l, t, tebalBahanMm = 0.4) {
  const tol = (tebalBahanMm / 10) * 1.5
  const tuckLen = Math.min(Math.max(t * 0.6, 1.5), 3.0)
  const earLen = Math.min(Math.max(l * 0.25, 1.5), 3.0)

  const rect = (w, h, ox = 0, oy = 0) => [
    [ox, oy],
    [ox + w, oy],
    [ox + w, oy + h],
    [ox, oy + h]
  ]

  const panels = [
    {
      id: 'alas',
      nama: 'Alas',
      label: null,
      polygon: rect(p, l),
      offset: { x: 0, y: 0 },
      parent: null,
      engsel: { sumbu: 'x', sudutAkhir: 0, urutan: 0 }
    },
    {
      id: 'dinding_depan',
      nama: 'Dinding Depan',
      label: 'DEPAN',
      polygon: rect(p, t, 0, -t),
      offset: { x: 0, y: 0 },
      parent: 'alas',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 1 }
    },
    {
      id: 'dinding_belakang',
      nama: 'Dinding Belakang',
      label: null,
      polygon: rect(p, t),
      offset: { x: 0, y: l },
      parent: 'alas',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 1 }
    },
    {
      id: 'tutup',
      nama: 'Tutup Atas',
      label: 'TUTUP',
      polygon: rect(p, l + tol),
      offset: { x: 0, y: t },
      parent: 'dinding_belakang',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'lidah_depan',
      nama: 'Lidah Pengunci Depan',
      label: null,
      polygon: rect(p - 0.4, tuckLen, 0.2, 0),
      offset: { x: 0, y: l + tol },
      parent: 'tutup',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 3 }
    },
    {
      id: 'dinding_kanan',
      nama: 'Dinding Kanan',
      label: null,
      polygon: rect(t, l),
      offset: { x: p, y: 0 },
      parent: 'alas',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 1 }
    },
    {
      id: 'dinding_kiri',
      nama: 'Dinding Kiri',
      label: null,
      polygon: rect(t, l, -t, 0),
      offset: { x: 0, y: 0 },
      parent: 'alas',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 1 }
    },
    {
      id: 'sayap_kanan',
      nama: 'Sayap Pengunci Kanan',
      label: null,
      polygon: rect(earLen, t - 0.3, 0, -t + 0.15),
      offset: { x: p, y: 0 },
      parent: 'dinding_depan',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'sayap_kiri',
      nama: 'Sayap Pengunci Kiri',
      label: null,
      polygon: rect(earLen, t - 0.3, -earLen, -t + 0.15),
      offset: { x: 0, y: 0 },
      parent: 'dinding_depan',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 2 }
    }
  ]

  const w = Number((p + 2 * Math.max(t, earLen)).toFixed(2))
  const h = Number((2 * l + 2 * t + tol + tuckLen).toFixed(2))

  return {
    panels,
    garisPotong: [],
    garisLipat: [],
    ukuranTotal: { w, h }
  }
}
