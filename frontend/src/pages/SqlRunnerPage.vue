<script setup>
import { ref, reactive, computed, watch } from 'vue'
import apiClient from '../api/client'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()

const query = ref('')
const isRunning = ref(false)
const errorMessage = ref('')
const columns = ref([])
const rows = ref([])
const rowCount = ref(null)
const hasRun = ref(false)

// Blokların seçili durumu. Her alan kendi grubunu temsil eder; bir gruptan
// yeni bir şey seçildiğinde o grubun eski değeri OTOMATİK olarak yenisiyle
// değişir (append değil, replace). Bu seçim sırası önemli değildir —
// hangi sırayla tıklanırsa tıklansın her grup kendi durumunu bağımsız tutar.
const selection = reactive({
  command: null, // 'SELECT' | 'INSERT INTO' | 'UPDATE' | 'DELETE FROM'
  table: null, // 'products' | 'orders'
  columns: [], // çoklu seçim (sadece SELECT için anlamlı)
  template: null, // INSERT için VALUES ya da UPDATE için SET şablonu
  where: null,
  orderBy: null,
  limit: null,
})

const tableColumns = {
  products: ['*', 'id', 'name', 'price', 'stock'],
  orders: ['*', 'id', 'product_id', 'quantity', 'order_status'],
}

const whereOptions = [
  { label: 'WHERE id = 1', snippet: 'WHERE id = 1' },
  { label: 'WHERE price > 500', snippet: 'WHERE price > 500' },
  { label: 'WHERE stock > 10', snippet: 'WHERE stock > 10' },
  { label: "WHERE order_status = 'pending'", snippet: "WHERE order_status = 'pending'" },
]

const orderByOptions = [
  { label: 'ORDER BY id DESC', snippet: 'ORDER BY id DESC' },
  { label: 'ORDER BY price ASC', snippet: 'ORDER BY price ASC' },
]

const limitOptions = [
  { label: 'LIMIT 5', snippet: 'LIMIT 5' },
  { label: 'LIMIT 10', snippet: 'LIMIT 10' },
]

// Hangi blok gruplarının şu an anlamlı/görünür olduğu, sadece seçilen komuta
// ve tabloya bakılarak HER RENDER'DA yeniden hesaplanır (dinamik müsaitlik).
// Örn: INSERT INTO seçiliyken WHERE grubu hiç gösterilmez; SELECT seçili
// değilken Sıralama/Limit grupları anlamsız olduğu için gösterilmez.
const visibleGroups = computed(() => {
  const groups = []

  groups.push({ key: 'command', title: '1. Komut' })
  groups.push({ key: 'table', title: '2. Tablo' })

  if (selection.command === 'SELECT') {
    groups.push({ key: 'columns', title: '3. Kolonlar' })
  }

  if (selection.command === 'INSERT INTO' || selection.command === 'UPDATE') {
    groups.push({ key: 'template', title: '4. Şablon' })
  }

  if (['SELECT', 'UPDATE', 'DELETE FROM'].includes(selection.command)) {
    groups.push({ key: 'where', title: '5. WHERE koşulu' })
  }

  if (selection.command === 'SELECT') {
    groups.push({ key: 'orderBy', title: '6. Sıralama' })
    groups.push({ key: 'limit', title: '7. Limit' })
  }

  return groups
})

// Her grubun o an göstereceği butonlar. "columns" ve "template" grupları,
// hangi tablo/komut seçili olduğuna göre İÇERİĞİ DE değişen gruplardır.
function itemsFor(groupKey) {
  switch (groupKey) {
    case 'command':
      return [
        { label: 'SELECT', value: 'SELECT' },
        { label: 'INSERT INTO', value: 'INSERT INTO' },
        { label: 'UPDATE', value: 'UPDATE' },
        { label: 'DELETE FROM', value: 'DELETE FROM' },
      ]
    case 'table':
      return [
        { label: 'products', value: 'products' },
        { label: 'orders', value: 'orders' },
      ]
    case 'columns':
      if (!selection.table) return null // henüz tablo seçilmedi
      return tableColumns[selection.table].map((c) => ({ label: c, value: c }))
    case 'template':
      if (selection.command === 'INSERT INTO') {
        return [{
          label: '(kolonlar) VALUES (...)',
          value: "(name, price, stock) VALUES ('Yeni Ürün', 100.00, 10)",
        }]
      }
      if (selection.command === 'UPDATE') {
        return [{ label: 'SET kolon = değer', value: 'SET price = 150.00' }]
      }
      return []
    case 'where':
      return whereOptions.map((o) => ({ label: o.label, value: o.snippet }))
    case 'orderBy':
      return orderByOptions.map((o) => ({ label: o.label, value: o.snippet }))
    case 'limit':
      return limitOptions.map((o) => ({ label: o.label, value: o.snippet }))
    default:
      return []
  }
}

