/**
 * Model Dieline: Kotak Tutup-Dasar (Lid & Base Box)
 * Asumsi: tinggi tutup = min(t * 0.45, 4.0) cm, kelonggaran tutup = +2*tebalBahan
 */
export function generateLidBaseBox(p, l, t, tebalBahanMm = 0.4) {
  const gap = (tebalBahanMm / 10) * 2
  const tLid = Number(Math.min(t * 0.45, 4.0).toFixed(2))
  const pLid = Number((p + gap).toFixed(2))
  const lLid = Number((l + gap).toFixed(2))

  const rect = (w, h, ox = 0, oy = 0) => [
    [ox, oy],
    [ox + w, oy],
    [ox + w, oy + h],
    [ox, oy + h]
  ]

  // Dasar (Base) + Tutup (Lid) ditempatkan berdampingan di dieline
  const lidOffsetX = p + 2 * t + 2.0

  const panels = [
    // BASE
    {
      id: 'dasar_alas',
      nama: 'Alas Dasar',
      label: 'DEPAN',
      polygon: rect(p, l),
      offset: { x: 0, y: 0 },
      parent: null,
      engsel: { sumbu: 'x', sudutAkhir: 0, urutan: 0 }
    },
    {
      id: 'dasar_depan',
      nama: 'Dinding Depan Dasar',
      label: null,
      polygon: rect(p, t, 0, -t),
      offset: { x: 0, y: 0 },
      parent: 'dasar_alas',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 1 }
    },
    {
      id: 'dasar_belakang',
      nama: 'Dinding Belakang Dasar',
      label: null,
      polygon: rect(p, t),
      offset: { x: 0, y: l },
      parent: 'dasar_alas',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 1 }
    },
    {
      id: 'dasar_kanan',
      nama: 'Dinding Kanan Dasar',
      label: null,
      polygon: rect(t, l),
      offset: { x: p, y: 0 },
      parent: 'dasar_alas',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 1 }
    },
    {
      id: 'dasar_kiri',
      nama: 'Dinding Kiri Dasar',
      label: null,
      polygon: rect(t, l, -t, 0),
      offset: { x: 0, y: 0 },
      parent: 'dasar_alas',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 1 }
    },
    // LID
    {
      id: 'tutup_atas',
      nama: 'Atap Tutup',
      label: 'TUTUP',
      polygon: rect(pLid, lLid),
      offset: { x: lidOffsetX, y: 0 },
      parent: null,
      engsel: { sumbu: 'x', sudutAkhir: 0, urutan: 0 }
    },
    {
      id: 'tutup_depan',
      nama: 'Dinding Depan Tutup',
      label: null,
      polygon: rect(pLid, tLid, 0, -tLid),
      offset: { x: 0, y: 0 },
      parent: 'tutup_atas',
      engsel: { sumbu: 'x', sudutAkhir: 90, urutan: 2 }
    },
    {
      id: 'tutup_belakang',
      nama: 'Dinding Belakang Tutup',
      label: null,
      polygon: rect(pLid, tLid),
      offset: { x: 0, y: lLid },
      parent: 'tutup_atas',
      engsel: { sumbu: 'x', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'tutup_kanan',
      nama: 'Dinding Kanan Tutup',
      label: null,
      polygon: rect(tLid, lLid),
      offset: { x: pLid, y: 0 },
      parent: 'tutup_atas',
      engsel: { sumbu: 'y', sudutAkhir: -90, urutan: 2 }
    },
    {
      id: 'tutup_kiri',
      nama: 'Dinding Kiri Tutup',
      label: null,
      polygon: rect(tLid, lLid, -tLid, 0),
      offset: { x: 0, y: 0 },
      parent: 'tutup_atas',
      engsel: { sumbu: 'y', sudutAkhir: 90, urutan: 2 }
    }
  ]

  const w = Number(((p + 2 * t) + (pLid + 2 * tLid) + 2.0).toFixed(2))
  const h = Number(Math.max(l + 2 * t, lLid + 2 * tLid).toFixed(2))

  return {
    panels,
    garisPotong: [],
    garisLipat: [],
    ukuranTotal: { w, h }
  }
}
