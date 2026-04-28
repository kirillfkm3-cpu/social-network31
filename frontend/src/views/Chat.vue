<template>
  <div class="chat-container">
    <div class="chat-sidebar">
      <h2>💬 Chats</h2>
      <div class="contacts-list">
        <div
          v-for="contact in contacts"
          :key="contact.id"
          @click="selectContact(contact)"
          :class="['contact-card', { active: selectedContact?.id === contact.id }]"
        >
          <div class="contact-avatar">{{ contact.avatar }}</div>
          <div class="contact-info">
            <div class="contact-name">{{ contact.name }}</div>
            <div class="contact-status" :class="contact.online ? 'online' : 'offline'">
              {{ contact.online ? '🟢 Online' : '⚪ Offline' }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="chat-main">
      <div v-if="selectedContact" class="chat-window">
        <div class="chat-header">
          <div class="contact-avatar-large">{{ selectedContact.avatar }}</div>
          <div class="header-info">
            <h3>{{ selectedContact.name }}</h3>
            <span :class="['status', selectedContact.online ? 'online' : 'offline']">
              {{ selectedContact.online ? '🟢 Online' : '⚪ Offline' }}
            </span>
          </div>
        </div>

        <div class="messages-area">
          <div v-if="currentMessages.length === 0" class="empty-messages">
            <p>No messages yet. Start the conversation!</p>
          </div>
          <div v-else>
            <div
              v-for="msg in currentMessages"
              :key="msg.id"
              :class="['message', msg.sender === 'me' ? 'sent' : 'received']"
            >
              <div class="message-content">{{ msg.content }}</div>
              <div class="message-time">{{ formatTime(msg.timestamp) }}</div>
            </div>
          </div>
        </div>

        <form @submit.prevent="sendMessage" class="message-form">
          <input
            v-model="messageInput"
            placeholder="Type a message..."
            class="message-input"
          >
          <button type="submit" class="btn-send">📤</button>
        </form>
      </div>

      <div v-else class="empty-chat">
        <div class="empty-icon">💬</div>
        <p>Select a contact to start chatting</p>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  data() {
    return {
      contacts: [
        { id: 1, name: 'Alice Johnson', avatar: '👩', online: true },
        { id: 2, name: 'Bob Smith', avatar: '👨', online: true },
        { id: 3, name: 'Carol White', avatar: '👩‍💼', online: false },
        { id: 4, name: 'David Brown', avatar: '👨‍💻', online: true },
        { id: 5, name: 'Emma Wilson', avatar: '👩‍🎨', online: false }
      ],
      selectedContact: null,
      messageInput: '',
      messages: {
        1: [
          { id: 1, sender: 'them', content: 'Hey! How are you?', timestamp: new Date(Date.now() - 3600000) },
          { id: 2, sender: 'me', content: 'I\'m good, thanks! How about you?', timestamp: new Date(Date.now() - 3500000) },
          { id: 3, sender: 'them', content: 'Pretty great! Want to hang out?', timestamp: new Date(Date.now() - 2000000) },
          { id: 4, sender: 'me', content: 'Sure! When?', timestamp: new Date(Date.now() - 1800000) }
        ],
        2: [
          { id: 1, sender: 'them', content: 'Did you see the new project?', timestamp: new Date(Date.now() - 7200000) },
          { id: 2, sender: 'me', content: 'Not yet, I\'ll check it out', timestamp: new Date(Date.now() - 7000000) }
        ],
        3: [
          { id: 1, sender: 'them', content: 'Hi! Long time no talk', timestamp: new Date(Date.now() - 86400000) }
        ],
        4: [
          { id: 1, sender: 'me', content: 'Let\'s code together', timestamp: new Date(Date.now() - 5400000) },
          { id: 2, sender: 'them', content: 'Sure! I\'m free tomorrow', timestamp: new Date(Date.now() - 4200000) }
        ],
        5: [
          { id: 1, sender: 'them', content: 'Love your artwork!', timestamp: new Date(Date.now() - 10800000) },
          { id: 2, sender: 'me', content: 'Thank you! 💙', timestamp: new Date(Date.now() - 10600000) }
        ]
      }
    }
  },
  computed: {
    currentMessages() {
      return this.selectedContact ? (this.messages[this.selectedContact.id] || []) : []
    }
  },
  methods: {
    selectContact(contact) {
      this.selectedContact = contact
      // Simulate online status change randomly
      setInterval(() => {
        if (this.selectedContact && this.selectedContact.id === contact.id) {
          contact.online = Math.random() > 0.7 ? !contact.online : contact.online
        }
      }, 15000)
    },
    async sendMessage() {
      if (!this.messageInput.trim() || !this.selectedContact) return
      try {
        const newMsg = {
          id: Date.now(),
          sender: 'me',
          content: this.messageInput,
          timestamp: new Date()
        }
        if (!this.messages[this.selectedContact.id]) {
          this.messages[this.selectedContact.id] = []
        }
        this.messages[this.selectedContact.id].push(newMsg)
        
        // Send to backend
        await axios.post('/api/chat/send', {
          recipient_id: this.selectedContact.id,
          content: this.messageInput
        })
        
        this.messageInput = ''
      } catch (e) {
        console.error('Failed to send message')
        alert('Failed to send message')
      }
    },
    formatTime(date) {
      return new Date(date).toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit'
      })
    }
  }
}
</script>

