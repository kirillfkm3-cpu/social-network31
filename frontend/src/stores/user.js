import { defineStore } from 'pinia'
import axios from 'axios'

export const useUserStore = defineStore('user', {
  state: () => ({
    user: null,
    error: null
  }),
  actions: {
    async login(credentials) {
      try {
        this.error = null
        const response = await axios.post('/api/login', credentials)
        this.user = response.data
        return true
      } catch (e) {
        this.error = e.response?.data?.error || 'Login failed'
        throw e
      }
    },
    async register(userData) {
      try {
        this.error = null
        const response = await axios.post('/api/register', userData)
        this.user = response.data
        return true
      } catch (e) {
        this.error = e.response?.data?.error || 'Registration failed'
        throw e
      }
    },
    logout() {
      this.user = null
      this.error = null
      axios.post('/api/logout').catch(() => {})
    }
  }
})