function isActive(groupKey, value) {
  if (groupKey === 'columns') return selection.columns.includes(value)
  return selection[groupKey] === value
}

// Bir bloğa tıklanınca: "columns" grubu çoklu seçim (toggle), diğer tüm
// gruplar tekli seçimdir — aynı gruptan yeni bir şey seçmek eskisinin
// YERİNE geçer, tekrar aynısına tıklamak seçimi kaldırır.
function selectItem(groupKey, value) {
  if (groupKey === 'columns') {
    const idx = selection.columns.indexOf(value)
    if (idx === -1) selection.columns.push(value)
    else selection.columns.splice(idx, 1)
    return
  }

  selection[groupKey] = selection[groupKey] === value ? null : value

  // Komut değişince, yeni komutla ilgisi olmayan seçimleri sıfırlıyoruz;
  // yoksa örn. SELECT için seçtiğin WHERE, görünmeden arka planda kalıp
  // sorguyu kirletebilir.
  if (groupKey === 'command') {
    selection.columns = []
    selection.template = null
    if (!['SELECT', 'UPDATE', 'DELETE FROM'].includes(value)) selection.where = null
    if (value !== 'SELECT') {
      selection.orderBy = null
      selection.limit = null
    }
  }

  // Tablo değişince kolon seçimleri geçersiz kalabilir (başka tabloya ait
  // kolon adları olabilir), o yüzden temizliyoruz.
  if (groupKey === 'table') {
    selection.columns = []
  }
}

// Seçili durumdan geçerli bir SQL cümlesi üreten hesaplanmış değer.
// Blok tıklandığında her zaman BUNDAN üretilerek query kutusuna yazılır.
const builtQuery = computed(() => {
  const cmd = selection.command
  if (!cmd) return ''

  const table = selection.table ?? '<tablo>'

  if (cmd === 'SELECT') {
    const cols = selection.columns.length > 0 ? selection.columns.join(', ') : '*'
    let q = `SELECT ${cols} FROM ${table}`
    if (selection.where) q += ` ${selection.where}`
    if (selection.orderBy) q += ` ${selection.orderBy}`
    if (selection.limit) q += ` ${selection.limit}`
    return q
  }

  if (cmd === 'INSERT INTO') {
    let q = `INSERT INTO ${table}`
    if (selection.template) q += ` ${selection.template}`
    return q
  }

  if (cmd === 'UPDATE') {
    let q = `UPDATE ${table}`
    if (selection.template) q += ` ${selection.template}`
    if (selection.where) q += ` ${selection.where}`
    return q
  }

  if (cmd === 'DELETE FROM') {
    let q = `DELETE FROM ${table}`
    if (selection.where) q += ` ${selection.where}`
    return q
  }

  return ''
})

// Bloklardan biri her değiştiğinde, sorgu kutusunu güncel hale getir.
// (Kutuya elle de yazılabilir; bir sonraki blok tıklamasında bu üzerine yazar.)
watch(builtQuery, (value) => {
  query.value = value
})

function clearAll() {
  selection.command = null
  selection.table = null
  selection.columns = []
  selection.template = null
  selection.where = null
  selection.orderBy = null
  selection.limit = null
  query.value = ''
}

async function runQuery() {
  errorMessage.value = ''
  isRunning.value = true
  hasRun.value = true
  columns.value = []
  rows.value = []
  rowCount.value = null

  try {
    const response = await apiClient.post('/sql-runner', { query: query.value })
    rowCount.value = response.data.row_count
    if (response.data.columns) {
      columns.value = response.data.columns
      rows.value = response.data.rows
    }
  } catch (err) {
    errorMessage.value = err.response?.data?.error ?? 'Sorgu çalıştırılamadı'
  } finally {
    isRunning.value = false
  }
}
</script>

