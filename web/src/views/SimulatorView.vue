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
        <div class="text-xs text-slate-500 hidden sm:block">Fase 1 • Simulasi Publik</div>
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
            v-model:foldPct="store.foldPct"
          />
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
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useSimulatorStore } from '../stores/simulator'
import BoxPreview3D from '../components/BoxPreview3D.vue'
import PlanoMap2D from '../components/PlanoMap2D.vue'
import SpecForm from '../components/SpecForm.vue'
import PriceTiers from '../components/PriceTiers.vue'

const store = useSimulatorStore()
onMounted(() => {
  store.fetchCatalog()
})
</script>
