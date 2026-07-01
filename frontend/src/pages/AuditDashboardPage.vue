<script setup>
import { ref, onMounted } from 'vue'
import apiClient from '../api/client'

const logs = ref([])
const isLoading = ref(false)
const errorMessage = ref('')

const filters = ref({
  username: '',
  table: '',
  operation: '',
})

async function fetchLogs() {
  isLoading.value = true
  errorMessage.value = ''
  try {
    const response = await apiClient.get('/audit', { params: filters.value })
    logs.value = response.data.logs
  } catch (err) {
    errorMessage.value = err.response?.data?.error ?? 'Loglar yüklenemedi'
  } finally {
    isLoading.value = false
  }
}

function clearFilters() {
  filters.value = { username: '', table: '', operation: '' }
  fetchLogs()
}

function formatDate(value) {
  return new Date(value).toLocaleString('tr-TR')
}

// Sayfa ilk açıldığında, filtresiz tüm (son 100) log kaydını çek.
onMounted(fetchLogs)
</script>

<template>
  <div class="audit-dashboard">
    <h1>Audit Dashboard</h1>
    <p class="hint">Uygulamadaki tüm veritabanı erişim denemeleri (başarılı/başarısız) burada listelenir.</p>

    <div class="filters">
      <label>
        Kullanıcı adı
        <input v-model="filters.username" type="text" placeholder="örn. admin" />
      </label>
      <label>
        Tablo
        <input v-model="filters.table" type="text" placeholder="örn. products" />
      </label>
      <label>
        İşlem
        <select v-model="filters.operation">
          <option value="">Hepsi</option>
          <option value="SELECT">SELECT</option>
          <option value="INSERT">INSERT</option>
          <option value="UPDATE">UPDATE</option>
          <option value="DELETE">DELETE</option>
          <option value="LOGIN">LOGIN</option>
          <option value="REJECTED">REJECTED</option>
        </select>
      </label>
      <button @click="fetchLogs" :disabled="isLoading">Filtrele</button>
      <button class="secondary" @click="clearFilters">Temizle</button>
    </div>

    <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
    <p v-if="isLoading">Yükleniyor...</p>

    <table v-if="!isLoading && logs.length > 0">
      <thead>
        <tr>
          <th>Zaman</th>
          <th>Kullanıcı</th>
          <th>Tablo</th>
          <th>İşlem</th>
          <th>Durum</th>
          <th>Satır</th>
          <th>Sorgu / Hata</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="log in logs" :key="log.id" :class="{ failed: !log.success }">
          <td>{{ formatDate(log.created_at) }}</td>
          <td>{{ log.username }}</td>
          <td>{{ log.table_name || '-' }}</td>
          <td>{{ log.operation }}</td>
          <td>
            <span :class="log.success ? 'badge-success' : 'badge-fail'">
              {{ log.success ? 'Başarılı' : 'Başarısız' }}
            </span>
          </td>
          <td>{{ log.row_count ?? '-' }}</td>
          <td class="query-cell">
            <code>{{ log.query_text }}</code>
            <div v-if="log.error_message" class="error-message">{{ log.error_message }}</div>
          </td>
        </tr>
      </tbody>
    </table>

    <p v-if="!isLoading && logs.length === 0">Bu filtreyle eşleşen log bulunamadı.</p>
  </div>
</template>

<style scoped>
.audit-dashboard {
  max-width: 1200px;
  margin: 2rem auto;
  padding: 0 1rem;
}

.hint {
  color: #555;
  font-size: 0.9rem;
  margin-bottom: 1rem;
}

.filters {
  display: flex;
  align-items: end;
  gap: 1rem;
  flex-wrap: wrap;
  margin-bottom: 1.5rem;
}

.filters label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.85rem;
}

.filters input,
.filters select {
  padding: 0.4rem;
}

button {
  padding: 0.5rem 1rem;
  cursor: pointer;
}

button.secondary {
  background: #eee;
}

.error {
  color: #c0392b;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}

th,
td {
  border: 1px solid #ddd;
  padding: 0.5rem;
  text-align: left;
  vertical-align: top;
}

th {
  background: #f5f5f5;
}

tr.failed {
  background: #fdf2f2;
}

.badge-success,
.badge-fail {
  padding: 0.15rem 0.5rem;
  border-radius: 4px;
  font-size: 0.8rem;
}

.badge-success {
  background: #e3f7e8;
  color: #1e7a34;
}

.badge-fail {
  background: #fbe4e4;
  color: #a12626;
}

.query-cell code {
  font-size: 0.8rem;
  white-space: pre-wrap;
  word-break: break-word;
}

.error-message {
  margin-top: 0.3rem;
  color: #a12626;
  font-size: 0.8rem;
}
</style>
