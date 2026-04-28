import { createStore } from 'vuex'

export default createStore({
  state: {
    user: null,
    posts: [],
    notifications: []
  },
  mutations: {
    setUser(state, user) {
      state.user = user
    },
    setPosts(state, posts) {
      state.posts = posts
    },
    addNotification(state, notification) {
      state.notifications.push(notification)
    }
  },
  actions: {
    async login({ commit }, credentials) {
      const response = await fetch('/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(credentials)
      })
      if (response.ok) {
        const user = await response.json()
        commit('setUser', user)
        return true
      }
      return false
    },
    async register({ commit }, userData) {
      const response = await fetch('/api/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(userData)
      })
      return response.ok
    },
    async fetchPosts({ commit }) {
      const response = await fetch('/api/posts')
      if (response.ok) {
        const posts = await response.json()
        commit('setPosts', posts)
      }
    }
  }
})