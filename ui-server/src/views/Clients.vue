<template>
  <div class="clients-container">
    <div v-if="clients.length > 0" class="table-container">
      <table class="clients-table">
        <thead>
          <tr>
            <th>Application</th>
            <th>Version</th>
            <th>Last Seen</th>
            <th>Token</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="client in clients" :key="client.id" class="table-row">
            <td class="app-name">{{ client.app.name }}</td>
            <td class="version">{{ client.version || 'Unknown' }}</td>
            <td class="last-seen">{{ formatDate(client.last_seen) }}</td>
            <td class="token">{{ client.token.substring(0, 8) }}...</td>
          </tr>
        </tbody>
      </table>
    </div>
    
    <div v-else-if="!clientsLoading" class="empty-state">
      <p>No connected clients found.</p>
    </div>
    
    <div v-if="clientsLoading" class="loading">
      Loading clients...
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'

export default {
  name: 'Clients',
  setup() {
    const clients = ref([])
    const clientsLoading = ref(false)
    
    const loadClients = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      clientsLoading.value = true
      try {
        const response = await fetch('/api/v1/clients', {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          clients.value = await response.json()
        } else {
          console.error('Failed to fetch clients')
        }
      } catch (error) {
        console.error('Error fetching clients:', error)
      } finally {
        clientsLoading.value = false
      }
    }
    
    const formatDate = (dateString) => {
      if (!dateString) return 'Unknown'
      const date = new Date(dateString)
      
      // Format: yyyy-mm-dd hh:mm:ss.sss
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      const hours = String(date.getHours()).padStart(2, '0')
      const minutes = String(date.getMinutes()).padStart(2, '0')
      const seconds = String(date.getSeconds()).padStart(2, '0')
      const milliseconds = String(date.getMilliseconds()).padStart(3, '0')
      
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}.${milliseconds}`
    }
    
    onMounted(() => {
      loadClients()
    })
    
    return {
      clients,
      clientsLoading,
      loadClients,
      formatDate
    }
  }
}
</script>

<style scoped>
.clients-container {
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
  margin-bottom: 1rem;
  display: flex;
  gap: 1rem;
  align-items: center;
}

.table-container {
  overflow-x: auto;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

@media (max-width: 768px) {
  .table-container {
    margin: 1rem -1rem;
    border-radius: 0;
  }
  
  .clients-table th,
  .clients-table td {
    padding: 0.5rem 0.5rem;
    font-size: 0.85rem;
  }
  
  .clients-table th {
    font-size: 0.8rem;
  }
}

.clients-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.clients-table th {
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

.clients-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #e9ecef;
  vertical-align: middle;
}

.table-row {
  transition: background-color 0.2s ease;
}

.table-row:hover {
  background: #f8f9fa;
}

.table-row:last-child td {
  border-bottom: none;
}

.app-name {
  font-weight: 600;
  color: #2c3e50;
}

.version {
  color: #7f8c8d;
  font-family: monospace;
  background: #f1f3f4;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.85rem;
}

.last-seen {
  color: #7f8c8d;
  font-size: 0.9rem;
}

.token {
  text-align: left;
  font-family: monospace;
  color: #6c757d;
  background: #f8f9fa;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.85rem;
}

.actions {
  text-align: right;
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

button {
  background: #3498db;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s ease;
  font-size: 0.85rem;
  font-weight: 500;
}

button:hover {
  background: #2980b9;
  transform: translateY(-1px);
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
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
</style>