<template>
  <div class="sql-runner">
    <div class="editor-column">
      <h1>SQL Runner</h1>
      <p class="hint">
        Sadece <code>products</code> ve <code>orders</code> tablolarına erişebilirsin.
        <span v-if="authStore.role === 'viewer'">Rolün <strong>viewer</strong> olduğu için sadece <code>SELECT</code> çalıştırabilirsin.</span>
      </p>

      <textarea v-model="query" rows="6" spellcheck="false" placeholder="Sağdaki bloklara tıklayarak sorgu oluşturabilir, ya da direkt buraya yazabilirsin"></textarea>

      <div class="actions">
        <button @click="runQuery" :disabled="isRunning">
          {{ isRunning ? 'Çalıştırılıyor...' : 'Çalıştır' }}
        </button>
        <button class="secondary" @click="clearAll">Temizle</button>
      </div>

      <p v-if="errorMessage" class="error">{{ errorMessage }}</p>

      <div v-if="hasRun && !errorMessage" class="result">
        <p v-if="columns.length === 0">{{ rowCount }} satır etkilendi.</p>

        <table v-else>
          <thead>
            <tr>
              <th v-for="col in columns" :key="col">{{ col }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(row, i) in rows" :key="i">
              <td v-for="col in columns" :key="col">{{ row[col] }}</td>
            </tr>
          </tbody>
        </table>

        <p v-if="columns.length > 0" class="row-count">{{ rowCount }} satır döndü.</p>
      </div>
    </div>

    <aside class="block-panel">
      <h2>SQL Blokları</h2>
      <p class="panel-hint">Sırayla değil, istediğin gruptan istediğin sırayla seç.</p>

      <div v-for="group in visibleGroups" :key="group.key" class="block-group">
        <h3>{{ group.title }}</h3>

        <p v-if="group.key === 'columns' && !selection.table" class="waiting-hint">
          Önce bir tablo seç.
        </p>

        <div v-else class="block-buttons">
          <button
            v-for="item in itemsFor(group.key)"
            :key="item.label"
            class="block-button"
            :class="{ active: isActive(group.key, item.value) }"
            @click="selectItem(group.key, item.value)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>
    </aside>
  </div>
</template>

<style scoped>
.sql-runner {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: 2rem;
  max-width: 1200px;
  margin: 2rem auto;
  padding: 0 1rem;
  align-items: start;
}

.hint {
  color: #555;
  font-size: 0.9rem;
}

textarea {
  width: 100%;
  font-family: monospace;
  font-size: 0.95rem;
  padding: 0.75rem;
}

.actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.5rem;
}

button {
  padding: 0.5rem 1.25rem;
  cursor: pointer;
}

button.secondary {
  background: #eee;
}

.error {
  color: #c0392b;
}

.result {
  margin-top: 1.5rem;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  border: 1px solid #ddd;
  padding: 0.4rem 0.6rem;
  text-align: left;
  font-size: 0.9rem;
}

th {
  background: #f5f5f5;
}

.row-count {
  color: #555;
  font-size: 0.85rem;
}

.block-panel {
  border: 1px solid #ddd;
  border-radius: 8px;
  padding: 1rem;
  position: sticky;
  top: 1rem;
}

.block-panel h2 {
  margin-top: 0;
  font-size: 1.1rem;
}

.panel-hint {
  color: #777;
  font-size: 0.8rem;
  margin-top: -0.5rem;
}

.block-group {
  margin-top: 1rem;
}

.block-group h3 {
  font-size: 0.8rem;
  text-transform: uppercase;
  color: #888;
  margin-bottom: 0.4rem;
}

.waiting-hint {
  font-size: 0.8rem;
  color: #999;
  font-style: italic;
}

.block-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.block-button {
  padding: 0.3rem 0.6rem;
  font-size: 0.85rem;
  font-family: monospace;
  background: #f0f4f8;
  border: 1px solid #cbd5e0;
  border-radius: 4px;
  cursor: pointer;
}

.block-button:hover {
  background: #dbe7f3;
}

.block-button.active {
  background: #6a2bd6;
  border-color: #6a2bd6;
  color: #fff;
}
</style>
