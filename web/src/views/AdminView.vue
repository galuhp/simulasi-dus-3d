<template>
  <div class="min-h-screen flex flex-col bg-slate-50">
    <header class="bg-white border-b border-slate-200 sticky top-0 z-20">
      <div class="max-w-7xl mx-auto px-4 py-3 flex items-center justify-between">
        <div class="flex items-center gap-4">
          <router-link to="/" class="text-sm font-semibold text-blue-600 hover:underline">&larr; Simulator</router-link>
          <h1 class="text-sm sm:text-base font-bold text-slate-900">Panel Admin</h1>
        </div>
        <div class="flex gap-2">
          <Button size="sm" :variant="tab === 'orders' ? 'default' : 'outline'" @click="tab = 'orders'">Pesanan</Button>
          <Button size="sm" :variant="tab === 'master' ? 'default' : 'outline'" @click="tab = 'master'">Master Data</Button>
          <Button size="sm" :variant="tab === 'customers' ? 'default' : 'outline'" @click="tab = 'customers'">Pelanggan</Button>
        </div>
      </div>
    </header>

    <main class="flex-1 max-w-7xl w-full mx-auto px-4 py-6">
      <div v-if="!auth.user || auth.user.role !== 'admin'" class="bg-white rounded-xl border border-slate-200 p-8 text-center text-sm text-red-600">
        Akses ditolak. Halaman ini khusus untuk akun Admin.
      </div>

      <!-- TAB PESANAN -->
      <div v-else-if="tab === 'orders'" class="space-y-4">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs font-medium text-slate-600">Filter Status:</span>
          <select v-model="statusFilter" @change="loadOrders" class="rounded-lg border border-slate-300 px-3 py-1.5 text-xs bg-white">
            <option value="semua">Semua</option>
            <option value="menunggu_bayar">Menunggu Bayar</option>
            <option value="cek_desain">Cek Desain</option>
            <option value="revisi_desain">Revisi Desain</option>
            <option value="produksi">Produksi</option>
            <option value="kirim">Dikirim</option>
            <option value="selesai">Selesai</option>
            <option value="dibatalkan">Dibatalkan</option>
          </select>
        </div>

        <Card v-for="o in orders" :key="o.id" class="p-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="text-sm font-bold text-slate-900">{{ o.order_number }}</span>
              <span class="ml-2 text-xs text-slate-500">{{ o.customer_name }} ({{ o.customer_phone }})</span>
            </div>
            <Badge>{{ o.status }}</Badge>
          </div>

          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs text-slate-600 bg-slate-50 p-2.5 rounded-lg">
            <div><span class="text-slate-400 block">Produk</span>{{ o.spec.model_name }} ({{ o.spec.p }}×{{ o.spec.l }}×{{ o.spec.t }} cm)</div>
            <div><span class="text-slate-400 block">Jumlah</span>{{ o.qty }} pcs</div>
            <div><span class="text-slate-400 block">Total</span>{{ formatRp(o.total_price) }}</div>
            <div><span class="text-slate-400 block">Alamat</span>{{ o.shipping_address }}</div>
          </div>

          <div class="flex flex-wrap items-center gap-3 text-xs">
            <a v-if="o.design_file_path" :href="`/api/admin/uploads/${o.design_file_path}`" target="_blank" class="text-blue-600 hover:underline font-medium">
              Unduh File Desain
            </a>
            <span v-else class="text-slate-400">Belum ada desain</span>

            <a v-if="o.payment_proof_path" :href="`/api/admin/uploads/${o.payment_proof_path}`" target="_blank" class="text-emerald-600 hover:underline font-medium">
              Lihat Bukti Bayar
            </a>
            <span v-else class="text-slate-400">Belum ada bukti bayar</span>
          </div>

          <div class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-100">
            <select v-model="o._nextStatus" class="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
              <option value="menunggu_bayar">menunggu_bayar</option>
              <option value="cek_desain">cek_desain</option>
              <option value="revisi_desain">revisi_desain</option>
              <option value="produksi">produksi</option>
              <option value="kirim">kirim</option>
              <option value="selesai">selesai</option>
              <option value="dibatalkan">dibatalkan</option>
            </select>
            <Input v-model="o._revNote" placeholder="Catatan revisi / keterangan (opsional)" class="h-8 text-xs max-w-xs" />
            <Button size="sm" @click="updateOrder(o)">Simpan Status</Button>
          </div>
        </Card>
      </div>

      <!-- TAB MASTER DATA (Komponen CRUD Generik) -->
      <div v-else-if="tab === 'master'" class="space-y-6">
        <GenericCrud
          title="Bahan &amp; Gramasi"
          resource="materials"
          :fields="[
            { key: 'code', label: 'Kode' },
            { key: 'name', label: 'Nama Bahan' },
            { key: 'gramasi', label: 'Gramasi', type: 'number' },
            { key: 'thickness_mm', label: 'Tebal (mm)', type: 'number', step: '0.01' }
          ]"
        />
        <GenericCrud
          title="Ukuran Plano"
          resource="plano_sizes"
          :fields="[
            { key: 'name', label: 'Nama Plano' },
            { key: 'width_cm', label: 'Lebar (cm)', type: 'number', step: '0.1' },
            { key: 'height_cm', label: 'Tinggi (cm)', type: 'number', step: '0.1' }
          ]"
        />
        <GenericCrud
          title="Tarif Cetak"
          resource="print_rates"
          :fields="[
            { key: 'code', label: 'Kode' },
            { key: 'name', label: 'Nama Cetak' },
            { key: 'setup_cost', label: 'Biaya Setup', type: 'number' },
            { key: 'rate_per_sheet', label: 'Tarif / Lembar', type: 'number' }
          ]"
        />
        <GenericCrud
          title="Tarif Finishing"
          resource="finishing_rates"
          :fields="[
            { key: 'code', label: 'Kode' },
            { key: 'name', label: 'Nama Finishing' },
            { key: 'unit_type', label: 'Satuan (per_sheet/per_pcs)' },
            { key: 'rate', label: 'Tarif', type: 'number' }
          ]"
        />
        <GenericCrud
          title="Pengaturan Margin, Waste &amp; Pisau"
          resource="pricing_settings"
          :single-row="true"
          :fields="[
            { key: 'margin_pct', label: 'Margin (0.30 = 30%)', type: 'number', step: '0.01' },
            { key: 'waste_pct', label: 'Waste (0.05 = 5%)', type: 'number', step: '0.01' },
            { key: 'gripper_cm', label: 'Gripper (cm)', type: 'number', step: '0.1' },
            { key: 'kerf_cm', label: 'Kerf (cm)', type: 'number', step: '0.1' },
            { key: 'die_cut_base_cost', label: 'Pisau Awal', type: 'number' },
            { key: 'die_cut_rate_per_sheet', label: 'Pond / Lembar', type: 'number' },
            { key: 'glue_fold_rate_per_pcs', label: 'Lem & Lipat / pcs', type: 'number' }
          ]"
        />
      </div>

      <!-- TAB PELANGGAN (Read-Only) -->
      <Card v-else-if="tab === 'customers'" class="p-4 overflow-x-auto">
        <h3 class="text-sm font-bold text-slate-900 mb-3">Daftar Pelanggan</h3>
        <table class="w-full text-xs text-left">
          <thead class="text-slate-500 border-b border-slate-200">
            <tr>
              <th class="py-2 pr-3">Nama</th>
              <th class="py-2 pr-3">Email</th>
              <th class="py-2 pr-3">Role</th>
              <th class="py-2 text-right">Total Pesanan</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="c in customers" :key="c.id">
              <td class="py-2 pr-3 font-medium">{{ c.name }}</td>
              <td class="py-2 pr-3">{{ c.email }}</td>
              <td class="py-2 pr-3">{{ c.role }}</td>
              <td class="py-2 text-right">{{ c.total_orders }}</td>
            </tr>
          </tbody>
        </table>
      </Card>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import Card from '../components/ui/Card.vue'
import Button from '../components/ui/Button.vue'
import Input from '../components/ui/Input.vue'
import Badge from '../components/ui/Badge.vue'
import GenericCrud from '../components/admin/GenericCrud.vue'

const auth = useAuthStore()
const tab = ref('orders')
const statusFilter = ref('semua')
const orders = ref([])
const customers = ref([])

async function loadOrders() {
  const res = await fetch(`/api/admin/orders?status=${statusFilter.value}`)
  if (res.ok) {
    const data = await res.json()
    orders.value = data.map((o) => ({ ...o, _nextStatus: o.status, _revNote: o.revision_note || '' }))
  }
}

async function loadCustomers() {
  const res = await fetch('/api/admin/customers')
  if (res.ok) customers.value = await res.json()
}

async function updateOrder(o) {
  const res = await fetch(`/api/admin/orders/${o.id}/status`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status: o._nextStatus, revision_note: o._revNote })
  })
  if (res.ok) await loadOrders()
}

const formatRp = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)

onMounted(async () => {
  if (!auth.checked) await auth.fetchMe()
  if (auth.user?.role === 'admin') {
    await loadOrders()
    await loadCustomers()
  }
})
</script>
