import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import Dashboard from './views/Dashboard.vue'
import Apps from './views/Apps.vue'
import AppDetail from './views/AppDetail.vue'
import Clients from './views/Clients.vue'
import Users from './views/Users.vue'
import Login from './views/Login.vue'

// Create router
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { 
      path: '/', 
      name: 'dashboard',
      component: Dashboard,
      meta: { requiresAuth: true }
    },
    { 
      path: '/apps', 
      name: 'apps',
      component: Apps,
      meta: { requiresAuth: true }
    },
    { 
      path: '/apps/:appName/:environment', 
      name: 'app-detail',
      component: AppDetail,
      meta: { requiresAuth: true }
    },
    { 
      path: '/clients', 
      name: 'clients',
      component: Clients,
      meta: { requiresAuth: true }
    },
    { 
      path: '/users', 
      name: 'users',
      component: Users,
      meta: { requiresAuth: true }
    },
    { 
      path: '/login', 
      name: 'login',
      component: Login
    }
  ]
})

// Navigation guard for authentication
router.beforeEach((to, from, next) => {
  const isAuthenticated = localStorage.getItem('authToken')
  
  if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
  } else if (to.name === 'login' && isAuthenticated) {
    next('/')
  } else {
    next()
  }
})

// Create and mount app
const app = createApp(App)
app.use(router)
app.mount('#app')
