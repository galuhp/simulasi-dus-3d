<template>
  <div class="bg-white rounded-xl border border-slate-200 p-4 space-y-4">
    <h2 class="text-base font-semibold text-slate-800">Spesifikasi Dus</h2>

    <!-- Model Dus -->
    <div>
      <label class="block text-xs font-medium text-slate-600 mb-1">Model Dus</label>
      <select
        v-model="store.modelCode"
        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
      >
        <option v-for="m in store.catalog?.box_models" :key="m.code" :value="m.code">
          {{ m.name }}
        </option>
      </select>
      <p v-if="store.selectedModel?.description" class="mt-1 text-xs text-slate-500">
        {{ store.selectedModel.description }}
      </p>
    </div>

    <!-- Ukuran P x L x T -->
    <div class="grid grid-cols-3 gap-2">
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Panjang (cm)</label>
        <input
          type="number"
          step="0.5"
          v-model.number="store.p"
          class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-sm"
        />
        <p v-if="store.dimensionErrors.p" class="text-[11px] text-red-600 mt-0.5">{{ store.dimensionErrors.p }}</p>
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Lebar (cm)</label>
        <input
          type="number"
          step="0.5"
          v-model.number="store.l"
          class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-sm"
        />
        <p v-if="store.dimensionErrors.l" class="text-[11px] text-red-600 mt-0.5">{{ store.dimensionErrors.l }}</p>
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Tinggi (cm)</label>
        <input
          type="number"
          step="0.5"
          v-model.number="store.t"
          class="w-full rounded-lg border border-slate-300 px-2.5 py-2 text-sm"
        />
        <p v-if="store.dimensionErrors.t" class="text-[11px] text-red-600 mt-0.5">{{ store.dimensionErrors.t }}</p>
      </div>
    </div>

    <!-- Qty & Plano -->
    <div class="grid grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Jumlah (pcs)</label>
        <input
          type="number"
          step="100"
          min="100"
          v-model.number="store.qty"
          class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
        />
        <p v-if="store.dimensionErrors.qty" class="text-[11px] text-red-600 mt-0.5">{{ store.dimensionErrors.qty }}</p>
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Ukuran Plano</label>
        <select v-model.number="store.planoId" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
          <option v-for="pl in store.catalog?.plano_sizes" :key="pl.id" :value="pl.id">
            {{ pl.name }}
          </option>
        </select>
      </div>
    </div>

    <!-- Bahan -->
    <div>
      <label class="block text-xs font-medium text-slate-600 mb-1">Bahan &amp; Gramasi</label>
      <select v-model.number="store.materialId" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
        <option v-for="mat in store.catalog?.materials" :key="mat.id" :value="mat.id">
          {{ mat.name }} ({{ mat.thickness_mm }} mm)
        </option>
      </select>
    </div>

    <!-- Cetak & Finishing -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Warna Cetak</label>
        <select v-model.number="store.printRateId" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
          <option v-for="pr in store.catalog?.print_rates" :key="pr.id" :value="pr.id">
            {{ pr.name }}
          </option>
        </select>
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600 mb-1">Finishing</label>
        <select v-model.number="store.finishingId" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
          <option v-for="fin in store.catalog?.finishing_rates" :key="fin.id" :value="fin.id">
            {{ fin.name }}
          </option>
        </select>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useSimulatorStore } from '../stores/simulator'
const store = useSimulatorStore()
</script>
