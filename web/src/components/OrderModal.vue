<template>
  <div v-if="quotation" class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4">
    <Card class="max-w-lg w-full p-5 shadow-xl space-y-4 max-h-[90vh] overflow-y-auto">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-bold text-slate-900">Pesan Sekarang ({{ quotation.quote_number }})</h2>
        <button @click="$emit('close')" class="text-slate-400 hover:text-slate-600 text-lg leading-none cursor-pointer">&times;</button>
      </div>

      <div v-if="error" class="bg-red-50 border border-red-200 text-red-700 text-xs p-2.5 rounded-lg">
        {{ error }}
      </div>

      <form @submit.prevent="submitOrder" class="space-y-3">
        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Pilih Jumlah (Tier Qty)</label>
          <select v-model.number="qty" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
            <option v-for="t in quotation.tier_prices" :key="t.qty" :value="t.qty">
              {{ t.qty.toLocaleString('id-ID') }} pcs — {{ formatRp(t.total_price) }} ({{ formatRp(t.price_per_pcs) }}/pcs)
            </option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Nama Penerima / Perusahaan</label>
          <Input v-model="customerName" required placeholder="Contoh: Budi Santoso" />
        </div>

        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">No. HP / WhatsApp</label>
          <Input v-model="customerPhone" required placeholder="0812xxxxxxxx" />
        </div>

        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Alamat Pengiriman Lengkap</label>
          <textarea
            v-model="shippingAddress"
            required
            rows="2"
            class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
            placeholder="Jl. Contoh No. 12, Kota, Kode Pos"
          ></textarea>
        </div>

        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Opsi Pembayaran (Transfer Manual)</label>
          <div class="grid grid-cols-2 gap-2">
            <label class="border rounded-lg p-2.5 text-xs cursor-pointer flex items-center gap-2" :class="paymentType === 'dp' ? 'border-blue-500 bg-blue-50/50' : 'border-slate-200'">
              <input type="radio" v-model="paymentType" value="dp" />
              <span>DP 50%</span>
            </label>
            <label class="border rounded-lg p-2.5 text-xs cursor-pointer flex items-center gap-2" :class="paymentType === 'lunas' ? 'border-blue-500 bg-blue-50/50' : 'border-slate-200'">
              <input type="radio" v-model="paymentType" value="lunas" />
              <span>Lunas 100%</span>
            </label>
          </div>
        </div>

        <Button type="submit" :disabled="busy" size="lg" class="w-full">
          {{ busy ? 'Membuat Pesanan...' : 'Buat Pesanan' }}
        </Button>
      </form>
    </Card>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Card from './ui/Card.vue'
import Button from './ui/Button.vue'
import Input from './ui/Input.vue'

const props = defineProps({
  quotation: { type: Object, default: null }
})
const emit = defineEmits(['close'])
const router = useRouter()

const qty = ref(1000)
const customerName = ref('')
const customerPhone = ref('')
const shippingAddress = ref('')
const paymentType = ref('dp')
const error = ref('')
const busy = ref(false)

watch(
  () => props.quotation,
  (q) => {
    if (q?.tier_prices?.length) {
      qty.value = q.spec?.qty || q.tier_prices[0].qty
    }
  },
  { immediate: true }
)

const formatRp = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)

async function submitOrder() {
  error.value = ''
  busy.value = true
  try {
    const res = await fetch('/api/orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        quotation_id: props.quotation.id,
        qty: qty.value,
        customer_name: customerName.value,
        customer_phone: customerPhone.value,
        shipping_address: shippingAddress.value,
        payment_type: paymentType.value
      })
    })
    if (!res.ok) throw new Error(await res.text())
    emit('close')
    router.push('/pesanan')
  } catch (e) {
    error.value = e.message || 'Gagal membuat pesanan'
  } finally {
    busy.value = false
  }
}
</script>
