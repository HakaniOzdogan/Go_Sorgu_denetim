<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth'

const authStore = useAuthStore()
const router = useRouter()

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <nav v-if="authStore.isAuthenticated" class="navbar">
    <RouterLink to="/sql-runner">SQL Runner</RouterLink>
    <RouterLink v-if="authStore.isAdmin" to="/audit">Audit Dashboard</RouterLink>
    <RouterLink to="/reference">Komut Rehberi</RouterLink>
    <span class="spacer" />
    <span>{{ authStore.username }} ({{ authStore.role }})</span>
    <button @click="handleLogout">Çıkış Yap</button>
  </nav>

  <main>
    <RouterView />
  </main>
</template>

<style scoped>
.navbar {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 1.5rem;
  border-bottom: 1px solid #ddd;
}

.spacer {
  flex: 1;
}

button {
  cursor: pointer;
}
</style>
