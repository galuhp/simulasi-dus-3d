<template>
  <div class="min-h-screen flex flex-col bg-slate-50">
    <header class="bg-white border-b border-slate-200 sticky top-0 z-20">
      <div class="max-w-5xl mx-auto px-4 py-3 flex items-center justify-between">
        <router-link to="/" class="text-sm font-semibold text-blue-600 hover:underline">&larr; Kembali ke Simulator</router-link>
        <h1 class="text-sm sm:text-base font-bold text-slate-900">Penawaran Saya</h1>
        <button v-if="auth.user" @click="auth.logout(); $router.push('/')" class="text-xs text-slate-500 hover:text-slate-800 cursor-pointer">
          Keluar ({{ auth.user.name }})
        </button>
      </div>
    </header>

    <main class="flex-1 max-w-5xl w-full mx-auto px-4 py-6">
      <div v-if="loading" class="text-center py-12 text-sm text-slate-500">Memuat penawaran...</div>
      <div v-else-if="!auth.user" class="bg-white rounded-xl border border-slate-200 p-6 text-center space-y-3">
        <p class="text-sm text-slate-600">Silakan masuk untuk melihat daftar penawaran Anda.</p>
        <button @click="auth.showAuthModal = true" class="bg-blue-600 text-white px-4 py-2 rounded-lg text-sm font-semibold cursor-pointer">
          Masuk / Daftar
        </button>
      </div>
      <div v-else-if="items.length === 0" class="bg-white rounded-xl border border-slate-200 p-8 text-center text-sm text-slate-500">
        Belum ada penawaran tersimpan. Buat simulasi dus terlebih dahulu lalu klik "Simpan Penawaran".
      </div>
      <div v-else class="space-y-4">
        <div v-for="q in items" :key="q.id" class="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="text-sm font-bold text-slate-900">{{ q.quote_number }}</span>
              <span class="ml-2 text-xs text-slate-500">{{ formatDate(q.created_at) }}</span>
            </div>
            <span
              :class="{
                'bg-emerald-50 text-emerald-700 border-emerald-200': q.status === 'aktif',
                'bg-slate-100 text-slate-600 border-slate-200': q.status === 'kedaluwarsa',
                'bg-blue-50 text-blue-700 border-blue-200': q.status === 'dipesan'
              }"
              class="text-xs font-semibold px-2.5 py-0.5 rounded-full border uppercase"
            >
              {{ q.status }}
            </span>
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs text-slate-600 bg-slate-50 p-3 rounded-lg">
            <div><span class="text-slate-400 block">Model</span>{{ q.spec.model_name }}</div>
            <div><span class="text-slate-400 block">Ukuran</span>{{ q.spec.p }} × {{ q.spec.l }} × {{ q.spec.t }} cm</div>
            <div><span class="text-slate-400 block">Bahan</span>{{ q.spec.material_name }}</div>
            <div><span class="text-slate-400 block">Jumlah</span>{{ q.spec.qty }} pcs ({{ formatRp(q.total_price) }})</div>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
            <span class="text-xs text-slate-500">Berlaku s/d {{ formatDate(q.expires_at) }}</span>
            <div class="flex items-center gap-2">
              <a
                :href="`/api/quotations/${q.id}/pdf`"
                target="_blank"
                class="px-3 py-1.5 text-xs font-semibold border border-slate-300 rounded-lg hover:bg-slate-50 text-slate-700"
              >
                Unduh PDF
              </a>
              <button
                @click="openInSimulator(q)"
                class="px-3 py-1.5 text-xs font-semibold border border-slate-300 hover:bg-slate-50 text-slate-700 rounded-lg cursor-pointer"
              >
                Buka di Simulator
              </button>
              <button
                v-if="q.status === 'aktif'"
                @click="selectedQuote = q"
                class="px-3 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-700 text-white rounded-lg cursor-pointer"
              >
                Pesan Sekarang
              </button>
            </div>
          </div>
        </div>
      </div>
    </main>
    <AuthModal />
    <OrderModal :quotation="selectedQuote" @close="selectedQuote = null" />
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useSimulatorStore } from '../stores/simulator'
import AuthModal from '../components/AuthModal.vue'
import OrderModal from '../components/OrderModal.vue'

const auth = useAuthStore()
const sim = useSimulatorStore()
const router = useRouter()
const items = ref([])
const loading = ref(true)
const selectedQuote = ref(null)

async function load() {
  loading.value = true
  try {
    if (!auth.checked) await auth.fetchMe()
    if (auth.user) {
      const res = await fetch('/api/quotations')
      if (res.ok) items.value = await res.json()
    }
  } finally {
    loading.value = false
  }
}

function openInSimulator(q) {
  sim.modelCode = q.spec.model_code
  sim.p = q.spec.p
  sim.l = q.spec.l
  sim.t = q.spec.t
  sim.qty = q.spec.qty
  sim.materialId = q.spec.material_id
  sim.planoId = q.spec.plano_id
  sim.printRateId = q.spec.print_rate_id
  sim.finishingId = q.spec.finishing_id
  router.push('/')
}

const formatRp = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)
const formatDate = (d) => new Date(d).toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' })

watch(() => auth.user, () => load())
onMounted(load)
</script>
