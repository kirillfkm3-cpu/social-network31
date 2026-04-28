import { createRouter, createWebHistory } from 'vue-router'
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import Profile from '../views/Profile.vue'
import Feed from '../views/Feed.vue'
import Groups from '../views/Groups.vue'
import Chat from '../views/Chat.vue'

const routes = [
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/profile', component: Profile },
  { path: '/feed', component: Feed },
  { path: '/groups', component: Groups },
  { path: '/chat', component: Chat },
  { path: '/', redirect: '/feed' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

import { useUserStore } from '../stores/user'

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  if (!userStore.user && to.path !== '/login' && to.path !== '/register') {
    next('/login')
  } else {
    next()
  }
})

export default router