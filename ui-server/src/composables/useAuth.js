import { ref, computed } from 'vue'

// Reactive state
const isLoggedIn = ref(false)
const userInfo = ref(null)
const authToken = ref('')

// Initialize from localStorage
const initAuth = () => {
  const token = localStorage.getItem('authToken')
  const user = localStorage.getItem('userInfo')
  
  if (token && user) {
    authToken.value = token
    userInfo.value = JSON.parse(user)
    isLoggedIn.value = true
  }
}

// Login function
const login = (token, user) => {
  authToken.value = token
  userInfo.value = user
  isLoggedIn.value = true
  
  localStorage.setItem('authToken', token)
  localStorage.setItem('userInfo', JSON.stringify(user))
}

// Logout function
const logout = () => {
  authToken.value = ''
  userInfo.value = null
  isLoggedIn.value = false
  
  localStorage.removeItem('authToken')
  localStorage.removeItem('userInfo')
}

// Computed properties
const userRole = computed(() => userInfo.value?.role || '')
const username = computed(() => userInfo.value?.username || '')
const userId = computed(() => userInfo.value?.id || null)

// Permission checking functions
const hasRole = (role) => {
  if (!userInfo.value) return false
  return userInfo.value.role === role
}

const hasAnyRole = (roles) => {
  if (!userInfo.value) return false
  return roles.includes(userInfo.value.role)
}

const canCreateApp = computed(() => hasAnyRole(['admin', 'editor']))
const canEditApp = computed(() => hasAnyRole(['admin', 'editor']))
const canDeleteApp = computed(() => hasRole('admin'))
const canCreateConfig = computed(() => hasAnyRole(['admin', 'editor']))
const canEditConfig = computed(() => hasAnyRole(['admin', 'editor']))
const canDeleteConfig = computed(() => hasRole('admin'))
const canManageUsers = computed(() => hasRole('admin'))
const canGenerateTokens = computed(() => hasAnyRole(['admin', 'editor']))
const canRemoveTokens = computed(() => hasAnyRole(['admin', 'editor']))
const canManageSchema = computed(() => hasAnyRole(['admin', 'editor']))
const canCreateRollout = computed(() => hasAnyRole(['admin', 'editor']))

// Initialize on import
initAuth()

export function useAuth() {
  return {
    // State
    isLoggedIn,
    userInfo,
    authToken,
    
    // Computed
    userRole,
    username,
    userId,
    
    // Permission checks
    hasRole,
    hasAnyRole,
    canCreateApp,
    canEditApp,
    canDeleteApp,
    canCreateConfig,
    canEditConfig,
    canDeleteConfig,
    canManageUsers,
    canGenerateTokens,
    canRemoveTokens,
    canManageSchema,
    canCreateRollout,
    
    // Actions
    login,
    logout,
    initAuth
  }
}
