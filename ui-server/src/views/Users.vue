<template>
  <div class="users-container">    
    <div class="actions-bar">
      <button 
        v-if="canManageUsers" 
        @click="showCreateUserForm = true" 
        class="primary"
      >
        Create New User
      </button>
    </div>

    <!-- Create User Form -->
    <div v-if="showCreateUserForm" class="form-container">
      <h3>Create New User</h3>
      <form @submit.prevent="createUser">
        <div class="form-group">
          <input 
            v-model="newUser.username" 
            type="text" 
            placeholder="Username" 
            required
          >
        </div>
        <div class="form-group">
          <input 
            v-model="newUser.password" 
            type="password" 
            placeholder="Password" 
            required
          >
        </div>
        <div class="form-group">
          <select v-model="newUser.role" required>
            <option value="viewer">Viewer</option>
            <option value="editor">Editor</option>
            <option value="admin">Admin</option>
          </select>
        </div>
        <div class="form-actions">
          <button type="submit" :disabled="createUserLoading">
            <span v-if="!createUserLoading">Create User</span>
            <span v-else>Creating...</span>
          </button>
          <button type="button" @click="showCreateUserForm = false" class="secondary">
            Cancel
          </button>
        </div>
      </form>
    </div>

    <!-- Users List -->
    <div v-if="users.length > 0" class="table-container">
      <table class="users-table">
        <thead>
          <tr>
            <th>Username</th>
            <th>Role</th>
            <th>Created</th>
            <th class="actions-header">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id" 
              :class="['table-row', { 'current-user-row': isCurrentUser(user.id) }]">
            <td class="username">
              {{ user.username }}
              <span v-if="isCurrentUser(user.id)" class="current-user-badge">(You)</span>
            </td>
            <td class="role">{{ user.role }}</td>
            <td class="created-date">{{ formatDate(user.created_at) }}</td>
            <td class="actions">
              <button 
                v-if="canManageUsers" 
                @click="changePassword(user.id)" 
                class="secondary"
              >
                Change Password
              </button>
              <button 
                v-if="canManageUsers && !isCurrentUser(user.id)"
                @click="removeUser(user.id, user.username)" 
                class="danger"
                :disabled="isCurrentUser(user.id)"
                :title="isCurrentUser(user.id) ? 'You cannot remove your own account' : ''"
              >
                Remove
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    
    <div v-else-if="!usersLoading" class="empty-state">
      <p v-if="canManageUsers">No users found. Create your first user to get started.</p>
      <p v-else>No users found.</p>
    </div>
    
    <div v-if="usersLoading" class="loading">
      Loading users...
    </div>
  </div>
</template>

<script>
import { reactive, ref, onMounted } from 'vue'
import { useAuth } from '../composables/useAuth.js'

