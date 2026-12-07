<template>
  <div class="space-y-4">
    <!-- Tabel Tier Qty -->
    <div class="bg-white rounded-xl border border-slate-200 p-4">
      <h2 class="text-base font-semibold text-slate-800 mb-3">Estimasi Harga per Jumlah</h2>
      <div v-if="store.tierPrices.length" class="overflow-x-auto">
        <table class="w-full text-sm text-left">
          <thead class="text-xs text-slate-500 border-b border-slate-200">
            <tr>
              <th class="py-2 pr-3">Jumlah</th>
              <th class="py-2 pr-3">Harga / pcs</th>
              <th class="py-2 text-right">Total</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr
              v-for="tier in store.tierPrices"
              :key="tier.qty"
              :class="tier.qty === store.qty ? 'bg-blue-50/70 font-semibold' : ''"
              class="cursor-pointer hover:bg-slate-50"
              @click="store.qty = tier.qty"
            >
              <td class="py-2.5 pr-3">{{ formatNum(tier.qty) }} pcs</td>
              <td class="py-2.5 pr-3 text-blue-700">{{ formatRp(tier.price_per_pcs) }}</td>
              <td class="py-2.5 text-right">{{ formatRp(tier.total_price) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="store.tierPrices.length" class="mt-2 text-xs text-slate-500">
        Estimasi berat ({{ formatNum(store.qty) }} pcs): <strong class="text-slate-700">~{{ estimatedWeightKg }} kg</strong>
        ({{ estimatedWeightPerPcs }} g/pcs)
      </p>
      <p v-else class="text-sm text-amber-600">
        Ukuran dus melebihi kapasitas plano yang dipilih. Silakan pilih plano lebih besar atau perkecil ukuran.
      </p>
    </div>

    <!-- Perbandingan Opsi Bahan -->
    <div class="bg-white rounded-xl border border-slate-200 p-4" v-if="store.materialComparison.length">
      <h3 class="text-sm font-semibold text-slate-800 mb-2">Perbandingan Bahan ({{ formatNum(store.qty) }} pcs)</h3>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div
          v-for="item in store.materialComparison"
          :key="item.material.id"
          @click="store.materialId = item.material.id"
          :class="item.material.id === store.materialId ? 'border-blue-500 bg-blue-50/50' : 'border-slate-200 hover:border-slate-300'"
          class="border rounded-lg p-2.5 cursor-pointer flex items-center justify-between"
        >
          <div>
            <div class="text-xs font-semibold text-slate-800">{{ item.material.name }}</div>
            <div class="text-[11px] text-slate-500">{{ formatRp(item.price_per_pcs) }} / pcs</div>
          </div>
          <div class="text-xs font-bold text-slate-900">{{ formatRp(item.total_price) }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useSimulatorStore } from '../stores/simulator'
const store = useSimulatorStore()

const estimatedWeightPerPcs = computed(() => {
  const dl = store.dieline
  const mat = store.selectedMaterial
  if (!dl || !mat) return 0
  return Number((((dl.ukuranTotal.w * dl.ukuranTotal.h) / 10000) * mat.gramasi).toFixed(1))
})

const estimatedWeightKg = computed(() => {
  return Number(((estimatedWeightPerPcs.value * store.qty) / 1000).toFixed(2))
})

const formatRp = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)

const formatNum = (val) => new Intl.NumberFormat('id-ID').format(val || 0)
</script>
