<template>
  <div class="register-container">
    <div class="register-card">
      <h1>Join SocialHub</h1>
      <p class="subtitle">Create your account and start connecting</p>

      <div v-if="error" class="error-message">{{ error }}</div>
      <div v-if="success" class="success-message">{{ success }}</div>

      <form @submit.prevent="register" class="register-form">
        <div class="form-row">
          <div class="form-group">
            <label>First Name</label>
            <input v-model="firstName" placeholder="John" required>
          </div>
          <div class="form-group">
            <label>Last Name</label>
            <input v-model="lastName" placeholder="Doe" required>
          </div>
        </div>
        <div class="form-group">
          <label>Email</label>
          <input v-model="email" type="email" placeholder="your@email.com" required>
        </div>
        <div class="form-group">
          <label>Password</label>
          <input v-model="password" type="password" placeholder="••••••••" required>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label>Date of Birth</label>
            <input v-model="dateOfBirth" type="date">
          </div>
          <div class="form-group">
            <label>Nickname (Optional)</label>
            <input v-model="nickname" placeholder="@nickname">
          </div>
        </div>
        <div class="form-group">
          <label>About Me (Optional)</label>
          <textarea v-model="aboutMe" placeholder="Tell us about yourself..."></textarea>
        </div>
        <button type="submit" class="btn-primary" :disabled="loading">
          {{ loading ? 'Creating Account...' : 'Create Account' }}
        </button>
      </form>
      <p class="login-link">
        Already have an account?
        <router-link to="/login">Sign in</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import { useUserStore } from '../stores/user'

export default {
  data() {
    return {
      email: '', password: '', firstName: '', lastName: '',
      dateOfBirth: '', nickname: '', aboutMe: '', error: '', success: '', loading: false
    }
  },
  setup() { return { userStore: useUserStore() } },
  methods: {
    async register() {
      this.error = ''; this.success = ''; this.loading = true
      if (!this.firstName.trim() || !this.lastName.trim()) {
        this.error = '❌ First and last names required'; this.loading = false; return
      }
      if (!this.email.trim()) { this.error = '❌ Email required'; this.loading = false; return }
      if (this.password.length < 6) { this.error = '❌ Password min 6 chars'; this.loading = false; return }
      try {
        const result = await this.userStore.register({
          email: this.email, password: this.password, first_name: this.firstName,
          last_name: this.lastName, date_of_birth: this.dateOfBirth,
          nickname: this.nickname, about_me: this.aboutMe
        })
        if (result) {
          this.success = '✅ Success! Redirecting...'
          setTimeout(() => { this.$router.push('/login') }, 1500)
        } else {
          this.error = '❌ Registration failed'
        }
      } catch (e) {
        this.error = '❌ ' + (e.response?.data?.error || 'Failed')
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.register-container {
  min-height: 100vh; display: flex; align-items: center; justify-content: center;
  background: linear-gradient(135deg, #0f0f1e 0%, #1a1a2e 100%); padding: 2rem;
}
.register-card {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 12px; padding: 2.5rem;
  width: 100%; max-width: 600px; box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
}
.register-card h1 {
  font-size: 2rem; background: linear-gradient(90deg, #00d4ff, #0099ff);
  -webkit-background-clip: text; -webkit-text-fill-color: transparent;
  margin-bottom: 0.5rem; text-align: center;
}
.subtitle { color: #a8a8a8; text-align: center; margin-bottom: 2rem; font-size: 0.95rem; }
.error-message { padding: 1rem; background: rgba(255, 102, 102, 0.1);
  border: 1px solid rgba(255, 102, 102, 0.3); border-radius: 6px; color: #ff6666; margin-bottom: 1rem; }
.success-message { padding: 1rem; background: rgba(77, 233, 77, 0.1);
  border: 1px solid rgba(77, 233, 77, 0.3); border-radius: 6px; color: #4de94d; margin-bottom: 1rem; }
.register-form { display: flex; flex-direction: column; gap: 1.5rem; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }
.form-group { display: flex; flex-direction: column; gap: 0.5rem; }
.form-group label { color: #e8e8e8; font-weight: 500; font-size: 0.9rem; }
.form-group input, .form-group textarea {
  padding: 0.8rem 1rem; border: 1px solid rgba(0, 212, 255, 0.3); border-radius: 6px;
  background: rgba(0, 0, 0, 0.3); color: #e8e8e8; font-size: 0.95rem;
  transition: all 0.3s ease; font-family: inherit;
}
.form-group input:focus, .form-group textarea:focus {
  outline: none; border-color: #00d4ff; background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}
.form-group textarea { resize: vertical; min-height: 80px; }
.btn-primary {
  padding: 0.9rem 1.5rem; background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e; border: none; border-radius: 6px; font-weight: 600; cursor: pointer;
  font-size: 0.95rem; transition: all 0.3s ease; margin-top: 0.5rem;
}
.btn-primary:hover:not(:disabled) { transform: translateY(-2px); box-shadow: 0 6px 20px rgba(0, 212, 255, 0.4); }
.btn-primary:disabled { opacity: 0.6; cursor: not-allowed; }
.login-link { text-align: center; color: #a8a8a8; font-size: 0.9rem; margin-top: 1rem; }
.login-link a { color: #00d4ff; text-decoration: none; font-weight: 600; transition: color 0.3s ease; }
.login-link a:hover { color: #0099ff; }
@media (max-width: 600px) {
  .register-card { padding: 1.5rem; }
  .form-row { grid-template-columns: 1fr; }
  .register-card h1 { font-size: 1.5rem; }
}
</style>
