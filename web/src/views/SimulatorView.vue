<template>
  <div class="min-h-screen flex flex-col">
    <header class="bg-white border-b border-slate-200 sticky top-0 z-20">
      <div class="max-w-7xl mx-auto px-4 py-3 flex items-center justify-between">
        <div class="flex items-center gap-2">
          <div class="w-8 h-8 rounded-lg bg-blue-600 text-white font-bold flex items-center justify-center text-sm">D3</div>
          <div>
            <h1 class="text-sm sm:text-base font-bold text-slate-900 leading-tight">Simulasi Dus 3D</h1>
            <p class="text-[11px] text-slate-500">Kalkulator Harga Kemasan Custom</p>
          </div>
        </div>
        <div class="flex items-center gap-3">
          <router-link to="/penawaran" class="text-xs sm:text-sm font-medium text-slate-700 hover:text-blue-600">
            Penawaran Saya
          </router-link>
          <router-link to="/pesanan" class="text-xs sm:text-sm font-medium text-slate-700 hover:text-blue-600">
            Pesanan Saya
          </router-link>
          <button
            v-if="auth.user"
            @click="auth.logout()"
            class="text-xs text-slate-500 hover:text-slate-800 cursor-pointer"
          >
            Keluar ({{ auth.user.name }})
          </button>
          <button
            v-else
            @click="auth.showAuthModal = true"
            class="text-xs font-semibold text-blue-600 hover:underline cursor-pointer"
          >
            Masuk
          </button>
        </div>
      </div>
    </header>

    <main class="flex-1 max-w-7xl w-full mx-auto px-4 py-5">
      <div v-if="store.loading" class="text-center py-16 text-slate-500 text-sm">
        Memuat data katalog...
      </div>
      <div v-else-if="store.error" class="bg-red-50 border border-red-200 text-red-700 p-4 rounded-xl text-sm">
        {{ store.error }}
      </div>
      <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-5">
        <!-- Kolom Kiri: 3D Preview & Peta Potong -->
        <div class="lg:col-span-7 space-y-5">
          <BoxPreview3D
            :dieline="store.dieline"
            :material-code="store.selectedMaterial?.code"
            :artwork-url="artworkUrl"
            :artwork-face="artworkFace"
            v-model:foldPct="store.foldPct"
          />
          <Card class="p-3 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="flex items-center gap-2">
              <span class="font-semibold text-slate-700">Preview Artwork 3D:</span>
              <select v-model="artworkFace" class="rounded border border-slate-300 px-2 py-1 text-xs">
                <option value="DEPAN">Sisi DEPAN</option>
                <option value="TUTUP">Sisi TUTUP</option>
              </select>
            </div>
            <div class="flex items-center gap-2">
              <input type="file" accept="image/png,image/jpeg" @change="onArtworkChange" class="text-xs text-slate-500 max-w-44" />
              <button v-if="artworkUrl" @click="artworkUrl = ''" class="text-red-600 hover:underline cursor-pointer">Hapus</button>
            </div>
          </Card>
          <PlanoMap2D
            :plano="store.selectedPlano"
            :nesting="store.nesting"
            :gripper-cm="store.catalog?.pricing_settings?.gripper_cm"
            :kerf-cm="store.catalog?.pricing_settings?.kerf_cm"
          />
        </div>

        <!-- Kolom Kanan: Form & Harga -->
        <div class="lg:col-span-5 space-y-5">
          <SpecForm />
          <PriceTiers />

          <Card class="p-4 space-y-2">
            <Button
              @click="handleSaveQuotation"
              :disabled="saving || Object.keys(store.dimensionErrors).length > 0 || !store.tierPrices.length"
              size="lg"
              class="w-full"
            >
              {{ saving ? 'Menyimpan Penawaran...' : 'Simpan Penawaran' }}
            </Button>
            <p v-if="saveMsg" class="text-xs text-emerald-700 bg-emerald-50 border border-emerald-200 p-2.5 rounded-lg">
              {{ saveMsg }}
              <router-link to="/penawaran" class="font-bold underline ml-1">Lihat Penawaran Saya &rarr;</router-link>
            </p>
            <p v-if="saveErr" class="text-xs text-red-600">{{ saveErr }}</p>
          </Card>
        </div>
      </div>
    </main>
    <AuthModal />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useSimulatorStore } from '../stores/simulator'
import { useAuthStore } from '../stores/auth'
import BoxPreview3D from '../components/BoxPreview3D.vue'
import PlanoMap2D from '../components/PlanoMap2D.vue'
import SpecForm from '../components/SpecForm.vue'
import PriceTiers from '../components/PriceTiers.vue'
import AuthModal from '../components/AuthModal.vue'
import Button from '../components/ui/Button.vue'
import Card from '../components/ui/Card.vue'

const store = useSimulatorStore()
const auth = useAuthStore()
const saving = ref(false)
const saveMsg = ref('')
const saveErr = ref('')
const artworkUrl = ref('')
const artworkFace = ref('DEPAN')

function onArtworkChange(e) {
  const f = e.target.files?.[0]
  if (f) artworkUrl.value = URL.createObjectURL(f)
}

async function saveQuotation() {
  saving.value = true
  saveMsg.value = ''
  saveErr.value = ''
  try {
    const res = await fetch('/api/quotations', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        model_code: store.modelCode,
        p: store.p,
        l: store.l,
        t: store.t,
        qty: store.qty,
        material_id: store.materialId,
        plano_id: store.planoId,
        print_rate_id: store.printRateId,
        finishing_id: store.finishingId
      })
    })
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    saveMsg.value = `Penawaran ${data.quote_number} berhasil disimpan!`
  } catch (e) {
    saveErr.value = e.message || 'Gagal menyimpan penawaran'
  } finally {
    saving.value = false
  }
}

function handleSaveQuotation() {
  if (!auth.user) {
    auth.pendingAction = saveQuotation
    auth.showAuthModal = true
    return
  }
  saveQuotation()
}

onMounted(() => {
  if (!store.catalog) store.fetchCatalog()
  if (!auth.checked) auth.fetchMe()
})
</script>
