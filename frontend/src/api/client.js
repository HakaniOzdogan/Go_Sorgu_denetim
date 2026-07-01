import axios from 'axios'
import { useAuthStore } from '../stores/auth'

// Tüm backend isteklerinin geçtiği tek axios örneği.
// Böylece base URL ve JWT ekleme mantığı tek bir yerde tanımlanır,
// her sayfa/component kendi fetch/axios kurulumunu tekrarlamaz.
const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
})

// İstek interceptor'ı: giriş yapılmışsa her isteğe otomatik olarak
// "Authorization: Bearer <token>" header'ını ekler.
apiClient.interceptors.request.use((config) => {
  const authStore = useAuthStore()
  if (authStore.token) {
    config.headers.Authorization = `Bearer ${authStore.token}`
  }
  return config
})

// Response interceptor'ı: token geçersiz/süresi dolmuşsa (401) kullanıcıyı
// otomatik olarak login durumuna döndürür.
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const authStore = useAuthStore()
      authStore.logout()
    }
    return Promise.reject(error)
  }
)

export default apiClient
