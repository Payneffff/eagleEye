import axios, { type AxiosInstance, type AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { useAuthStore } from '@/stores/auth'
import { ERROR_CODES, REQUEST_TIMEOUT } from '@/lib/constants'
import router from '@/router'
import { toast } from 'vue-sonner'

const request: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: REQUEST_TIMEOUT,
  headers: {
    'Content-Type': 'application/json'
  }
})

let isRefreshing = false
let pendingRequests: Array<(token: string) => void> = []

function onTokenRefreshed(token: string) {
  pendingRequests.forEach(cb => cb(token))
  pendingRequests = []
}

request.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers.Authorization = `Bearer ${authStore.token}`
    }
    return config
  },
  (error: AxiosError) => {
    return Promise.reject(error)
  }
)

request.interceptors.response.use(
  (response) => {
    const { data } = response

    if (data.code !== 200) {
      if (
        data.code === ERROR_CODES.TOKEN_EXPIRED ||
        data.code === ERROR_CODES.TOKEN_INVALID ||
        data.code === ERROR_CODES.TOKEN_MISSING
      ) {
        const authStore = useAuthStore()
        if (!isRefreshing && authStore.refreshToken) {
          isRefreshing = true
          authStore.refreshAccessToken().then((newToken) => {
            onTokenRefreshed(newToken)
            isRefreshing = false
          }).catch(() => {
            authStore.logout()
            router.push('/login')
            isRefreshing = false
          })
        } else {
          authStore.logout()
          router.push('/login')
        }
      }

      const errMsg = data.message || '请求失败'
      toast.error(errMsg)
      return Promise.reject(new Error(errMsg))
    }

    return data.data
  },
  (error: AxiosError) => {
    if (error.response) {
      const { status } = error.response

      if (status === 401) {
        const authStore = useAuthStore()
        authStore.logout()
        router.push('/login')
      }

      const message = error.response.data
        ? (error.response.data as any).message || `请求错误 (${status})`
        : `请求错误 (${status})`
      toast.error(message)
      return Promise.reject(new Error(message))
    }

    if (error.code === 'ECONNABORTED') {
      toast.error('请求超时，请稍后重试')
      return Promise.reject(new Error('请求超时，请稍后重试'))
    }

    toast.error('网络连接异常，请检查网络')
    return Promise.reject(error)
  }
)

export default request
