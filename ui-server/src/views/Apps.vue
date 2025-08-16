<template>
  <div class="apps-container">
    
    <div class="actions-bar">
      <button 
        v-if="canCreateApp" 
        @click="showCreateAppForm = true" 
        class="primary"
      >
        Create New App
      </button>
    </div>

    <!-- Create App Form -->
    <div v-if="showCreateAppForm" class="form-container">
      <h3>Create New Application</h3>
      <form @submit.prevent="createApp">
        <div class="form-group">
          <input 
            v-model="newApp.name" 
            type="text" 
            placeholder="Application Name" 
            required
          >
        </div>
        <div class="form-group">
          <select 
            v-model="newApp.environment" 
            required
            class="form-select"
          >
            <option value="" disabled>Select Environment</option>
            <option 
              v-for="env in availableEnvironments" 
              :key="env" 
              :value="env"
            >
              {{ env }}
            </option>
          </select>
        </div>
        <div class="form-actions">
          <button type="submit" :disabled="createAppLoading">
            <span v-if="!createAppLoading">Create App</span>
            <span v-else>Creating...</span>
          </button>
          <button type="button" @click="showCreateAppForm = false" class="secondary">
            Cancel
          </button>
        </div>
      </form>
    </div>

    <!-- Apps List -->
    <div v-if="apps.length > 0" class="table-container">
      <table class="apps-table">
        <thead>
          <tr>
            <th>Application</th>
            <th>Environment</th>
            <th>Tokens</th>
            <th class="actions-header">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="app in apps" :key="app.id" class="table-row">
            <td class="app-name">{{ app.name }}</td>
            <td class="environment">{{ app.environment }}</td>
            <td class="token-count">{{ app.tokens ? app.tokens.length : 0 }}</td>
            <td class="actions">
              <router-link :to="`/apps/${app.name}/${app.environment}`" class="btn-link">View Details</router-link>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    
    <div v-else-if="!appsLoading" class="empty-state">
      <p v-if="canCreateApp">No applications found. Create your first application to get started.</p>
      <p v-else>No applications found.</p>
    </div>
    
    <div v-if="appsLoading" class="loading">
      Loading applications...
    </div>
  </div>
</template>

<script>
import { reactive, ref, onMounted } from 'vue'
import { useAuth } from '../composables/useAuth.js'

export default {
  name: 'Apps',
  setup() {
    const { canCreateApp } = useAuth()
    const apps = ref([])
    const appsLoading = ref(false)
    const createAppLoading = ref(false)
    const showCreateAppForm = ref(false)
    
    const newApp = reactive({
      name: '',
      environment: ''
    })
    
    const availableEnvironments = ref([])
    const environmentsLoading = ref(false)
    
    const loadEnvironments = async () => {
      environmentsLoading.value = true
      try {
        const response = await fetch('/api/v1/environments')
        
        if (response.ok) {
          const data = await response.json()
          availableEnvironments.value = data.environments
          // Set default environment to first available one
          if (data.environments.length > 0 && !newApp.environment) {
            newApp.environment = data.environments[0]
          }
        } else {
          console.error('Failed to fetch environments')
        }
      } catch (error) {
        console.error('Error fetching environments:', error)
      } finally {
        environmentsLoading.value = false
      }
    }
    
    const loadApps = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      appsLoading.value = true
      try {
        const response = await fetch('/api/v1/apps', {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          apps.value = await response.json()
        } else {
          console.error('Failed to fetch apps')
        }
      } catch (error) {
        console.error('Error fetching apps:', error)
      } finally {
        appsLoading.value = false
      }
    }
    
    const createApp = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      createAppLoading.value = true
      try {
        const response = await fetch('/api/v1/apps', {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(newApp),
        })

        if (response.ok) {
          // Clear form and hide
          newApp.name = ''
          newApp.environment = availableEnvironments.value.length > 0 ? availableEnvironments.value[0] : ''
          showCreateAppForm.value = false
          
          // Refresh apps list
          loadApps()
          
          alert('Application created successfully!')
        } else {
          alert('Failed to create application')
        }
      } catch (error) {
        console.error('Error creating app:', error)
        alert('Failed to create application')
      } finally {
        createAppLoading.value = false
      }
    }
    
    const generateToken = async (appName) => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      try {
        const response = await fetch(`/api/v1/apps/${appName}/tokens`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          const tokenData = await response.json()
          alert(`New token generated: ${tokenData.token}`)
          loadApps() // Refresh the list
        } else {
          alert('Failed to generate token')
        }
      } catch (error) {
        console.error('Error generating token:', error)
        alert('Failed to generate token')
      }
    }
    
    onMounted(() => {
      loadEnvironments()
      loadApps()
    })
    
    return {
      apps,
      appsLoading,
      createAppLoading,
      showCreateAppForm,
      newApp,
      availableEnvironments,
      environmentsLoading,
      loadApps,
      loadEnvironments,
      createApp,
      generateToken,
      canCreateApp
    }
  }
}
</script>

<style scoped>
.apps-container {
  padding: 0 2rem;
}

.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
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
  margin-top: 0.5rem;
  margin-bottom: 1rem;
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
  box-sizing: border-box;
}

.form-container h3 {
  margin-bottom: 1rem;
  text-align: center;
  color: #2c3e50;
}

.form-group {
  margin-bottom: 1rem;
  width: 100%;
  box-sizing: border-box;
}

.form-group input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #3498db;
  box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.25);
}

.form-group select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  background: white;
  cursor: pointer;
  box-sizing: border-box;
}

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

.table-container {
  margin-top: 2rem;
  overflow-x: auto;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.apps-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.apps-table th {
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

.apps-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #e9ecef;
  vertical-align: middle;
}

.apps-table .table-row {
  transition: background-color 0.2s ease;
}

.apps-table .table-row:hover {
  background: #f8f9fa;
}

.apps-table .table-row:last-child td {
  border-bottom: none;
}

/* Column specific styles */
.apps-table .app-name {
  font-weight: 600;
  color: #2c3e50;
}

.apps-table .environment {
  color: #7f8c8d;
  font-size: 0.9rem;
}

.apps-table .token-count {
  color: #7f8c8d;
  font-size: 0.9rem;
  text-align: left;
}

.apps-table .actions-header {
  text-align: right;
}

.apps-table .actions {
  text-align: right;
}

.btn-link {
  display: inline-block;
  background: #3498db;
  color: white;
  text-decoration: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  transition: background-color 0.2s;
  font-size: 0.875rem;
  font-weight: 500;
}

.btn-link:hover {
  background: #2980b9;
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

button.secondary {
  background: #95a5a6;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

button.secondary:hover {
  background: #7f8c8d;
}
</style>

