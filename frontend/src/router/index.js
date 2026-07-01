import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import LoginPage from '../pages/LoginPage.vue'
import SqlRunnerPage from '../pages/SqlRunnerPage.vue'
import AuditDashboardPage from '../pages/AuditDashboardPage.vue'
import ReferencePage from '../pages/ReferencePage.vue'

const routes = [
  { path: '/', redirect: '/sql-runner' },
  { path: '/login', name: 'login', component: LoginPage },
  {
    path: '/sql-runner',
    name: 'sql-runner',
    component: SqlRunnerPage,
    meta: { requiresAuth: true },
  },
  {
    path: '/audit',
    name: 'audit',
    component: AuditDashboardPage,
    meta: { requiresAuth: true, requiresAdmin: true },
  },
  {
    path: '/reference',
    name: 'reference',
    component: ReferencePage,
    meta: { requiresAuth: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// Global navigation guard: her sayfa geçişinden önce çalışır.
// Auth store'u burada (guard içinde) çağırıyoruz çünkü Pinia,
// router kurulmadan önce henüz kullanılabilir durumda olmayabilir.
router.beforeEach((to) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    return { name: 'login' }
  }

  if (to.meta.requiresAdmin && !authStore.isAdmin) {
    return { name: 'sql-runner' }
  }

  if (to.name === 'login' && authStore.isAuthenticated) {
    return { name: 'sql-runner' }
  }

  return true
})

export default router
