<template>
  <div class="dashboard">
    <div class="dashboard-grid">
      <div class="card">
        <h3>Applications</h3>
        <p>Manage your applications and configurations</p>
        <router-link to="/apps" class="card-btn">Manage Apps</router-link>
      </div>
      
      <div class="card">
        <h3>Connected Clients</h3>
        <p>Monitor active client connections</p>
        <router-link to="/clients" class="card-btn">View Clients</router-link>
      </div>
      
      <div class="card">
        <h3>Users</h3>
        <p>Manage user accounts and permissions</p>
        <router-link to="/users" class="card-btn">Manage Users</router-link>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'Dashboard'
}
</script>

<style scoped>
.dashboard {
  padding: 2rem;
}
.dashboard h2 {
  color: #2c3e50;
  margin-bottom: 2rem;
}

.dashboard-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 2rem;
}

.card {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0,0,0,0.1);
  text-align: center;
  transition: transform 0.2s, box-shadow 0.2s;
}

.card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 20px rgba(0,0,0,0.15);
}

.card h3 {
  margin-bottom: 1rem;
  color: #2c3e50;
}

.card p {
  color: #7f8c8d;
  margin-bottom: 1.5rem;
}

.card-btn {
  display: inline-block;
  background: #3498db;
  color: white;
  text-decoration: none;
  padding: 0.75rem 1.5rem;
  border-radius: 4px;
  transition: background-color 0.2s;
}

.card-btn:hover {
  background: #2980b9;
}
</style>
