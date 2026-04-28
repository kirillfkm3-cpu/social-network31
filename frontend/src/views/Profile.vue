<template>
  <div class="profile-container">
    <div class="profile-header">
      <div class="avatar-section">
        <div v-if="user.avatar" class="avatar">
          <img :src="user.avatar" alt="Avatar">
        </div>
        <div v-else class="avatar-placeholder">
          👤
        </div>
        <label class="upload-btn">
          <input type="file" @change="uploadAvatar" style="display: none;">
          📷 Change Avatar
        </label>
      </div>
      <div class="profile-info">
        <h1 class="name">{{ user.first_name }} {{ user.last_name }}</h1>
        <p class="nickname">@{{ user.nickname }}</p>
        <p class="about">{{ user.about_me }}</p>
        <div class="profile-stats">
          <div class="stat">
            <span class="stat-number">{{ followers }}</span>
            <span class="stat-label">Followers</span>
          </div>
          <div class="stat">
            <span class="stat-number">{{ following }}</span>
            <span class="stat-label">Following</span>
          </div>
          <div class="stat">
            <span class="stat-number">{{ postsCount }}</span>
            <span class="stat-label">Posts</span>
          </div>
        </div>
      </div>
    </div>

    <div class="profile-settings">
      <h2>Profile Settings</h2>
      <form @submit.prevent="updateProfile" class="settings-form">
        <div class="form-group">
          <label>First Name</label>
          <input v-model="user.first_name" type="text" class="form-input">
        </div>
        <div class="form-group">
          <label>Last Name</label>
          <input v-model="user.last_name" type="text" class="form-input">
        </div>
        <div class="form-group">
          <label>Nickname</label>
          <input v-model="user.nickname" type="text" class="form-input">
        </div>
        <div class="form-group">
          <label>About Me</label>
          <textarea v-model="user.about_me" class="form-textarea"></textarea>
        </div>
        <div class="form-group">
          <label class="checkbox-label">
            <input type="checkbox" v-model="user.is_public">
            Public Profile
          </label>
        </div>
        <button type="submit" class="btn-update">Update Profile</button>
      </form>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return {
      user: {},
      followers: 0,
      following: 0,
      postsCount: 0
    }
  },
  async mounted() {
    try {
      const res = await axios.get('/api/profile')
      this.user = res.data
      // Mock stats - in real app, fetch from API
      this.followers = Math.floor(Math.random() * 100)
      this.following = Math.floor(Math.random() * 100)
      this.postsCount = Math.floor(Math.random() * 50)
    } catch (e) {
      console.error('Failed to load profile')
    }
  },
  methods: {
    async updateProfile() {
      try {
        await axios.post('/api/profile/update', this.user)
        alert('Profile updated successfully!')
      } catch (e) {
        console.error('Failed to update profile')
        alert('Failed to update profile')
      }
    },
    async uploadAvatar(e) {
      const file = e.target.files[0]
      if (!file) return
      try {
        const formData = new FormData()
        formData.append('avatar', file)
        const res = await axios.post('/api/upload/avatar', formData)
        this.user.avatar = res.data.avatar
        alert('Avatar uploaded successfully!')
      } catch (e) {
        console.error('Failed to upload avatar')
        alert('Failed to upload avatar')
      }
    }
  }
}
</script>

<style scoped>
.profile-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 2rem 1rem;
}

.profile-header {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 12px;
  padding: 2rem;
  margin-bottom: 2rem;
  display: flex;
  gap: 2rem;
  align-items: center;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.1);
}

.avatar-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
}

.avatar {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  overflow: hidden;
  border: 3px solid rgba(0, 212, 255, 0.5);
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-placeholder {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  background: rgba(0, 212, 255, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 3rem;
  border: 3px solid rgba(0, 212, 255, 0.5);
}

.upload-btn {
  padding: 0.5rem 1rem;
  background: rgba(0, 212, 255, 0.2);
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 6px;
  color: #00d4ff;
  cursor: pointer;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.upload-btn:hover {
  background: rgba(0, 212, 255, 0.3);
}

.profile-info {
  flex: 1;
}

.name {
  color: #e8e8e8;
  font-size: 2rem;
  font-weight: 700;
  margin-bottom: 0.5rem;
}

.nickname {
  color: #00d4ff;
  font-size: 1.1rem;
  margin-bottom: 1rem;
}

.about {
  color: #a8a8a8;
  font-size: 1rem;
  line-height: 1.5;
  margin-bottom: 1.5rem;
}

.profile-stats {
  display: flex;
  gap: 2rem;
}

.stat {
  text-align: center;
}

.stat-number {
  display: block;
  color: #00d4ff;
  font-size: 1.5rem;
  font-weight: 600;
}

.stat-label {
  color: #a8a8a8;
  font-size: 0.9rem;
}

.profile-settings {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 12px;
  padding: 2rem;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.1);
}

.profile-settings h2 {
  color: #00d4ff;
  font-size: 1.5rem;
  margin-bottom: 1.5rem;
}

.settings-form {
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
  font-weight: 600;
}

.form-input {
  padding: 0.75rem;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  font-family: inherit;
  font-size: 0.95rem;
  transition: all 0.3s ease;
}

.form-input:focus {
  outline: none;
  border-color: #00d4ff;
  background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.form-textarea {
  padding: 0.75rem;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  font-family: inherit;
  font-size: 0.95rem;
  resize: vertical;
  min-height: 100px;
  transition: all 0.3s ease;
}

.form-textarea:focus {
  outline: none;
  border-color: #00d4ff;
  background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #e8e8e8;
  cursor: pointer;
}

.checkbox-label input[type="checkbox"] {
  width: auto;
  margin: 0;
}

.btn-update {
  align-self: flex-start;
  padding: 0.75rem 1.5rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border: none;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  font-size: 0.95rem;
  transition: all 0.3s ease;
}

.btn-update:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.4);
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    text-align: center;
  }

  .profile-stats {
    justify-content: center;
  }
}
</style>