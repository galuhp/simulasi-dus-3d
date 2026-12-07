<template>
  <div class="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h3 class="text-sm font-semibold text-slate-800">Peta Potong Plano (2D)</h3>
        <p class="text-xs text-slate-500" v-if="nesting && plano">
          {{ nesting.up }} up ({{ nesting.cols }}×{{ nesting.rows }})
          <span v-if="nesting.rotated" class="text-blue-600 font-medium">• Rotasi 90°</span>
          • Efisiensi {{ nesting.efficiency_pct }}% • Sisa {{ nesting.waste_area_cm2 }} cm²
        </p>
      </div>
      <div class="flex items-center gap-1">
        <button @click="zoom = Math.max(0.5, zoom - 0.2)" class="px-2 py-1 text-xs bg-slate-100 hover:bg-slate-200 rounded">-</button>
        <span class="text-xs text-slate-600 w-12 text-center">{{ Math.round(zoom * 100) }}%</span>
        <button @click="zoom = Math.min(3, zoom + 0.2)" class="px-2 py-1 text-xs bg-slate-100 hover:bg-slate-200 rounded">+</button>
        <button @click="resetView" class="px-2 py-1 text-xs bg-slate-100 hover:bg-slate-200 rounded">Reset</button>
      </div>
    </div>

    <div
      class="w-full h-56 bg-slate-50 border border-slate-200 rounded-lg overflow-hidden cursor-grab active:cursor-grabbing"
      @mousedown="startPan"
      @mousemove="onPan"
      @mouseup="endPan"
      @mouseleave="endPan"
    >
      <svg
        v-if="plano && nesting"
        :viewBox="`0 0 ${plano.width_cm} ${plano.height_cm}`"
        class="w-full h-full"
        :style="{ transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})`, transformOrigin: 'center' }"
      >
        <!-- Plano sheet -->
        <rect x="0" y="0" :width="plano.width_cm" :height="plano.height_cm" fill="#ffffff" stroke="#94a3b8" stroke-width="0.4" />
        <!-- Gripper margin -->
        <rect x="0" y="0" :width="plano.width_cm" :height="gripperCm" fill="#fee2e2" opacity="0.7" />
        <rect x="0" y="0" :width="gripperCm" :height="plano.height_cm" fill="#fee2e2" opacity="0.7" />

        <!-- Nested items -->
        <g v-for="idx in nesting.up" :key="idx">
          <rect
            :x="gripperCm + ((idx - 1) % nesting.cols) * (nesting.item_w + kerfCm)"
            :y="gripperCm + Math.floor((idx - 1) / nesting.cols) * (nesting.item_h + kerfCm)"
            :width="nesting.item_w"
            :height="nesting.item_h"
            fill="#dbeafe"
            stroke="#2563eb"
            stroke-width="0.3"
          />
        </g>
      </svg>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

defineProps({
  plano: { type: Object, default: null },
  nesting: { type: Object, default: null },
  gripperCm: { type: Number, default: 1.5 },
  kerfCm: { type: Number, default: 0.4 }
})

const zoom = ref(1)
const pan = ref({ x: 0, y: 0 })
let dragging = false
let last = { x: 0, y: 0 }

function startPan(e) {
  dragging = true
  last = { x: e.clientX, y: e.clientY }
}
function onPan(e) {
  if (!dragging) return
  pan.value = {
    x: pan.value.x + (e.clientX - last.x),
    y: pan.value.y + (e.clientY - last.y)
  }
  last = { x: e.clientX, y: e.clientY }
}
function endPan() {
  dragging = false
}
function resetView() {
  zoom.value = 1
  pan.value = { x: 0, y: 0 }
}
</script>