export default {
  name: 'Users',
  setup() {
    const { canManageUsers } = useAuth()
    const users = ref([])
    const usersLoading = ref(false)
    const createUserLoading = ref(false)
    const showCreateUserForm = ref(false)
    
    const newUser = reactive({
      username: '',
      password: '',
      role: 'viewer'
    })
    
    const loadUsers = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      usersLoading.value = true
      try {
        const response = await fetch('/api/v1/users', {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          users.value = await response.json()
        } else {
          console.error('Failed to fetch users')
        }
      } catch (error) {
        console.error('Error fetching users:', error)
      } finally {
        usersLoading.value = false
      }
    }

    const createUser = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      createUserLoading.value = true
      try {
        const response = await fetch('/api/v1/users', {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(newUser),
        })

        if (response.ok) {
          // Clear form and hide
          newUser.username = ''
          newUser.password = ''
          newUser.role = 'viewer'
          showCreateUserForm.value = false
          
          // Refresh users list
          loadUsers()
          
          alert('User created successfully!')
        } else {
          alert('Failed to create user')
        }
      } catch (error) {
        console.error('Error creating user:', error)
        alert('Failed to create user')
      } finally {
        createUserLoading.value = false
      }
    }

    const changePassword = async (userId) => {
      const newPassword = prompt('Enter new password:')
      if (!newPassword) return
      
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      try {
        const response = await fetch(`/api/v1/users/${userId}/password`, {
          method: 'PUT',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({ password: newPassword }),
        })

        if (response.ok) {
          alert('Password changed successfully!')
        } else {
          alert('Failed to change password')
        }
      } catch (error) {
        console.error('Error changing password:', error)
        alert('Failed to change password')
      }
    }

    const removeUser = async (userId, username) => {
      // Get current user info from JWT token
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      try {
        // Decode JWT to get current user ID
        const payload = JSON.parse(atob(token.split('.')[1]))
        const currentUserId = payload.user_id
        
        // Prevent user from removing themselves
        if (currentUserId === userId) {
          alert('You cannot remove your own account')
          return
        }
        
        // Confirm deletion
        if (!confirm(`Are you sure you want to remove user "${username}"? This action cannot be undone.`)) {
          return
        }
        
        const response = await fetch(`/api/v1/users/${userId}`, {
          method: 'DELETE',
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          // Refresh users list
          loadUsers()
          alert(`User "${username}" removed successfully!`)
        } else {
          const errorData = await response.json()
          alert(`Failed to remove user: ${errorData.error || 'Unknown error'}`)
        }
      } catch (error) {
        console.error('Error removing user:', error)
        alert('Failed to remove user')
      }
    }

    const formatDate = (dateString) => {
      if (!dateString) return 'Unknown'
      const date = new Date(dateString)
      
      // Format: yyyy-mm-dd HH:mm:ss.sss
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      const hours = String(date.getHours()).padStart(2, '0')
      const minutes = String(date.getMinutes()).padStart(2, '0')
      const seconds = String(date.getSeconds()).padStart(2, '0')
      const milliseconds = String(date.getMilliseconds()).padStart(3, '0')
      
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}.${milliseconds}`
    }

    const isCurrentUser = (userId) => {
      const token = localStorage.getItem('authToken')
      if (!token) return false
      
      try {
        const payload = JSON.parse(atob(token.split('.')[1]))
        return payload.user_id === userId
      } catch (error) {
        return false
      }
    }
    
    onMounted(() => {
      loadUsers()
    })
    
    return {
      users,
      usersLoading,
      createUserLoading,
      showCreateUserForm,
      newUser,
      loadUsers,
      createUser,
      changePassword,
      removeUser,
      formatDate,
      isCurrentUser,
      canManageUsers
    }
  }
}
</script>

<style scoped>
.users-container {
  padding: 0 2rem;
}

.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  padding-bottom: 1rem;
  border-bottom: 2px solid #ecf0f1;
}

.view-header h2 {
  color: #2c3e50;
}

.back-btn {
  color: #3498db;
  text-decoration: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  transition: background-color 0.2s;
}

.back-btn:hover {
  background: rgba(52, 152, 219, 0.1);
}

.actions-bar {
  margin-bottom: 2rem;
  display: flex;
  gap: 1rem;
  align-items: center;
}

.form-container {
  max-width: 500px;
  margin: 2rem auto;
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0,0,0,0.1);
}

.form-container h3 {
  margin-bottom: 1rem;
  text-align: center;
  color: #2c3e50;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group input,
.form-group select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
}

.form-group input:focus,
.form-group select:focus {
  outline: none;
  border-color: #3498db;
  box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.25);
}

.form-actions {
  display: flex;
  gap: 1rem;
  margin-top: 1rem;
}

.form-actions button {
  flex: 1;
  padding: 0.75rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 1rem;
}

.form-actions button.primary {
  background: #27ae60;
  color: white;
}

.form-actions button.primary:hover:not(:disabled) {
  background: #229954;
}

.form-actions button.secondary {
  background: #95a5a6;
  color: white;
}

.form-actions button.secondary:hover {
  background: #7f8c8d;
}

.form-actions button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Users Table Styles */
.table-container {
  margin-top: 2rem;
  overflow-x: auto;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.users-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.users-table th {
  background: #f8f9fa;
  color: #2c3e50;
  font-weight: 600;
  text-align: left;
  padding: 0.75rem;
  border-bottom: 2px solid #e9ecef;
  font-size: 0.9rem;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.users-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #e9ecef;
  vertical-align: middle;
}

.users-table .table-row {
  transition: background-color 0.2s ease;
}

.users-table .table-row:hover {
  background: #f8f9fa;
}

.users-table .table-row:last-child td {
  border-bottom: none;
}

/* Column specific styles */
.users-table .username {
  font-weight: 600;
  color: #2c3e50;
}

.users-table .role {
  color: #7f8c8d;
  font-size: 0.9rem;
  text-transform: capitalize;
}

.users-table .created-date {
  color: #7f8c8d;
  font-size: 0.9rem;
}

.users-table .actions-header {
  text-align: right;
}

.users-table .actions {
  text-align: right;
}

.users-table .actions button {
  min-width: 120px;
  height: 32px;
  font-size: 0.875rem;
  font-weight: 500;
  margin: 0 0.25rem;
}

.users-table .actions button:first-child {
  margin-left: 0;
}

.users-table .actions button:last-child {
  margin-right: 0;
}

/* Current user styling */
.users-table .current-user-row {
  background: #e8f4fd;
  border-left: 4px solid #3498db;
}

.users-table .current-user-row:hover {
  background: #d1ecf1;
}

.current-user-badge {
  background: #3498db;
  color: white;
  padding: 0.2rem 0.5rem;
  border-radius: 12px;
  font-size: 0.75rem;
  margin-left: 0.5rem;
  font-weight: 500;
}

/* Disabled button styling */
.users-table .actions button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  background: #95a5a6;
}

.users-table .actions button:disabled:hover {
  background: #95a5a6;
}

.empty-state {
  text-align: center;
  padding: 3rem;
  color: #7f8c8d;
  background: white;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.loading {
  text-align: center;
  padding: 2rem;
  color: #7f8c8d;
  background: white;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

button.primary {
  background: #27ae60;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

button.primary:hover {
  background: #229954;
}

button.danger {
  background: #e74c3c;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

button.danger:hover {
  background: #c0392b;
}

@media (max-width: 768px) {
  .table-container {
    margin: 1rem -1rem;
    border-radius: 0;
  }
  
  .users-table th,
  .users-table td {
    padding: 0.5rem 0.5rem;
    font-size: 0.85rem;
  }
  
  .users-table th {
    font-size: 0.8rem;
  }
  
  .users-table .actions button {
    min-width: 100px;
    height: 28px;
    font-size: 0.8rem;
  }
}
</style>
