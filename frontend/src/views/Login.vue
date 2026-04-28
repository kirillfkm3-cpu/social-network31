<template>
  <div class="login-container">
    <div class="login-card">
      <h1>Welcome Back</h1>
      <p class="subtitle">Sign in to your SocialHub account</p>

      <div v-if="error" class="error-message">{{ error }}</div>

      <form @submit.prevent="login" class="login-form">
        <div class="form-group">
          <label>Email</label>
          <input v-model="email" type="email" placeholder="your@email.com" required>
        </div>
        <div class="form-group">
          <label>Password</label>
          <input v-model="password" type="password" placeholder="••••••••" required>
        </div>
        <button type="submit" class="btn-primary" :disabled="loading">
          {{ loading ? 'Signing in...' : 'Sign In' }}
        </button>
      </form>

      <p class="register-link">
        Don't have an account?
        <router-link to="/register">Create one</router-link>
      </p>

      <div class="demo-credentials">
        <p class="demo-title">Demo Account:</p>
        <p>Email: demo@example.com</p>
        <p>Password: demo123</p>
      </div>
    </div>
  </div>
</template>

<script>
import { useUserStore } from '../stores/user'

export default {
  data() {
    return {
      email: '',
      password: '',
      error: '',
      loading: false
    }
  },
  setup() {
    return { userStore: useUserStore() }
  },
  methods: {
    async login() {
      this.error = ''
      this.loading = true

      if (!this.email.trim() || !this.password.trim()) {
        this.error = '❌ Email and password are required'
        this.loading = false
        return
      }

      try {
        await this.userStore.login({
          email: this.email,
          password: this.password
        })
        this.$router.push('/feed')
      } catch (e) {
        this.error = '❌ ' + (this.userStore.error || 'Login failed')
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #0f0f1e 0%, #1a1a2e 100%);
  padding: 2rem;
}

.login-card {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 12px;
  padding: 2.5rem;
  width: 100%;
  max-width: 400px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  backdrop-filter: blur(10px);
}

.login-card h1 {
  font-size: 2rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin-bottom: 0.5rem;
  text-align: center;
}

.subtitle {
  color: #a8a8a8;
  text-align: center;
  margin-bottom: 2rem;
  font-size: 0.95rem;
}

.error-message {
  padding: 0.8rem;
  background: rgba(255, 102, 102, 0.1);
  border: 1px solid rgba(255, 102, 102, 0.3);
  border-radius: 6px;
  color: #ff6666;
  margin-bottom: 1.5rem;
  font-size: 0.9rem;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.form-group label {
  color: #e8e8e8;
  font-weight: 500;
  font-size: 0.9rem;
}

.form-group input {
  padding: 0.8rem 1rem;
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  font-size: 0.95rem;
  transition: all 0.3s ease;
  font-family: inherit;
}

.form-group input:focus {
  outline: none;
  border-color: #00d4ff;
  background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.btn-primary {
  padding: 0.9rem 1.5rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border: none;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  font-size: 0.95rem;
  transition: all 0.3s ease;
  margin-top: 0.5rem;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(0, 212, 255, 0.4);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.register-link {
  text-align: center;
  color: #a8a8a8;
  font-size: 0.9rem;
  margin-top: 1.5rem;
}

.register-link a {
  color: #00d4ff;
  text-decoration: none;
  font-weight: 600;
  transition: color 0.3s ease;
}

.register-link a:hover {
  color: #0099ff;
}

.demo-credentials {
  margin-top: 2rem;
  padding-top: 1.5rem;
  border-top: 1px solid rgba(0, 212, 255, 0.2);
  font-size: 0.8rem;
  color: #a8a8a8;
}

.demo-title {
  color: #00d4ff;
  font-weight: 600;
  margin-bottom: 0.5rem;
}

.demo-credentials p {
  margin: 0.3rem 0;
}

@media (max-width: 600px) {
  .login-card {
    padding: 1.5rem;
  }

  .login-card h1 {
    font-size: 1.5rem;
  }
}
</style>