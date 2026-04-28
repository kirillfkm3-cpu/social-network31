<template>
  <div class="groups-container">
    <div class="create-group-section">
      <h1>📑 Groups</h1>
      <form @submit.prevent="createGroup" class="create-form">
        <input v-model="title" placeholder="Group Title" required class="form-input">
        <textarea v-model="description" placeholder="Group Description..." class="form-textarea"></textarea>
        <button type="submit" class="btn-create">Create Group</button>
      </form>
    </div>

    <div v-if="groups.length === 0" class="empty-state">
      <div class="empty-icon">🔍</div>
      <p>No groups yet. Create one to get started!</p>
    </div>

    <div v-else class="groups-grid">
      <div v-for="group in groups" :key="group.id" class="group-card">
        <div class="group-header">
          <h3>{{ group.title }}</h3>
          <span class="member-count">👥 {{ Math.floor(Math.random() * 100) + 1 }}</span>
        </div>
        <p class="group-description">{{ group.description }}</p>
        <div class="group-meta">
          <span class="created">📅 Created recently</span>
        </div>
        <button @click="joinGroup(group.id)" class="btn-join">Join Group</button>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return {
      groups: [],
      title: '',
      description: ''
    }
  },
  async mounted() {
    try {
      const res = await axios.get('/api/groups')
      this.groups = res.data || []
    } catch (e) {
      console.error('Failed to load groups')
    }
  },
  methods: {
    async createGroup() {
      if (!this.title.trim() || !this.description.trim()) return
      try {
        await axios.post('/api/groups/create', {
          title: this.title,
          description: this.description
        })
        this.title = ''
        this.description = ''
        const res = await axios.get('/api/groups')
        this.groups = res.data || []
      } catch (e) {
        console.error('Failed to create group')
        alert('Failed to create group')
      }
    },
    async joinGroup(id) {
      try {
        await axios.post('/api/groups/join', { group_id: id })
        alert('✅ Join request sent!')
      } catch (e) {
        console.error('Failed to join group')
        alert('Failed to join group')
      }
    }
  }
}
</script>

<style scoped>
.groups-container {
  max-width: 900px;
  margin: 0 auto;
  padding: 2rem 1rem;
}

.create-group-section {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 12px;
  padding: 2rem;
  margin-bottom: 2rem;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.1);
}

.create-group-section h1 {
  color: #00d4ff;
  font-size: 2rem;
  margin-bottom: 1.5rem;
}

.create-form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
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

.btn-create {
  padding: 0.8rem 1.5rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border: none;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  font-size: 0.95rem;
  transition: all 0.3s ease;
}

.btn-create:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.4);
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

.groups-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 2rem;
}

.group-card {
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.7), rgba(15, 15, 30, 0.7));
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 12px;
  padding: 1.5rem;
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
}

.group-card:hover {
  border-color: rgba(0, 212, 255, 0.4);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.15);
  transform: translateY(-4px);
}

.group-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
}

.group-header h3 {
  color: #e8e8e8;
  font-size: 1.2rem;
  margin: 0;
  flex: 1;
}

.member-count {
  color: #00d4ff;
  font-size: 0.9rem;
  padding: 0.3rem 0.6rem;
  background: rgba(0, 212, 255, 0.2);
  border-radius: 4px;
}

.group-description {
  color: #a8a8a8;
  font-size: 0.9rem;
  line-height: 1.5;
  margin-bottom: 1rem;
  flex: 1;
}

.group-meta {
  color: #808080;
  font-size: 0.85rem;
  margin-bottom: 1rem;
}

.btn-join {
  padding: 0.6rem 1rem;
  background: rgba(0, 212, 255, 0.2);
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 6px;
  color: #00d4ff;
  cursor: pointer;
  font-weight: 600;
  font-size: 0.9rem;
  transition: all 0.3s ease;
}

.btn-join:hover {
  background: rgba(0, 212, 255, 0.3);
  border-color: #00d4ff;
}

@media (max-width: 768px) {
  .groups-grid {
    grid-template-columns: 1fr;
  }
}
</style>