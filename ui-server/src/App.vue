<template>
  <div id="app">
    <header>
      <div class="header-left">
        <nav v-if="isLoggedIn">
          <router-link to="/" class="nav-link">Dashboard</router-link>
          <router-link to="/apps" class="nav-link" :class="{ 'router-link-active': isAppsRoute }">Applications</router-link>
          <router-link to="/clients" class="nav-link">Clients</router-link>
          <router-link to="/users" class="nav-link">Users</router-link>
        </nav>
      </div>
      <div class="header-right" v-if="isLoggedIn">
        <span class="username">{{ currentUsername }}</span>
        <button @click="logout" class="logout-btn">Logout</button>
      </div>
      <nav v-else class="header-right">
        <router-link to="/login" class="nav-link">Login</router-link>
      </nav>
    </header>

    <main>
      <router-view />
    </main>
  </div>
</template>

<script>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuth } from './composables/useAuth.js'

export default {
  name: 'App',
  setup() {
    const router = useRouter()
    const { userInfo, logout: authLogout } = useAuth()
    
    const isLoggedIn = computed(() => {
      return !!localStorage.getItem('authToken')
    })
    
    const currentUsername = computed(() => {
      return userInfo.value?.username || 'User'
    })
    
    const isAppsRoute = computed(() => {
      return router.currentRoute.value.path.startsWith('/apps')
    })
    
    const logout = () => {
      authLogout()
      router.push('/login')
    }
    
    return {
      isLoggedIn,
      currentUsername,
      isAppsRoute,
      logout
    }
  }
}
</script>

<style scoped>
header {
  background: #2c3e50;
  color: white;
  padding: 1rem 2rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 2rem;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 1rem;
}

header h1 {
  font-size: 1.5rem;
  margin: 0;
}

nav {
  display: flex;
  gap: 1rem;
  align-items: center;
}

.nav-link {
  color: white;
  text-decoration: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  transition: background-color 0.2s;
}

.nav-link:hover {
  background: rgba(255, 255, 255, 0.1);
}

.nav-link.router-link-active {
  background: #3498db;
}

.username {
  color: #ecf0f1;
  font-weight: 500;
  padding: 0.5rem 1rem;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 4px;
}

.logout-btn {
  background: #e74c3c;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.logout-btn:hover {
  background: #c0392b;
}

main {
  padding: 1rem 0;
  width: 100%;
  margin: 0;
}
</style>
