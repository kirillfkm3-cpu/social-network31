<template>
  <div class="app">
    <nav class="navbar">
      <div class="navbar-container">
        <div class="navbar-brand">
          <h1>SocialHub</h1>
        </div>
        <div class="navbar-links" v-if="userStore.user">
          <router-link to="/feed" class="nav-link">
            <span class="icon">📰</span> Feed
          </router-link>
          <router-link to="/profile" class="nav-link">
            <span class="icon">👤</span> Profile
          </router-link>
          <router-link to="/groups" class="nav-link">
            <span class="icon">👥</span> Groups
          </router-link>
          <router-link to="/chat" class="nav-link">
            <span class="icon">💬</span> Chat
          </router-link>
          <button @click="logout" class="logout-btn">
            <span class="icon">🚪</span> Logout
          </button>
        </div>
      </div>
    </nav>
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<script>
import { useUserStore } from './stores/user'

export default {
  setup() { return { userStore: useUserStore() } },
  methods: {
    logout() {
      this.userStore.logout()
      this.$router.push('/login')
    }
  }
}
</script>

<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
html, body, #app { height: 100%; }
body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; }
</style>

<style scoped>
.app {
  min-height: 100vh;
  background: linear-gradient(135deg, #0f0f1e 0%, #1a1a2e 100%);
  color: #e8e8e8;
}

.navbar {
  background: linear-gradient(90deg, #0f0f1e 0%, #16213e 100%);
  border-bottom: 2px solid #00d4ff;
  padding: 0;
  position: sticky;
  top: 0;
  z-index: 1000;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.2);
}

.navbar-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 1rem 2rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 2rem;
}

.navbar-brand h1 {
  font-size: 1.8rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin: 0;
  font-weight: 700;
}

.navbar-links {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.nav-link, .logout-btn {
  padding: 0.7rem 1.2rem;
  color: #e8e8e8;
  text-decoration: none;
  border: none;
  background: none;
  cursor: pointer;
  border-radius: 6px;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.95rem;
}

.nav-link:hover, .logout-btn:hover {
  background: rgba(0, 212, 255, 0.2);
  color: #00d4ff;
  transform: translateY(-2px);
}

.icon {
  font-size: 1.2rem;
}

.main-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 2rem;
}
</style>