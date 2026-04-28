import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'
import App from './App.vue'
import Login from './views/Login.vue'
import Register from './views/Register.vue'
import Profile from './views/Profile.vue'
import Feed from './views/Feed.vue'
import Groups from './views/Groups.vue'
import Chat from './views/Chat.vue'

const routes = [
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/profile', component: Profile },
  { path: '/feed', component: Feed },
  { path: '/groups', component: Groups },
  { path: '/chat', component: Chat },
  { path: '/', redirect: '/feed' }
]

const router = createRouter({ history: createWebHistory(), routes })
const pinia = createPinia()

createApp(App).use(router).use(pinia).mount('#app')