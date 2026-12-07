import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    checked: false,
    showAuthModal: false,
    pendingAction: null
  }),
  actions: {
    async fetchMe() {
      try {
        const res = await fetch('/api/auth/me')
        if (res.ok) {
          const data = await res.json()
          this.user = data.user
        }
      } finally {
        this.checked = true
      }
    },
    async login(email, password) {
      const res = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      })
      if (!res.ok) throw new Error(await res.text())
      const data = await res.json()
      this.user = data.user
      this.showAuthModal = false
      if (this.pendingAction) {
        const fn = this.pendingAction
        this.pendingAction = null
        await fn()
      }
    },
    async register(name, email, password) {
      const res = await fetch('/api/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, email, password })
      })
      if (!res.ok) throw new Error(await res.text())
      const data = await res.json()
      this.user = data.user
      this.showAuthModal = false
      if (this.pendingAction) {
        const fn = this.pendingAction
        this.pendingAction = null
        await fn()
      }
    },
    async logout() {
      await fetch('/api/auth/logout', { method: 'POST' })
      this.user = null
    }
  }
})