<style scoped>
.chat-container {
  display: flex;
  height: calc(100vh - 70px);
  gap: 0;
  background: #0f0f1e;
}

.chat-sidebar {
  width: 280px;
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.95), rgba(15, 15, 30, 0.95));
  border-right: 1px solid rgba(0, 212, 255, 0.2);
  padding: 1.5rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.chat-sidebar h2 {
  color: #00d4ff;
  font-size: 1.3rem;
  margin-bottom: 1rem;
}

.contacts-list {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}

.contact-card {
  display: flex;
  gap: 1rem;
  padding: 1rem;
  border: 1px solid rgba(0, 212, 255, 0.1);
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.3s ease;
  background: rgba(0, 0, 0, 0.2);
}

.contact-card:hover {
  background: rgba(0, 212, 255, 0.1);
  border-color: rgba(0, 212, 255, 0.3);
}

.contact-card.active {
  background: rgba(0, 212, 255, 0.15);
  border-color: rgba(0, 212, 255, 0.5);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.contact-avatar {
  font-size: 2rem;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 50px;
  height: 50px;
  background: rgba(0, 212, 255, 0.2);
  border-radius: 50%;
  flex-shrink: 0;
}

.contact-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.contact-name {
  color: #e8e8e8;
  font-weight: 600;
  font-size: 0.95rem;
}

.contact-status {
  color: #a8a8a8;
  font-size: 0.8rem;
}

.contact-status.online {
  color: #4de94d;
}

.contact-status.offline {
  color: #a8a8a8;
}

.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: linear-gradient(135deg, rgba(15, 15, 30, 0.8), rgba(22, 33, 62, 0.8));
}

.chat-window {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.chat-header {
  padding: 1.5rem;
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border-bottom: 1px solid rgba(0, 212, 255, 0.2);
  display: flex;
  align-items: center;
  gap: 1rem;
}

.contact-avatar-large {
  font-size: 2.5rem;
  width: 60px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 212, 255, 0.2);
  border-radius: 50%;
}

.header-info h3 {
  color: #e8e8e8;
  margin: 0;
  font-size: 1.1rem;
}

.header-info .status {
  color: #a8a8a8;
  font-size: 0.85rem;
}

.header-info .status.online {
  color: #4de94d;
}

.messages-area {
  flex: 1;
  overflow-y: auto;
  padding: 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.empty-messages {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #a8a8a8;
}

.message {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  max-width: 70%;
}

.message.sent {
  align-self: flex-end;
}

.message.sent .message-content {
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border-radius: 12px 12px 2px 12px;
}

.message.received {
  align-self: flex-start;
}

.message.received .message-content {
  background: rgba(0, 212, 255, 0.15);
  color: #e8e8e8;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 12px 12px 12px 2px;
}

.message-content {
  padding: 0.75rem 1rem;
  word-wrap: break-word;
  font-size: 0.95rem;
}

.message-time {
  font-size: 0.75rem;
  color: #a8a8a8;
  padding: 0 0.5rem;
}

.message-form {
  padding: 1.5rem;
  background: linear-gradient(135deg, rgba(22, 33, 62, 0.9), rgba(15, 15, 30, 0.9));
  border-top: 1px solid rgba(0, 212, 255, 0.2);
  display: flex;
  gap: 0.8rem;
}

.message-input {
  flex: 1;
  padding: 0.8rem 1rem;
  border: 1px solid rgba(0, 212, 255, 0.2);
  border-radius: 20px;
  background: rgba(0, 0, 0, 0.3);
  color: #e8e8e8;
  font-family: inherit;
  font-size: 0.95rem;
  transition: all 0.3s ease;
}

.message-input:focus {
  outline: none;
  border-color: #00d4ff;
  background: rgba(0, 212, 255, 0.1);
  box-shadow: 0 0 10px rgba(0, 212, 255, 0.2);
}

.btn-send {
  padding: 0.8rem 1.2rem;
  background: linear-gradient(90deg, #00d4ff, #0099ff);
  color: #0f0f1e;
  border: none;
  border-radius: 50%;
  width: 45px;
  height: 45px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  font-size: 1rem;
  transition: all 0.3s ease;
  flex-shrink: 0;
}

.btn-send:hover {
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.4);
}

.empty-chat {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #a8a8a8;
}

.empty-icon {
  font-size: 4rem;
  margin-bottom: 1rem;
  opacity: 0.5;
}

@media (max-width: 768px) {
  .chat-container {
    flex-direction: column;
  }

  .chat-sidebar {
    width: 100%;
    max-height: 200px;
    border-right: none;
    border-bottom: 1px solid rgba(0, 212, 255, 0.2);
  }

  .message {
    max-width: 85%;
  }

  .chat-header {
    flex-direction: column;
    text-align: center;
  }
}
</style>