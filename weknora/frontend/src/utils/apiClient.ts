import axios, { AxiosError, type AxiosRequestConfig } from 'axios'
import { useNetworkStore } from '@/stores/network'

const apiClient = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
apiClient.interceptors.request.use(
  (config) => {
    // 添加认证 token
    const token = localStorage.getItem('auth_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // 添加请求 ID（用于追踪）
    config.headers['X-Request-ID'] = generateRequestId()

    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器
apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const config = error.config as AxiosRequestConfig & { __retryCount?: number }

    // 网络错误 - 自动重试
    if (!error.response) {
      console.error('Network error:', error.message)

      const retryCount = config.__retryCount || 0

      if (retryCount < 3) {
        config.__retryCount = retryCount + 1

        // 指数退避: 1s, 2s, 4s
        const delay = Math.pow(2, retryCount) * 1000
        console.log(`Retrying request (attempt ${retryCount + 1}) in ${delay}ms...`)

        await new Promise(resolve => setTimeout(resolve, delay))

        return apiClient.request(config)
      }

      // 重试失败，标记为离线
      const networkStore = useNetworkStore()
      networkStore.setOffline()

      return Promise.reject(error)
    }

    // 401 未授权 - 跳转登录
    if (error.response.status === 401) {
      console.warn('Unauthorized, redirecting to login')
      localStorage.removeItem('auth_token')

      if (typeof window !== 'undefined') {
        window.location.href = '/login'
      }

      return Promise.reject(error)
    }

    // 403 权限不足
    if (error.response.status === 403) {
      console.warn('Forbidden')
      return Promise.reject(error)
    }

    // 409 冲突（幂等键重复）
    if (error.response.status === 409) {
      console.warn('Duplicate request (idempotency key conflict)')
      // 视为成功
      return { data: error.response.data }
    }

    // 500+ 服务器错误
    if (error.response.status >= 500) {
      console.error('Server error:', error.response.status)
      return Promise.reject(error)
    }

    return Promise.reject(error)
  }
)

// 生成请求 ID
function generateRequestId(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

export default apiClient
