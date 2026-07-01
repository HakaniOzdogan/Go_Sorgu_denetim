<script setup>
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
</script>

<template>
  <div>
    <h1>SQL Runner</h1>
    <p>Hoş geldin, {{ authStore.username }} ({{ authStore.role }}).</p>
    <p><em>Bu sayfa Adım 7'de doldurulacak.</em></p>
  </div>
</template>
