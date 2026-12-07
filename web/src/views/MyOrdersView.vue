<template>
  <div class="min-h-screen flex flex-col bg-slate-50">
    <header class="bg-white border-b border-slate-200 sticky top-0 z-20">
      <div class="max-w-5xl mx-auto px-4 py-3 flex items-center justify-between">
        <div class="flex items-center gap-4">
          <router-link to="/" class="text-sm font-semibold text-blue-600 hover:underline">&larr; Simulator</router-link>
          <router-link to="/penawaran" class="text-sm text-slate-600 hover:text-blue-600">Penawaran Saya</router-link>
        </div>
        <h1 class="text-sm sm:text-base font-bold text-slate-900">Pesanan Saya</h1>
      </div>
    </header>

    <main class="flex-1 max-w-5xl w-full mx-auto px-4 py-6">
      <div v-if="loading" class="text-center py-12 text-sm text-slate-500">Memuat pesanan...</div>
      <div v-else-if="orders.length === 0" class="bg-white rounded-xl border border-slate-200 p-8 text-center text-sm text-slate-500">
        Belum ada pesanan. Pilih penawaran aktif di halaman Penawaran Saya lalu klik "Pesan Sekarang".
      </div>
      <div v-else class="space-y-4">
        <Card v-for="o in orders" :key="o.id" class="p-4 space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="text-sm font-bold text-slate-900">{{ o.order_number }}</span>
              <span class="ml-2 text-xs text-slate-500">dari {{ o.quote_number }}</span>
            </div>
            <div class="flex items-center gap-2">
              <Badge :variant="statusVariant(o.status)">{{ statusLabel(o.status) }}</Badge>
              <button @click="reorder(o)" class="text-xs font-semibold text-blue-600 hover:underline cursor-pointer">
                Pesan Ulang
              </button>
            </div>
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs text-slate-600 bg-slate-50 p-3 rounded-lg">
            <div><span class="text-slate-400 block">Produk</span>{{ o.spec.model_name }} ({{ o.spec.p }}×{{ o.spec.l }}×{{ o.spec.t }} cm)</div>
            <div><span class="text-slate-400 block">Jumlah</span>{{ o.qty.toLocaleString('id-ID') }} pcs</div>
            <div><span class="text-slate-400 block">Total Harga</span>{{ formatRp(o.total_price) }}</div>
            <div><span class="text-slate-400 block">Tagihan ({{ o.payment_type.toUpperCase() }})</span><strong class="text-blue-700">{{ formatRp(o.payment_amount) }}</strong></div>
          </div>

          <!-- Catatan Revisi -->
          <div v-if="o.status === 'revisi_desain' && o.revision_note" class="bg-amber-50 border border-amber-200 text-amber-800 p-3 rounded-lg text-xs">
            <strong>Catatan Revisi Desain:</strong> {{ o.revision_note }}
          </div>

          <!-- Instruksi Transfer & Upload -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
            <div class="border border-slate-200 rounded-lg p-3 space-y-2">
              <div class="font-semibold text-slate-800">1. File Desain (PDF / AI / PNG, maks 50 MB)</div>
              <div class="flex flex-wrap items-center gap-2">
                <a :href="`/api/orders/${o.id}/dieline-template`" target="_blank" class="text-blue-600 hover:underline font-medium">
                  Unduh Template Dieline (SVG)
                </a>
                <span v-if="o.design_file_path" class="text-emerald-600 font-medium">• Desain terunggah</span>
              </div>
              <input type="file" accept=".pdf,.ai,.png" @change="(e) => uploadFile(o.id, 'design', e)" class="block w-full text-xs text-slate-500" />
            </div>

            <div class="border border-slate-200 rounded-lg p-3 space-y-2">
              <div class="font-semibold text-slate-800">2. Bukti Transfer ({{ o.payment_info?.account_info }})</div>
              <div v-if="o.payment_proof_path" class="text-emerald-600 font-medium">• Bukti bayar terunggah</div>
              <input type="file" accept=".png,.jpg,.jpeg,.pdf" @change="(e) => uploadFile(o.id, 'payment-proof', e)" class="block w-full text-xs text-slate-500" />
            </div>
          </div>

          <p v-if="uploadMsg[o.id]" class="text-xs text-blue-700">{{ uploadMsg[o.id] }}</p>

          <!-- Riwayat Status -->
          <div v-if="o.history?.length" class="border-t border-slate-100 pt-3">
            <div class="text-xs font-semibold text-slate-700 mb-1.5">Riwayat Status</div>
            <div class="space-y-1">
              <div v-for="(h, idx) in o.history" :key="idx" class="text-[11px] text-slate-500 flex items-center gap-2">
                <span class="font-medium text-slate-700">{{ statusLabel(h.status) }}</span>
                <span>— {{ h.note }}</span>
                <span class="ml-auto text-slate-400">{{ formatDate(h.created_at) }}</span>
              </div>
            </div>
          </div>
        </Card>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useSimulatorStore } from '../stores/simulator'
import Card from '../components/ui/Card.vue'
import Badge from '../components/ui/Badge.vue'

const router = useRouter()
const sim = useSimulatorStore()
const orders = ref([])
const loading = ref(true)
const uploadMsg = ref({})

function reorder(o) {
  sim.modelCode = o.spec.model_code
  sim.p = o.spec.p
  sim.l = o.spec.l
  sim.t = o.spec.t
  sim.qty = o.qty
  sim.materialId = o.spec.material_id
  sim.planoId = o.spec.plano_id
  sim.printRateId = o.spec.print_rate_id
  sim.finishingId = o.spec.finishing_id
  router.push('/')
}

async function load() {
  loading.value = true
  try {
    const res = await fetch('/api/orders')
    if (res.ok) orders.value = await res.json()
  } finally {
    loading.value = false
  }
}

async function uploadFile(orderId, type, event) {
  const file = event.target.files?.[0]
  if (!file) return
  uploadMsg.value[orderId] = 'Mengunggah...'
  const fd = new FormData()
  fd.append('file', file)
  try {
    const res = await fetch(`/api/orders/${orderId}/${type}`, { method: 'POST', body: fd })
    if (!res.ok) throw new Error(await res.text())
    uploadMsg.value[orderId] = 'Berhasil diunggah!'
    await load()
  } catch (e) {
    uploadMsg.value[orderId] = 'Gagal: ' + (e.message || 'error')
  }
}

const statusLabel = (s) => ({
  menunggu_bayar: 'Menunggu Bayar',
  cek_desain: 'Cek Desain',
  revisi_desain: 'Revisi Desain',
  produksi: 'Produksi',
  kirim: 'Dikirim',
  selesai: 'Selesai',
  dibatalkan: 'Dibatalkan'
}[s] || s)

const statusVariant = (s) => {
  if (s === 'selesai') return 'success'
  if (s === 'dibatalkan' || s === 'menunggu_bayar') return 'secondary'
  return 'default'
}

const formatRp = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)
const formatDate = (d) => new Date(d).toLocaleString('id-ID', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })

onMounted(load)
</script>
