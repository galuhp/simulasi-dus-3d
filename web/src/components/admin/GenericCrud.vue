<template>
  <Card class="p-4 space-y-4">
    <div class="flex items-center justify-between">
      <h3 class="text-sm font-bold text-slate-900">{{ title }}</h3>
      <Button v-if="!singleRow" size="sm" @click="startCreate">+ Tambah</Button>
    </div>

    <!-- Form Create / Edit -->
    <form v-if="editing" @submit.prevent="save" class="bg-slate-50 border border-slate-200 rounded-lg p-3 space-y-3">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
        <div v-for="col in fields" :key="col.key">
          <label class="block text-xs font-medium text-slate-700 mb-1">{{ col.label }}</label>
          <Input
            v-model="form[col.key]"
            :type="col.type || 'text'"
            :step="col.step || 'any'"
            required
          />
        </div>
      </div>
      <div class="flex items-center gap-2">
        <Button type="submit" size="sm" :disabled="saving">{{ saving ? 'Menyimpan...' : 'Simpan' }}</Button>
        <Button type="button" variant="outline" size="sm" @click="editing = false">Batal</Button>
      </div>
    </form>

    <!-- Tabel Data -->
    <div class="overflow-x-auto">
      <table class="w-full text-xs text-left">
        <thead class="text-slate-500 border-b border-slate-200">
          <tr>
            <th v-for="col in fields" :key="col.key" class="py-2 pr-3">{{ col.label }}</th>
            <th class="py-2 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="row in rows" :key="row.id" class="hover:bg-slate-50">
            <td v-for="col in fields" :key="col.key" class="py-2 pr-3">{{ row[col.key] }}</td>
            <td class="py-2 text-right space-x-2 whitespace-nowrap">
              <button @click="startEdit(row)" class="text-blue-600 hover:underline font-medium cursor-pointer">Edit</button>
              <button v-if="!singleRow" @click="remove(row.id)" class="text-red-600 hover:underline font-medium cursor-pointer">Hapus</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </Card>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import Card from '../ui/Card.vue'
import Button from '../ui/Button.vue'
import Input from '../ui/Input.vue'

const props = defineProps({
  title: { type: String, required: true },
  resource: { type: String, required: true },
  fields: { type: Array, required: true },
  singleRow: { type: Boolean, default: false }
})

const rows = ref([])
const editing = ref(false)
const editId = ref(null)
const form = ref({})
const saving = ref(false)

async function load() {
  const res = await fetch(`/api/admin/master/${props.resource}`)
  if (res.ok) rows.value = (await res.json()) || []
}

function startCreate() {
  editId.value = null
  form.value = {}
  editing.value = true
}

function startEdit(row) {
  editId.value = row.id
  form.value = { ...row }
  editing.value = true
}

async function save() {
  saving.value = true
  try {
    const url = editId.value
      ? `/api/admin/master/${props.resource}/${editId.value}`
      : `/api/admin/master/${props.resource}`
    const method = editId.value ? 'PUT' : 'POST'
    const res = await fetch(url, {
      method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value)
    })
    if (res.ok) {
      editing.value = false
      await load()
    }
  } finally {
    saving.value = false
  }
}

async function remove(id) {
  if (!confirm('Hapus data ini?')) return
  const res = await fetch(`/api/admin/master/${props.resource}/${id}`, { method: 'DELETE' })
  if (res.ok) await load()
}

watch(() => props.resource, load)
onMounted(load)
</script>
