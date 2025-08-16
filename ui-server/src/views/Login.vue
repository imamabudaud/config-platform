<template>
  <div class="login-container">
    <div class="form-container">
      <h2>Login</h2>
      <form @submit.prevent="login">
        <div class="form-group">
          <input 
            v-model="loginForm.username" 
            type="text" 
            placeholder="Username" 
            required
          >
        </div>
        <div class="form-group">
          <input 
            v-model="loginForm.password" 
            type="password" 
            placeholder="Password" 
            required
          >
        </div>
        <button type="submit" :disabled="loginLoading" class="login-btn">
          <span v-if="!loginLoading">Login</span>
          <span v-else>Logging in...</span>
        </button>
      </form>
      <div v-if="loginError" class="error-message">
        {{ loginError }}
      </div>
    </div>
  </div>
</template>

<script>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuth } from '../composables/useAuth.js'

export default {
  name: 'Login',
  setup() {
    const router = useRouter()
    const { login: authLogin } = useAuth()
    const loginLoading = ref(false)
    const loginError = ref('')
    
    const loginForm = reactive({
      username: '',
      password: ''
    })
    
    const login = async () => {
      loginLoading.value = true
      loginError.value = ''
      
      try {
        const response = await fetch('/api/v1/auth/login', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(loginForm),
        })

        if (response.ok) {
          const data = await response.json()
          
          // Use the auth composable to login
          authLogin(data.token, data.user)
          
          // Clear form
          loginForm.username = ''
          loginForm.password = ''
          
          // Redirect to dashboard
          router.push('/')
        } else {
          loginError.value = 'Invalid credentials. Please try again.'
        }
      } catch (error) {
        console.error('Login error:', error)
        loginError.value = 'Login failed. Please try again.'
      } finally {
        loginLoading.value = false
      }
    }
    
    return {
      loginForm,
      loginLoading,
      loginError,
      login
    }
  }
}
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 60vh;
}

.form-container {
  max-width: 400px;
  width: 100%;
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0,0,0,0.1);
}

.form-container h2 {
  margin-bottom: 1.5rem;
  text-align: center;
  color: #2c3e50;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
}

.form-group input:focus {
  outline: none;
  border-color: #3498db;
  box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.25);
}

.login-btn {
  width: 100%;
  padding: 0.75rem;
  background: #27ae60;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.2s;
}

.login-btn:hover:not(:disabled) {
  background: #229954;
}

.login-btn:disabled {
  background: #95a5a6;
  cursor: not-allowed;
}

.error-message {
  color: #e74c3c;
  text-align: center;
  margin-top: 1rem;
  padding: 0.5rem;
  background: #fdf2f2;
  border-radius: 4px;
  border: 1px solid #fecaca;
}
</style>
