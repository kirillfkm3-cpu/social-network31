<template>
  <div class="feed-container">
    <div class="create-post">
      <div class="post-header">📝 What's on your mind?</div>
      <form @submit.prevent="createPost" class="post-form">
        <textarea v-model="content" placeholder="Share your thoughts..." class="post-textarea"></textarea>
        <div class="form-controls">
          <div class="privacy-group">
            <label>Privacy:</label>
            <select v-model="privacy" class="privacy-select">
              <option value="public">🌍 Public</option>
              <option value="almost_private">👥 Followers Only</option>
              <option value="private">🔒 Private</option>
            </select>
          </div>
          <label class="image-label">
            <input type="file" @change="handleImage" style="display: none;">
            📷 Add Image
          </label>
          <button type="submit" class="btn-post">Post</button>
        </div>
        <div v-if="image" class="image-preview">✓ Image selected: {{ image.name }}</div>
      </form>
    </div>

    <div v-if="posts.length === 0" class="empty-state">
      <div class="empty-icon">📭</div>
      <p>No posts yet. Be the first to share something!</p>
    </div>

    <div v-for="post in posts" :key="post.id" class="post-card">
      <div class="post-header-info">
        <div class="user-info">
          <div class="avatar">👤</div>
          <div>
            <div class="user-name">User #{{ post.user_id }}</div>
            <div class="post-time">{{ formatDate(post.created_at) }}</div>
          </div>
        </div>
        <div class="privacy-badge" :class="post.privacy">{{ getPrivacyLabel(post.privacy) }}</div>
      </div>
      <div class="post-content">{{ post.content }}</div>
      <img v-if="post.image" :src="post.image" class="post-image" alt="Post image">
      <div class="post-actions">
        <button class="action-btn">❤️ Like</button>
        <button class="action-btn">💬 Comment</button>
        <button class="action-btn">📤 Share</button>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  data() { 
    return { 
      posts: [], 
      content: '', 
      privacy: 'public', 
      image: null,
      loading: false
    } 
  },
  async mounted() {
    try {
      const res = await axios.get('/api/posts')
      this.posts = res.data || []
    } catch (e) {
      console.error('Failed to load posts')
    }
  },
  methods: {
    handleImage(e) { this.image = e.target.files[0] },
    async createPost() {
      if (!this.content.trim()) return
      try {
        const formData = new FormData()
        formData.append('content', this.content)
        formData.append('privacy', this.privacy)
        if (this.image) formData.append('image', this.image)
        await axios.post('/api/posts/create', formData)
        this.content = ''
        this.image = null
        const res = await axios.get('/api/posts')
        this.posts = res.data || []
      } catch (e) {
        console.error('Failed to create post')
      }
    },
    formatDate(date) {
      if (!date) return 'Just now'
      return new Date(date).toLocaleDateString()
    },
    getPrivacyLabel(privacy) {
      const labels = { public: '🌍 Public', almost_private: '👥 Followers', private: '🔒 Private' }
      return labels[privacy] || privacy
    }
  }
}
</script>

<style scoped>
.feed-container {
  max-width: 600px;
  margin: 0 auto;
  padding-top: 1rem;
}

.create-post {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 12px;
  padding: 1.5rem;
  margin-bottom: 2rem;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.1);
}

.post-header {
  font-size: 1.1rem;
  font-weight: 600;
  color: #00d4ff;
  margin-bottom: 1rem;
}

.post-form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.post-textarea {
  padding: 1rem;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  font-family: inherit;
  font-size: 0.95rem;
  resize: vertical;
  min-height: 100px;
  transition: all 0.3s ease;
}

.post-textarea:focus {
  outline: none;
  border-color: #00d4ff;
  background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.form-controls {
  display: flex;
  align-items: center;
  gap: 1rem;
  flex-wrap: wrap;
}

.privacy-group {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.privacy-group label {
  color: #a8a8a8;
  font-size: 0.9rem;
}

.privacy-select {
  padding: 0.5rem 0.8rem;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  cursor: pointer;
  font-size: 0.9rem;
}

.privacy-select:focus {
  outline: none;
  border-color: #00d4ff;
}

.image-label {
  padding: 0.5rem 1rem;
  background: rgba(0, 212, 255, 0.2);
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 6px;
  color: #00d4ff;
  cursor: pointer;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.image-label:hover {
  background: rgba(0, 212, 255, 0.3);
}

.btn-post {
  margin-left: auto;
  padding: 0.6rem 1.5rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border: none;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.btn-post:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.4);
}

.image-preview {
  color: #4de94d;
  font-size: 0.85rem;
  margin-top: 0.5rem;
}

.empty-state {
  text-align: center;
  padding: 3rem 1rem;
  color: #a8a8a8;
}

.empty-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.post-card {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.7), rgba(15, 15, 30, 0.7));
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 12px;
  padding: 1.5rem;
  margin-bottom: 1.5rem;
  transition: all 0.3s ease;
}

.post-card:hover {
  border-color: rgba(0, 212, 255, 0.4);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.15);
}

.post-header-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.user-info {
  display: flex;
  gap: 0.8rem;
  align-items: center;
}

.avatar {
  font-size: 2rem;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 212, 255, 0.2);
  border-radius: 50%;
}

.user-name {
  color: #e8e8e8;
  font-weight: 600;
}

.post-time {
  color: #a8a8a8;
  font-size: 0.85rem;
}

.privacy-badge {
  padding: 0.4rem 0.8rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
}

.privacy-badge.public {
  background: rgba(77, 233, 77, 0.2);
  color: #4de94d;
}

.privacy-badge.almost_private {
  background: rgba(0, 212, 255, 0.2);
  color: #00d4ff;
}

.privacy-badge.private {
  background: rgba(255, 102, 102, 0.2);
  color: #ff6666;
}

.post-content {
  color: #e8e8e8;
  line-height: 1.6;
  margin-bottom: 1rem;
  font-size: 0.95rem;
}

.post-image {
  width: 100%;
  border-radius: 8px;
  margin-bottom: 1rem;
  max-height: 400px;
  object-fit: cover;
  border: 1px solid rgba(0, 212, 255, 0.2);
}

.post-actions {
  display: flex;
  gap: 0.5rem;
  border-top: 1px solid rgba(0, 212, 255, 0.1);
  padding-top: 1rem;
}

.action-btn {
  flex: 1;
  padding: 0.6rem;
  background: transparent;
  color: #a8a8a8;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 6px;
  cursor: pointer;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.action-btn:hover {
  color: #00d4ff;
  border-color: rgba(0, 212, 255, 0.4);
  background: rgba(0, 212, 255, 0.1);
}
</style>