import { defineStore } from 'pinia'
import axios from 'axios'

const STORAGE_KEY = 'sorgu_denetim_auth'

function loadFromStorage() {
  const raw = localStorage.getItem(STORAGE_KEY)
  if (!raw) return { token: null, username: null, role: null }
  try {
    return JSON.parse(raw)
  } catch {
    return { token: null, username: null, role: null }
  }
}

// auth store: giriş yapmış kullanıcının token/username/role bilgisini tutar.
// localStorage'a yazarak sayfa yenilendiğinde (F5) oturumun kaybolmamasını sağlar.
export const useAuthStore = defineStore('auth', {
  state: () => loadFromStorage(),

  getters: {
    isAuthenticated: (state) => Boolean(state.token),
    isAdmin: (state) => state.role === 'admin',
  },

  actions: {
    async login(username, password) {
      // Burada apiClient değil, düz axios kullanıyoruz: apiClient'ın
      // interceptor'ı zaten bu store'u okuyor, henüz token yokken
      // döngüsel bir bağımlılık oluşturmamak için login isteğini
      // ayrı ve basit tutuyoruz.
      const baseURL = import.meta.env.VITE_API_BASE_URL
      const response = await axios.post(`${baseURL}/login`, { username, password })

      this.token = response.data.token
      this.username = response.data.username
      this.role = response.data.role
      this.persist()
    },

    logout() {
      this.token = null
      this.username = null
      this.role = null
      localStorage.removeItem(STORAGE_KEY)
    },

    persist() {
      localStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({ token: this.token, username: this.username, role: this.role })
      )
    },
  },
})
