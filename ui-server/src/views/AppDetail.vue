<template>
  <div class="app-detail-container">
    <div class="view-header">
      <h2>{{ appName }} <span class="app-env">{{ environment }}</span></h2>
      <router-link to="/apps" class="back-btn">← Back to Applications</router-link>
    </div>
    
    <div v-if="appDetailLoading" class="loading">
      Loading application details...
    </div>
    
    <div v-else>
      <!-- Tokens Section -->
      <div class="section">
        <div class="section-header">
          <h3>Application Tokens</h3>
          <button 
            v-if="canGenerateTokens" 
            @click="generateToken" 
            class="primary"
          >
            Generate New Token
          </button>
        </div>
        
        <div v-if="appTokens.length === 0" class="empty-state">
          <p>No tokens found for this application.</p>
        </div>
        
        <div v-else class="table-container">
          <table class="tokens-table">
            <thead>
              <tr>
                <th>Token</th>
                <th>Created</th>
                <th>Last Used</th>
                <th class="actions-header">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="token in appTokens" :key="token.id" class="table-row">
                <td class="token-value">{{ token.token.substring(0, 16) }}...</td>
                <td class="created-date">{{ formatDate(token.created_at) }}</td>
                <td class="last-used">{{ formatDate(token.last_used) || 'Never' }}</td>
                <td class="actions">
                  <button @click="copyToken(token.token)" class="secondary">Copy</button>
                  <button 
                    v-if="canRemoveTokens" 
                    @click="removeToken(token.token)" 
                    class="danger"
                  >
                    Remove
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      
      <!-- Schema Section -->
      <div class="section">
        <div class="section-header">
          <h3>Configuration Schema</h3>
          <button 
            v-if="canManageSchema && !appSchema" 
            @click="showDefineSchemaForm = true" 
            class="primary"
          >
            Define Schema
          </button>
          <button 
            v-if="canManageSchema && appSchema" 
            @click="showDefineSchemaForm = true" 
            class="secondary"
          >
            Change Schema
          </button>
        </div>
        
        <div v-if="!appSchema && !showDefineSchemaForm" class="empty-state">
          <p>No schema defined for this application. Define a schema first to enable configuration management.</p>
        </div>
        
        <div v-else-if="appSchema && !showDefineSchemaForm" class="schema-display">
          <div class="schema-info">
            <h4>Current Schema</h4>
            <p>Defined: {{ formatDate(appSchema.created_at) }}</p>
            <p>Updated: {{ formatDate(appSchema.updated_at) }}</p>
          </div>
          <div class="syntax-preview">
            <div class="preview-label">JSON Schema</div>
            <pre class="code-highlight-preview"><code class="language-json">{{ formatConfigData(appSchema.schema) }}</code></pre>
          </div>
        </div>
        
        <!-- Define Schema Form -->
        <div v-if="showDefineSchemaForm" class="form-container">
          <form @submit.prevent="defineSchema">
            <div class="form-columns">
              <div class="form-column">
                <div class="label-with-button">
                  <label for="sampleConfig">Sample Configuration (Optional)</label>
                  <button type="button" class="utility-btn" @click="generateSchemaFromSample">Generate Schema</button>
                </div>
                <textarea 
                  id="sampleConfig"
                  v-model="defineSchemaForm.sampleConfig" 
                  class="code-textarea"
                  :placeholder="placeholderConfig"
                  rows="25"
                ></textarea>
                <div v-if="defineSchemaForm.sampleConfig" class="syntax-preview">
                  <div class="preview-label">Sample Config Preview</div>
                  <pre class="code-highlight-preview"><code class="language-json">{{ defineSchemaForm.sampleConfig }}</code></pre>
                </div>
              </div>
              
              <div class="form-column">
                <div class="label-with-button">
                  <label for="schemaData">JSON Schema</label>
                  <button type="button" class="utility-btn" @click="beautifySchema">Beautify</button>
                </div>
                <textarea 
                  id="schemaData"
                  v-model="defineSchemaForm.schema" 
                  class="code-textarea"
                  :placeholder="placeholderSchema"
                  rows="25"
                  required
                ></textarea>
                <div v-if="defineSchemaForm.schema" class="syntax-preview">
                  <div class="preview-label">Schema Preview</div>
                  <pre class="code-highlight-preview"><code class="language-json">{{ defineSchemaForm.schema }}</code></pre>
                </div>
              </div>
            </div>
            
            <div class="form-actions">
              <button type="submit" :disabled="createConfigLoading" class="primary">
                {{ createConfigLoading ? 'Defining Schema...' : 'Define Schema' }}
              </button>
              <button type="button" @click="showDefineSchemaForm = false" class="secondary">Cancel</button>
            </div>
          </form>
        </div>
      </div>
      
      <!-- Configurations Section -->
      <div class="section">
        <div class="section-header">
          <h3>Configurations</h3>
          <button 
            v-if="canCreateConfig && appSchema" 
            @click="openCreateConfigForm" 
            class="primary"
            :disabled="isPilotRolloutActive"
          >
            {{ isPilotRolloutActive ? 'Add New Config (Disabled)' : 'Add New Config' }}
          </button>
          <div v-else class="schema-required">
            <span>Schema must be defined before adding configurations</span>
          </div>
        </div>

        <!-- Pilot Rollout Warning -->
        <div v-if="isPilotRolloutActive" class="pilot-warning">
          <div class="warning-icon">⚠️</div>
          <div class="warning-content">
            <h4>Pilot Rollout in Progress</h4>
            <p>Cannot add new configurations while a pilot rollout is active. Please complete the current rollout first.</p>
            <div class="warning-actions">
              <span class="warning-note">Please promote the current pilot rollout to full rollout first</span>
            </div>
          </div>
        </div>
        
        <!-- Create Config Form -->
        <div v-if="showCreateConfigForm" class="form-container" :class="{ 'disabled': isPilotRolloutActive }">
          <form @submit.prevent="createConfig">
            <div class="form-single-column">
              <div class="label-with-button">
                <label for="configData">Configuration Data (JSON):</label>
                <button type="button" @click="beautifyConfig" class="utility-btn">Beautify</button>
              </div>
              <div class="schema-reminder">
                <p><strong>Note:</strong> Configuration will be validated against the defined schema.</p>
              </div>
              <textarea 
                id="configData" 
                v-model="createConfigForm.data" 
                @input="highlightConfigData"
                placeholder='{"key": "value", "feature": true}' 
                required
                rows="20"
                class="code-textarea"
                spellcheck="false"
                :disabled="isPilotRolloutActive"
              ></textarea>
              <div v-if="createConfigForm.data" class="syntax-preview">
                <div class="preview-label">Preview:</div>
                <pre class="code-highlight-preview"><code 
                  ref="configDataHighlight" 
                  class="language-json"
                >{{ createConfigForm.data }}</code></pre>
              </div>
            </div>
            <div class="form-actions">
              <button type="submit" :disabled="createConfigLoading || isPilotRolloutActive">
                <span v-if="!createConfigLoading && !isPilotRolloutActive">Create Config</span>
                <span v-else-if="createConfigLoading">Creating...</span>
                <span v-else>Create Config (Disabled)</span>
              </button>
              <button type="button" @click="showCreateConfigForm = false" class="secondary">
                Cancel
              </button>
            </div>
          </form>
        </div>
        
        <!-- Active Configuration Preview -->
        <div v-if="publishedVersion && appConfigs.length > 0" class="active-config-preview">
          <div class="active-config-header">
            <h4>Active Configuration (Version {{ publishedVersion }})</h4>
            <div v-if="currentRollout" class="rollout-actions">
              <div class="rollout-status">
                <div class="rollout-phase-indicator">
                  <span class="phase-badge" :class="getPhaseBadgeClass()">
                    {{ getPhaseDisplayName() }}
                  </span>
                  <span class="rollout-strategy-badge">
                    {{ currentRollout.strategy === 'pilot' ? 'Pilot Rollout' : 'Full Rollout' }}
                  </span>
                </div>
                <div class="rollout-progress">
                  <div class="progress-bar">
                    <div class="progress-fill" :class="getProgressFillClass()"></div>
                  </div>
                  <span class="progress-text">{{ getProgressText() }}</span>
                </div>
              </div>
              
              <!-- Promote Button for Pilot Rollouts -->
              <div v-if="currentRollout.strategy === 'pilot' && currentRollout.current_phase === 'pilot'" class="rollout-promote-section">
                <button @click="promoteToFull" class="primary promote-btn">
                  Go Full Rollout
                </button>
              </div>
            </div>
          </div>
          
          <!-- Rollout Details -->
          <div v-if="currentRollout" class="rollout-details">
            <div class="rollout-info-grid">
              <div class="info-item">
                <span class="info-label">Strategy:</span>
                <span class="info-value">{{ currentRollout.strategy === 'pilot' ? 'Pilot (2-Phase)' : 'Full (Immediate)' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">Current Phase:</span>
                <span class="info-value">{{ getPhaseDisplayName() }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">Started:</span>
                <span class="info-value">{{ formatDate(currentRollout.started_at) }}</span>
              </div>
              <div v-if="currentRollout.rules" class="info-item rules-item">
                <span class="info-label">Pilot Rules:</span>
                <span class="info-value rules-display">{{ formatRules(currentRollout.rules) }}</span>
              </div>
            </div>
          </div>
          
          <div class="syntax-preview">
            <pre class="code-highlight-preview"><code class="language-json">{{ formatConfigData(getPublishedConfigData()) }}</code></pre>
          </div>
        </div>

        <!-- No Active Rollout Summary -->
        <div v-if="!currentRollout && appConfigs.length > 0" class="no-rollout-summary">
          <div class="summary-header">
            <h4>📋 Configuration Status</h4>
            <span class="summary-subtitle">No active rollout</span>
          </div>
          <div class="summary-content">
            <p>This application has {{ appConfigs.length }} configuration version{{ appConfigs.length !== 1 ? 's' : '' }}, but none are currently deployed.</p>
            <p>To deploy a configuration, select a version and click "Publish" to start a rollout.</p>
          </div>
        </div>
        
        <div v-if="appConfigs.length === 0" class="empty-state">
          <p>No configurations found for this application.</p>
        </div>
        
        <div v-else class="table-container">
          <table class="configs-table">
            <thead>
              <tr>
                <th>Version</th>
                <th>Created</th>
                <th>Updated</th>
                <th class="actions-header">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="config in appConfigs" :key="config.id" 
                  :class="['table-row', { 'active-config-row': config.version === publishedVersion }]">
                <td class="version">{{ config.version }}</td>
                <td class="created-date">{{ formatDate(config.created_at) }}</td>
                <td class="updated-date">{{ formatDate(config.updated_at) }}</td>
                <td class="actions">
                  <button 
                    v-if="canCreateRollout" 
                    :class="getActionButtonClass(config.version)"
                    :disabled="isActionButtonDisabled(config.version)"
                    @click="handlePublishRollback(config.version)"
                  >
                    {{ getActionButtonText(config.version) }}
                  </button>
                  <button 
                    v-if="config.version !== appConfigs[0]?.version"
                    @click="openConfigModal(config)"
                    class="secondary"
                  >
                    View
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
  
  <!-- Config View Modal -->
  <div v-if="showConfigModal" class="modal-overlay" @click="closeConfigModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>Configuration Version {{ selectedConfigForModal?.version }}</h3>
        <button @click="closeConfigModal" class="modal-close">&times;</button>
      </div>
      <div class="modal-body">
        <div class="modal-meta">
          <p><strong>Created:</strong> {{ formatDate(selectedConfigForModal?.created_at) }}</p>
          <p><strong>Updated:</strong> {{ formatDate(selectedConfigForModal?.updated_at) }}</p>
        </div>
        <div class="modal-config-data">
          <h4>Configuration Data</h4>
          <div class="syntax-preview">
            <pre class="code-highlight-preview"><code class="language-json">{{ formatConfigData(selectedConfigForModal?.data) }}</code></pre>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- Rollout Strategy Modal -->
  <div v-if="showRolloutStrategyModal" class="modal-overlay" @click="closeRolloutStrategyModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>Select Rollout Strategy for Version {{ selectedConfigForRollout }}</h3>
        <button @click="closeRolloutStrategyModal" class="modal-close">&times;</button>
      </div>
      <div class="modal-body">
        <div class="rollout-strategy-options">
          <div class="strategy-option">
            <input type="radio" id="strategy-full" name="strategy" value="full" v-model="rolloutStrategy" />
            <label for="strategy-full">
              <strong>Full Rollout</strong>
              <p>Deploy this configuration to all clients immediately (100% rollout)</p>
            </label>
          </div>
          
          <div class="strategy-option">
            <input type="radio" id="strategy-pilot" name="strategy" value="pilot" v-model="rolloutStrategy" />
            <label for="strategy-pilot">
              <strong>Pilot Rollout</strong>
              <p>Deploy to specific clients first, then promote to full rollout later</p>
            </label>
          </div>
        </div>

        <div v-if="rolloutStrategy === 'pilot'" class="rules-config">
          <h4>Pilot Phase Rules</h4>
          <p class="rules-help">
            Define rules to match client metadata for the pilot phase. Only clients with matching metadata will receive this configuration initially.
            <br>Example: <code>{"region": "us-west", "environment": "production"}</code>
          </p>
          <textarea 
            v-model="rolloutRules" 
            placeholder='{"region": "us-west", "environment": "production"}'
            class="rules-textarea"
            rows="4"
          ></textarea>
        </div>

        <div class="modal-actions">
          <button @click="closeRolloutStrategyModal" class="secondary">Cancel</button>
          <button @click="confirmRollout" class="primary" :disabled="!canConfirmRollout">
            Start Rollout
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { reactive, ref, onMounted, onUnmounted, computed, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useAuth } from '../composables/useAuth.js'
import Prism from 'prismjs'
import 'prismjs/themes/prism-tomorrow.css'
import 'prismjs/components/prism-json'

export default {
  name: 'AppDetail',
  setup() {
    const route = useRoute()
    const { 
      canGenerateTokens, 
      canRemoveTokens, 
      canManageSchema, 
      canCreateConfig,
      canCreateRollout
    } = useAuth()
    const appName = computed(() => route.params.appName)
    const environment = computed(() => route.params.environment)
    
    const appDetailLoading = ref(false)
    const createConfigLoading = ref(false)
    const showCreateConfigForm = ref(false)
    const showDefineSchemaForm = ref(false)
    const showConfigModal = ref(false)
    const selectedConfigForModal = ref(null)
    const showRolloutStrategyModal = ref(false)
    const selectedConfigForRollout = ref(null)
    const rolloutStrategy = ref('full')
    const rolloutRules = ref('')

    const openCreateConfigForm = () => {
      // Pre-populate with latest config data if it exists
      if (appConfigs.value.length > 0) {
        const latestConfig = appConfigs.value[0] // First in list is latest
        createConfigForm.data = latestConfig.data
      } else {
        createConfigForm.data = ''
      }
      showCreateConfigForm.value = true
    }

    const openConfigModal = (config) => {
      selectedConfigForModal.value = config
      showConfigModal.value = true
    }

    const closeConfigModal = () => {
      showConfigModal.value = false
      selectedConfigForModal.value = null
    }

    const closeRolloutStrategyModal = () => {
      showRolloutStrategyModal.value = false
      selectedConfigForRollout.value = null
      rolloutStrategy.value = 'full'
      rolloutRules.value = ''
    }

    const handleEscapeKey = (event) => {
      if (event.key === 'Escape' && showConfigModal.value) {
        closeConfigModal()
      }
      if (event.key === 'Escape' && showRolloutStrategyModal.value) {
        closeRolloutStrategyModal()
      }
    }

    const canConfirmRollout = computed(() => {
      if (rolloutStrategy.value === 'rules') {
        try {
          JSON.parse(rolloutRules.value)
          return true
        } catch {
          return false
        }
      }
      return true
    })

    const confirmRollout = async () => {
      if (rolloutStrategy.value === 'pilot' && !canConfirmRollout.value) {
        alert('Please enter valid JSON rules')
        return
      }
      
      await startRollout(selectedConfigForRollout.value, rolloutStrategy.value, rolloutRules.value)
    }

    const promoteToFull = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return

      if (!confirm('Are you sure you want to promote this pilot rollout to full rollout? This will deploy the configuration to all clients.')) {
        return
      }

      try {
        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/rollout/promote`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
        })

        if (response.ok) {
          alert('Rollout promoted to full successfully!')
          await loadAppDetail() // Reload to get updated rollout status
        } else {
          const errorData = await response.json()
          alert(`Failed to promote rollout: ${errorData.error}`)
        }
      } catch (error) {
        console.error('Error promoting rollout:', error)
        alert('Failed to promote rollout')
      }
    }

    // Rollout UI helper methods
    const getPhaseDisplayName = () => {
      if (!currentRollout.value) return ''
      if (currentRollout.value.current_phase === 'pilot') return 'Pilot Phase'
      if (currentRollout.value.current_phase === 'full') return 'Full Phase'
      return currentRollout.value.current_phase
    }

    const getPhaseBadgeClass = () => {
      if (!currentRollout.value) return ''
      if (currentRollout.value.current_phase === 'pilot') return 'phase-pilot'
      if (currentRollout.value.current_phase === 'full') return 'phase-full'
      return ''
    }

    const getStatusBadgeClass = () => {
      if (!currentRollout.value) return ''
      const status = currentRollout.value.status
      if (status === 'active') return 'status-active'
      if (status === 'paused') return 'status-paused'
      if (status === 'completed') return 'status-completed'
      if (status === 'rolled_back') return 'status-rolled-back'
      return 'status-draft'
    }

    const getProgressFillClass = () => {
      if (!currentRollout.value) return ''
      if (currentRollout.value.current_phase === 'pilot') return 'progress-pilot'
      if (currentRollout.value.current_phase === 'full') return 'progress-full'
      return ''
    }

    const getProgressText = () => {
      if (!currentRollout.value) return ''
      if (currentRollout.value.current_phase === 'pilot') {
        return 'Pilot Phase - Limited Deployment'
      }
      if (currentRollout.value.current_phase === 'full') {
        return 'Full Phase - 100% Deployment'
      }
      return ''
    }

    const formatRules = (rules) => {
      try {
        const parsed = JSON.parse(rules)
        return JSON.stringify(parsed, null, 2)
      } catch {
        return rules
      }
    }

    // Check if pilot rollout is active
    const isPilotRolloutActive = computed(() => {
      return currentRollout.value && 
             currentRollout.value.strategy === 'pilot' && 
             currentRollout.value.current_phase === 'pilot' &&
             currentRollout.value.status === 'active'
    })
    const appTokens = ref([])
    const appConfigs = ref([])
    const appSchema = ref(null)
    const publishedVersion = ref(null)
    const currentRollout = ref(null)

    
    // Refs for syntax highlighting
    const configDataHighlight = ref(null)
    const configSchemaHighlight = ref(null)
    
    // Placeholder content for syntax highlighting
    const placeholderConfig = '{"key": "value", "feature": true}'
    const placeholderSchema = '{"type": "object", "properties": {...}}'
    
    const createConfigForm = reactive({
      data: ''
    })
    
    const defineSchemaForm = reactive({
      schema: '',
      sampleConfig: ''
    })
    
    const loadAppDetail = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      appDetailLoading.value = true
      try {
        // Load app tokens
        const tokensResponse = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/tokens`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })
        
        if (tokensResponse.ok) {
          appTokens.value = await tokensResponse.json()
        }
        
        // Load app configs (now returns array)
        const configsResponse = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/config`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })
        
        if (configsResponse.ok) {
          const configs = await configsResponse.json()
          appConfigs.value = configs // Already an array from new API
          highlightAllConfigs()
        } else if (configsResponse.status === 404) {
          appConfigs.value = [] // No configs exist yet
        }
        
        // Load rollout status to determine which version is published
        const rolloutResponse = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/rollout/status`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })
        
        if (rolloutResponse.ok) {
          const rollout = await rolloutResponse.json()
          currentRollout.value = rollout
          // Find the config version that matches the rollout config_id
          const publishedConfig = appConfigs.value.find(config => config.id === rollout.config_id)
          publishedVersion.value = publishedConfig ? publishedConfig.version : null
        } else {
          // No active rollout, no version is published
          currentRollout.value = null
          publishedVersion.value = null
        }
        
        // Load app schema
        const schemaResponse = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/schema`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })
        
        if (schemaResponse.ok) {
          appSchema.value = await schemaResponse.json()
        } else if (schemaResponse.status === 404) {
          appSchema.value = null // No schema defined yet
        }
      } catch (error) {
        console.error('Error loading app detail:', error)
      } finally {
        appDetailLoading.value = false
      }
    }
    
    const generateToken = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      try {
        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/tokens`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          const tokenData = await response.json()
          alert(`New token generated: ${tokenData.token}`)
          await loadAppDetail()
        } else {
          alert('Failed to generate token')
        }
      } catch (error) {
        console.error('Error generating token:', error)
        alert('Failed to generate token')
      }
    }
    
    const defineSchema = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      createConfigLoading.value = true
      try {
        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/schema`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
          },
          body: JSON.stringify({
            schema: defineSchemaForm.schema
          }),
        })

        if (response.ok) {
          showDefineSchemaForm.value = false
          defineSchemaForm.schema = ''
          defineSchemaForm.sampleConfig = ''
          
          await loadAppDetail()
          
          alert('Schema defined successfully!')
        } else {
          const errorData = await response.json()
          alert(`Failed to define schema: ${errorData.error}`)
        }
      } catch (error) {
        console.error('Error defining schema:', error)
        alert('Failed to define schema')
      } finally {
        createConfigLoading.value = false
      }
    }

    const createConfig = async () => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      createConfigLoading.value = true
      try {
        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/config`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            data: createConfigForm.data
          }),
        })

        if (response.ok) {
          // Clear form and hide
          createConfigForm.data = ''
          showCreateConfigForm.value = false
          
          // Refresh app detail
          await loadAppDetail()
          
          alert('Configuration created successfully!')
        } else {
          const errorData = await response.json()
          alert(`Failed to create configuration: ${errorData.error}`)
        }
      } catch (error) {
        console.error('Error creating config:', error)
        alert('Failed to create configuration')
      } finally {
        createConfigLoading.value = false
      }
    }
    
    const removeToken = async (tokenValue) => {
      const token = localStorage.getItem('authToken')
      if (!token) return
      
      if (!confirm('Are you sure you want to remove this token?')) return
      
      try {
        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/tokens/${tokenValue}`, {
          method: 'DELETE',
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        })

        if (response.ok) {
          await loadAppDetail()
          alert('Token removed successfully')
        } else {
          alert('Failed to remove token')
        }
      } catch (error) {
        console.error('Error removing token:', error)
        alert('Failed to remove token')
      }
    }
    
    const copyToken = (tokenValue) => {
      navigator.clipboard.writeText(tokenValue).then(() => {
        alert('Token copied to clipboard!')
      }).catch(() => {
        // Fallback for older browsers
        const textArea = document.createElement('textarea')
        textArea.value = tokenValue
        document.body.appendChild(textArea)
        textArea.select()
        document.execCommand('copy')
        document.body.removeChild(textArea)
        alert('Token copied to clipboard!')
      })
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
    
    const formatConfigData = (configData) => {
      if (!configData) return 'No configuration data'
      try {
        const parsed = JSON.parse(configData)
        return JSON.stringify(parsed, null, 2)
      } catch (error) {
        return configData // Return raw data if JSON parsing fails
      }
    }

    const getConfigSummary = (configData) => {
      if (!configData) return 'No configuration data'
      try {
        const parsed = JSON.parse(configData)
        const keys = Object.keys(parsed)
        if (keys.length === 0) return 'Empty configuration'
        if (keys.length <= 3) {
          return keys.join(', ')
        }
        return `${keys.slice(0, 3).join(', ')}... (${keys.length} total keys)`
      } catch (error) {
        return 'Invalid JSON data'
      }
    }

    const getPublishedConfigData = () => {
      if (!publishedVersion.value) return ''
      const publishedConfig = appConfigs.value.find(config => config.version === publishedVersion.value)
      return publishedConfig ? publishedConfig.data : ''
    }

    const getActionButtonText = (configVersion) => {
      if (publishedVersion.value === null) {
        return 'Publish'
      }
      if (configVersion === publishedVersion.value) {
        return 'Published'
      }
      if (configVersion < publishedVersion.value) {
        return 'Rollback'
      }
      return 'Publish'
    }

    const getActionButtonClass = (configVersion) => {
      if (publishedVersion.value === null) {
        return 'primary'
      }
      if (configVersion === publishedVersion.value) {
        return 'published'
      }
      if (configVersion < publishedVersion.value) {
        return 'warning'
      }
      return 'primary'
    }

    const isActionButtonDisabled = (configVersion) => {
      return configVersion === publishedVersion.value
    }

    const handlePublishRollback = async (configVersion) => {
      const token = localStorage.getItem('authToken')
      if (!token) return

      const action = configVersion < publishedVersion.value ? 'Rollback' : 'Publish'
      
      if (action === 'Rollback') {
        // For rollback, use full strategy (100% rollout)
        await startRollout(configVersion, 'full', '')
      } else {
        // For publish, show strategy selection modal
        showRolloutStrategyModal.value = true
        selectedConfigForRollout.value = configVersion
      }
    }

    const startRollout = async (configVersion, strategy, rules) => {
      const token = localStorage.getItem('authToken')
      if (!token) return

      try {
        // Find the config with the matching version to get its ID
        const config = appConfigs.value.find(c => c.version === configVersion)
        if (!config) {
          alert('Config not found')
          return
        }

        const response = await fetch(`/api/v1/apps/${appName.value}/${environment.value}/rollout`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            config_id: config.id,
            strategy: strategy,
            rules: rules
          }),
        })

        if (response.ok) {
          publishedVersion.value = configVersion
          showRolloutStrategyModal.value = false
          alert(`Successfully published version ${configVersion}!`)
          
          // Refresh the app detail to show updated rollout status
          await loadAppDetail()
        } else {
          const errorData = await response.json()
          alert(`Failed to publish: ${errorData.error}`)
        }
      } catch (error) {
        console.error('Error publishing:', error)
        alert('Failed to publish')
      }
    }
    

    
    const beautifyConfig = async () => {
      try {
        const parsed = JSON.parse(createConfigForm.data)
        createConfigForm.data = JSON.stringify(parsed, null, 2)
        await highlightConfigData()
      } catch (error) {
        alert('Invalid JSON format. Please check your configuration data.')
      }
    }
    
    const generateSchemaFromSample = async () => {
      try {
        if (!defineSchemaForm.sampleConfig.trim()) {
          alert('Please enter sample configuration first.')
          return
        }
        const parsed = JSON.parse(defineSchemaForm.sampleConfig)
        const schema = generateJsonSchema(parsed)
        defineSchemaForm.schema = JSON.stringify(schema, null, 2)
      } catch (error) {
        alert('Invalid JSON format. Please check your sample configuration.')
      }
    }

    const beautifySchema = async () => {
      try {
        const parsed = JSON.parse(defineSchemaForm.schema)
        defineSchemaForm.schema = JSON.stringify(parsed, null, 2)
      } catch (error) {
        alert('Invalid JSON format. Please check your schema.')
      }
    }

    const generateSchema = async () => {
      try {
        if (!createConfigForm.data.trim()) {
          alert('Please enter configuration data first.')
          return
        }
        
        const parsed = JSON.parse(createConfigForm.data)
        const schema = generateJsonSchema(parsed)
        createConfigForm.schema = JSON.stringify(schema, null, 2)
        await highlightConfigSchema()
      } catch (error) {
        alert('Invalid JSON format. Please check your configuration data.')
      }
    }
    
    const generateJsonSchema = (obj) => {
      if (obj === null) return { type: 'null' }
      if (Array.isArray(obj)) {
        const schema = { type: 'array' }
        if (obj.length > 0) {
          schema.items = generateJsonSchema(obj[0])
        }
        return schema
      }
      
      const type = typeof obj
      
      if (type === 'object') {
        const schema = {
          type: 'object',
          properties: {}
        }
        
        for (const [key, value] of Object.entries(obj)) {
          schema.properties[key] = generateJsonSchema(value)
        }
        
        schema.required = Object.keys(obj)
        return schema
      }
      
      if (type === 'string') return { type: 'string' }
      if (type === 'number') return { type: Number.isInteger(obj) ? 'integer' : 'number' }
      if (type === 'boolean') return { type: 'boolean' }
      
      return { type: 'string' }
    }
    
    const highlightConfigData = async () => {
      await nextTick()
      if (configDataHighlight.value) {
        Prism.highlightElement(configDataHighlight.value)
      }
    }
    
    const highlightConfigSchema = async () => {
      await nextTick()
      if (configSchemaHighlight.value) {
        Prism.highlightElement(configSchemaHighlight.value)
      }
    }
    

    
    const highlightAllConfigs = () => {
      nextTick(() => {
        document.querySelectorAll('.config-preview .language-json').forEach((element) => {
          Prism.highlightElement(element)
        })
      })
    }

    onMounted(() => {
      loadAppDetail().then(() => {
        highlightAllConfigs()
      })
      
      // Add escape key listener
      document.addEventListener('keydown', handleEscapeKey)
    })

    onUnmounted(() => {
      // Remove escape key listener
      document.removeEventListener('keydown', handleEscapeKey)
    })
    
    return {
      appName,
      environment,
      appDetailLoading,
      createConfigLoading,
      showCreateConfigForm,
      showDefineSchemaForm,
      showConfigModal,
      selectedConfigForModal,
      showRolloutStrategyModal,
      selectedConfigForRollout,
      rolloutStrategy,
      rolloutRules,
      currentRollout,
      appTokens,
      appConfigs,
      appSchema,
      publishedVersion,
      createConfigForm,
      defineSchemaForm,
      loadAppDetail,
      generateToken,
      defineSchema,
      createConfig,
      removeToken,
      copyToken,
      formatDate,
      formatConfigData,
      getConfigSummary,
      getPublishedConfigData,
      getActionButtonText,
      getActionButtonClass,
      isActionButtonDisabled,
      canConfirmRollout,
      confirmRollout,
      promoteToFull,
      getPhaseDisplayName,
      getPhaseBadgeClass,
      getStatusBadgeClass,
      getProgressFillClass,
      getProgressText,
      formatRules,
      isPilotRolloutActive,
      handlePublishRollback,
      startRollout,
      openCreateConfigForm,
      openConfigModal,
      closeConfigModal,
      closeRolloutStrategyModal,
      beautifyConfig,
      beautifySchema,
      generateSchema,
      generateSchemaFromSample,
      configDataHighlight,
      configSchemaHighlight,
      placeholderConfig,
      placeholderSchema,
      highlightConfigData,
      highlightConfigSchema,
      highlightAllConfigs,
      // Permission functions
      canGenerateTokens,
      canRemoveTokens,
      canManageSchema,
      canCreateConfig,
      canCreateRollout
    }
  }
}
</script>

<style scoped>
.app-detail-container {
  padding: 0 2rem;
}

.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  border-bottom: 2px solid #ecf0f1;
}

.view-header h2 {
  color: #2c3e50;
}

.app-env {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 1rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;

  background: #fef3c7;
  color: #92400e;
  border: 1px solid #f59e0b;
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

.section {
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #eee;
}

.section-header h3 {
  margin: 0;
  color: #333;
}

.form-container {
  margin: 2rem 0;
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0,0,0,0.1);
}

.form-container h4 {
  margin-bottom: 1rem;
  text-align: center;
  color: #2c3e50;
}

.form-columns {
  display: flex;
  gap: 2rem;
  margin-bottom: 1rem;
}

.form-column {
  flex: 1;
}

.code-textarea {
  width: 100%;
  padding: 0.15rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Courier New', monospace;
  font-size: 0.875rem;
  line-height: 1.5;
  resize: vertical;
  background: #2d3748;
  color: #e2e8f0;
  box-sizing: border-box;
}

.code-textarea:focus {
  outline: none;
  border-color: #3498db;
  box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.25);
}

.code-textarea::placeholder {
  color: #718096;
}

.syntax-preview {
  border: 1px solid #e2e8f0;
  background: #f8f9fa;
}

.preview-label {
  padding: 0.5rem 0.75rem;
  background: #e2e8f0;
  font-size: 0.875rem;
  font-weight: 500;
  color: #4a5568;
  border-bottom: 1px solid #e2e8f0;
}

.code-highlight-preview {
  margin: 0;
  padding: 0.75rem;
  background: #2d3748 !important;
  border-radius: 0 0 4px 4px;
  overflow: auto;
  max-height: 200px;
}

.code-highlight-preview code {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Courier New', monospace;
  font-size: 0.875rem;
  line-height: 1.5;
  white-space: pre;
  background: transparent !important;
}

.form-column textarea {
  width: 100%;
}

.form-group {
  margin-bottom: 1rem;
}

.label-with-button {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.form-group label {
  display: block;
  font-weight: 500;
  color: #333;
  margin: 0;
}

.utility-btn {
  background: #3498db;
  color: white;
  border: none;
  padding: 0.4rem 0.8rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.875rem;
  transition: background-color 0.2s;
}

.utility-btn:hover {
  background: #2980b9;
}

.form-group textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 0.875rem;
  resize: vertical;
}

.form-group textarea:focus {
  outline: none;
  border-color: #3498db;
  box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.25);
}

.form-actions {
  display: flex;
  gap: 1rem;
  margin-top: 1rem;
  justify-content: flex-start;
}

.form-actions button {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 1rem;
  min-width: 120px;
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

.list-container {
  margin-top: 1rem;
}

.table-container {
  margin-top: 1rem;
  overflow-x: auto;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.tokens-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.tokens-table th {
  background: #f8f9fa;
  color: #2c3e50;
  font-weight: 600;
  text-align: left;
  padding: 1rem;
  border-bottom: 2px solid #e9ecef;
  font-size: 0.9rem;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.tokens-table td {
  padding: 1rem;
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

.token-value {
  font-family: monospace;
  color: #6c757d;
  background: #f8f9fa;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.85rem;
}

.created-date,
.last-used {
  color: #7f8c8d;
  font-size: 0.9rem;
}

.actions {
  text-align: right;
}

.actions button {
  margin: 0 0.25rem;
}

.actions button:first-child {
  margin-left: 0;
}

.actions button:last-child {
  margin-right: 0;
}

/* Active Configuration Preview */
.active-config-preview {
  background: white;
  padding: 1.5rem;
  margin-bottom: 2rem;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
  border-left: 4px solid #27ae60;
}

.active-config-preview h4 {
  margin: 0 0 1rem 0;
  color: #2c3e50;
  font-size: 1.1rem;
}

.active-config-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
}

.active-config-header h4 {
  margin: 0;
}

.rollout-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
}

/* Rollout Status Display */
.rollout-status {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 1rem;
}

.rollout-phase-indicator {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.phase-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.phase-badge.phase-pilot {
  background: #fef3c7;
  color: #92400e;
  border: 1px solid #f59e0b;
}

.phase-badge.phase-full {
  background: #d1fae5;
  color: #065f46;
  border: 1px solid #10b981;
}

.rollout-strategy-badge {
  padding: 0.25rem 0.5rem;
  background: #e0e7ff;
  color: #3730a3;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 500;
}

.rollout-progress {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
  min-width: 200px;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: #e2e8f0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  transition: width 0.3s ease;
}

.progress-fill.progress-pilot {
  width: 50%;
  background: linear-gradient(90deg, #f59e0b, #fbbf24);
}

.progress-fill.progress-full {
  width: 100%;
  background: linear-gradient(90deg, #10b981, #34d399);
}

.progress-text {
  font-size: 0.75rem;
  color: #64748b;
  font-weight: 500;
}

.rollout-actions-buttons {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
}

.promote-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  color: white;
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  font-weight: 600;
  transition: all 0.2s ease;
}

.promote-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.3);
}

/* Rollout Details */
.rollout-details {
  margin: 1.5rem 0;
  padding: 1.5rem;
  background: white;
  border-radius: 8px;
  border: 1px solid #e2e8f0;
}

.rollout-info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.info-label {
  font-size: 0.5rem;
  color: #64748b;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.info-value {
  font-size: 0.75rem;
  color: #1e293b;
  font-weight: 500;
}

.rules-item {
  grid-column: 1 / -1;
}

.rules-display {
  font-family: monospace;
  background: #f8f9fa;
  padding: 0.75rem;
  border-radius: 4px;
  border: 1px solid #e2e8f0;
  white-space: pre-wrap;
  font-size: 0.875rem;
  color: #374151;
}

/* Rollout Promote Section */
.rollout-promote-section {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.5rem;
  margin-top: 1rem;
}

/* Pilot Warning */
.pilot-warning {
  margin: 0.5rem 0;
  padding: 0.5rem;
  background: linear-gradient(135deg, #fef3c7 0%, #fde68a 100%);
  border: 1px solid #f59e0b;
  border-radius: 8px;
  display: flex;
  gap: 1rem;
  align-items: flex-start;
  font-size: 0.75rem;
}

.warning-icon {
  font-size: 1rem;
  flex-shrink: 0;
}

.warning-content {
  flex: 1;
}

.warning-content h4 {
  margin: 0 0 0.5rem 0;
  color: #92400e;
}

.warning-content p {
  margin: 0 0 1rem 0;
  color: #92400e;
  line-height: 1.6;
  font-size: 0.75rem;
}

.warning-actions {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}

.warning-note {
  font-size: 0.75rem;
  color: #92400e;
  font-style: italic;
}

/* Disabled Form State */
.form-container.disabled {
  opacity: 0.6;
  pointer-events: none;
}

.form-container.disabled textarea,
.form-container.disabled button {
  cursor: not-allowed;
}

/* No Rollout Summary */
.no-rollout-summary {
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: linear-gradient(135deg, #f8fafc 0%, #e2e8f0 100%);
  border-radius: 8px;
  border: 1px solid #cbd5e0;
}

.summary-header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}

.summary-header h4 {
  margin: 0;
  color: #475569;
  font-size: 1.1rem;
}

.summary-subtitle {
  padding: 0.25rem 0.75rem;
  background: #e2e8f0;
  color: #475569;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.summary-content p {
  margin: 0.5rem 0;
  color: #64748b;
  line-height: 1.6;
}

/* Configs Table Styles */
.configs-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.configs-table th {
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

.configs-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #e9ecef;
  vertical-align: top;
}

.configs-table .table-row {
  transition: background-color 0.2s ease;
}

.configs-table .table-row:hover {
  background: #f8f9fa;
}

/* Active config row styling */
.configs-table .active-config-row {
  background: #e8f5e8;
  border-left: 4px solid #27ae60;
}

.configs-table .active-config-row:hover {
  background: #d4edda;
}

.configs-table .table-row:last-child td {
  border-bottom: none;
}



/* Column specific styles */
.configs-table .version {
  font-weight: 600;
  color: #2c3e50;
  font-size: 1.1rem;
}

.configs-table .created-date,
.configs-table .updated-date {
  color: #7f8c8d;
  font-size: 0.9rem;
  white-space: nowrap;
}

th.actions-header {
  text-align: right;
}

.configs-table .actions {
  text-align: right;
  white-space: nowrap;
}

.configs-table .actions button {
  min-width: 70px;
  height: 32px;
  font-size: 0.875rem;
  font-weight: 500;
}

@media (max-width: 768px) {
  .table-container {
    margin: 1rem -1rem;
    border-radius: 0;
  }
  
  .tokens-table th,
  .tokens-table td {
    padding: 0.75rem 0.5rem;
    font-size: 0.85rem;
  }
  
  .tokens-table th {
    font-size: 0.8rem;
  }
  
  .configs-table th,
  .configs-table td {
    padding: 0.2rem 0.2rem;
    font-size: 0.85rem;
  }
  
  .configs-table th {
    font-size: 0.8rem;
  }
  

  

}

.list-item {
  background: white;
  padding: 0.5rem 1rem;
  margin: 0.5rem 0;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0,0,0,0.1);
  transition: all 0.3s ease;
}

.list-item:hover {
  box-shadow: 0 4px 12px rgba(0,0,0,0.15);
  transform: translateY(-1px);
}

.item-info h4 {
  color: #2c3e50;
  margin-bottom: 0.5rem;
  font-size: 1.1rem;
}

.item-info p {
  color: #7f8c8d;
  margin: 0.25rem 0;
  font-size: 0.9rem;
}

.config-preview pre {
  margin: 0.5rem 0 0 0;
  font-size: 0.875rem;
  color: #495057;
  white-space: pre-wrap;
  word-break: break-word;
}

.item-actions {
  display: flex;
  gap: 0.5rem;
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

button.published {
  background: #27ae60;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: default;
  transition: background-color 0.2s;
}

button.published:hover {
  background: #27ae60;
}

button.warning {
  background: #f39c12;
  color: white;
  border: none;
  padding: 0.375rem 0.75rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

button.warning:hover {
  background: #d68910;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

button:disabled:hover {
  transform: none;
  background: inherit;
}

.config-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.config-actions {
  display: flex;
  gap: 0.5rem;
}

.config-actions button {
  padding: 0.5rem 1rem;
  font-size: 0.875rem;
}

.config-preview .syntax-preview {
  border: 1px solid #e2e8f0;
  border-radius: 4px;
  background: #f8f9fa;
}

.config-preview .code-highlight-preview {
  margin: 0;
  padding: 0.5rem;
  background: #2d3748 !important;
  overflow: auto;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 0.875rem;
  line-height: 1.4;
}

.form-single-column {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.schema-reminder {
  background: #e3f2fd;
  border-left: 4px solid #2196f3;
  padding: 0.75rem;
  border-radius: 4px;
  margin-bottom: 1rem;
}

.schema-reminder p {
  margin: 0;
  color: #1976d2;
  font-size: 0.875rem;
}

.schema-display {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.schema-info {
  background: #f8f9fa;
  padding: 1rem;
  border-radius: 4px;
  border: 1px solid #e2e8f0;
}

.schema-info h4 {
  margin: 0 0 0.5rem 0;
  color: #2c3e50;
}

.schema-info p {
  margin: 0.25rem 0;
  color: #7f8c8d;
  font-size: 0.875rem;
}

.schema-required {
  display: flex;
  align-items: center;
  color: #95a5a6;
  font-style: italic;
}

.config-preview-compact {
  margin-top: 1rem;
}

.config-summary {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #f8f9fa;
  padding: 0.75rem;
  border-radius: 4px;
  border: 1px solid #e2e8f0;
}

.config-preview-text {
  color: #4a5568;
  font-size: 0.875rem;
}

.text-button {
  background: none;
  border: none;
  color: #3182ce;
  text-decoration: underline;
  cursor: pointer;
  font-size: 0.875rem;
  padding: 0;
}

.text-button:hover {
  color: #2c5aa0;
}

/* Modal Styles */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  width: 90vw;
  max-width: 1200px;
  height: 90vh;
  max-height: 800px;
  display: flex;
  flex-direction: column;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e2e8f0;
}

.modal-header h3 {
  margin: 0;
  color: #2c3e50;
}

.modal-close {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #95a5a6;
  padding: 0;
  width: 2rem;
  height: 2rem;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
}

.modal-close:hover {
  background: #f1f5f9;
  color: #64748b;
}

.modal-body {
  flex: 1;
  padding: 1.5rem;
  overflow-y: auto;
}

.modal-meta {
  margin-bottom: 1.5rem;
  padding: 1rem;
  background: #f8f9fa;
  border-radius: 4px;
  border: 1px solid #e2e8f0;
}

.modal-meta p {
  margin: 0.25rem 0;
  color: #4a5568;
}

.modal-config-data h4 {
  margin: 0 0 1rem 0;
  color: #2c3e50;
}

.modal-config-data .syntax-preview {
  margin-top: 0;
}

/* Rollout Strategy Modal Styles */
.rollout-strategy-options {
  margin-bottom: 2rem;
}

.strategy-option {
  display: flex;
  align-items: flex-start;
  margin-bottom: 1.5rem;
  padding: 1rem;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  transition: border-color 0.2s;
}

.strategy-option:hover {
  border-color: #cbd5e0;
}

.strategy-option input[type="radio"] {
  margin-right: 1rem;
  margin-top: 0.25rem;
}

.strategy-option label {
  flex: 1;
  cursor: pointer;
}

.strategy-option label strong {
  display: block;
  margin-bottom: 0.5rem;
  color: #2c3e50;
}

.strategy-option label p {
  margin: 0;
  color: #64748b;
  font-size: 0.875rem;
}

.rules-config {
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: #f8f9fa;
  border-radius: 6px;
  border: 1px solid #e2e8f0;
}

.rules-config h4 {
  margin: 0 0 1rem 0;
  color: #2c3e50;
}

.rules-help {
  margin-bottom: 1rem;
  color: #64748b;
  font-size: 0.875rem;
  line-height: 1.5;
}

.rules-help code {
  background: #e2e8f0;
  padding: 0.25rem 0.5rem;
  border-radius: 3px;
  font-family: monospace;
}

.rules-textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #cbd5e0;
  border-radius: 4px;
  font-family: monospace;
  font-size: 0.875rem;
  resize: vertical;
}

.rules-textarea:focus {
  outline: none;
  border-color: #3182ce;
  box-shadow: 0 0 0 3px rgba(49, 130, 206, 0.1);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  padding-top: 1.5rem;
  border-top: 1px solid #e2e8f0;
}
</style>
