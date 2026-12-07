<template>
  <div v-if="auth.showAuthModal" class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl max-w-md w-full p-5 shadow-xl border border-slate-200 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-bold text-slate-900">
          {{ mode === 'login' ? 'Masuk ke Akun Anda' : 'Daftar Akun Baru' }}
        </h2>
        <button @click="auth.showAuthModal = false" class="text-slate-400 hover:text-slate-600 text-lg leading-none">&times;</button>
      </div>

      <p class="text-xs text-slate-500">
        Masuk atau daftar untuk menyimpan penawaran harga dan mengunduh PDF.
      </p>

      <div v-if="error" class="bg-red-50 border border-red-200 text-red-700 text-xs p-2.5 rounded-lg">
        {{ error }}
      </div>

      <form @submit.prevent="submit" class="space-y-3">
        <div v-if="mode === 'register'">
          <label class="block text-xs font-medium text-slate-700 mb-1">Nama Lengkap</label>
          <input v-model="name" type="text" required class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Email</label>
          <input v-model="email" type="email" required class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-medium text-slate-700 mb-1">Password</label>
          <input v-model="password" type="password" required minlength="6" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
        </div>
        <button
          type="submit"
          :disabled="busy"
          class="w-full bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white font-semibold py-2.5 rounded-lg text-sm cursor-pointer"
        >
          {{ busy ? 'Memproses...' : mode === 'login' ? 'Masuk' : 'Daftar & Simpan' }}
        </button>
      </form>

      <div class="relative flex py-1 items-center">
        <div class="flex-grow border-t border-slate-200"></div>
        <span class="flex-shrink mx-3 text-[11px] text-slate-400">atau</span>
        <div class="flex-grow border-t border-slate-200"></div>
      </div>

      <a
        href="/api/auth/google/login"
        class="w-full border border-slate-300 hover:bg-slate-50 text-slate-700 font-medium py-2.5 rounded-lg text-sm flex items-center justify-center gap-2"
      >
        <span>Masuk dengan Google</span>
      </a>

      <div class="text-center text-xs text-slate-600">
        <span v-if="mode === 'login'">
          Belum punya akun?
          <button @click="mode = 'register'; error = ''" class="text-blue-600 font-semibold hover:underline cursor-pointer">Daftar</button>
        </span>
        <span v-else>
          Sudah punya akun?
          <button @click="mode = 'login'; error = ''" class="text-blue-600 font-semibold hover:underline cursor-pointer">Masuk</button>
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const mode = ref('login')
const name = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  error.value = ''
  busy.value = true
  try {
    if (mode.value === 'login') {
      await auth.login(email.value, password.value)
    } else {
      await auth.register(name.value, email.value, password.value)
    }
  } catch (e) {
    error.value = e.message || 'Gagal autentikasi'
  } finally {
    busy.value = false
  }
}
</script>
