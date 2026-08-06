import axios, {
  type AxiosInstance,
  type InternalAxiosRequestConfig,
  type AxiosResponse,
} from 'axios'
import { message } from 'antd'
import type { ApiResponse } from '@/types'
import { getAccessToken, getRefreshToken, setTokens, clearTokens } from '@/auth/token'

// 创建 axios 实例
const request: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器：自动附加访问令牌
request.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getAccessToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// ---------------- 令牌刷新（401 静默续期） ----------------
let isRefreshing = false
let pendingQueue: Array<(token: string | null) => void> = []

function subscribeTokenRefresh(cb: (token: string | null) => void) {
  pendingQueue.push(cb)
}
function onRefreshed(token: string | null) {
  pendingQueue.forEach((cb) => cb(token))
  pendingQueue = []
}

// 直接调用刷新接口（不经过拦截器，避免递归）
async function callRefresh(
  refreshToken: string
): Promise<{ accessToken: string; refreshToken: string; expiresAt: number; tokenType: string }> {
  const resp = await axios.post<
    ApiResponse<{ accessToken: string; refreshToken: string; expiresAt: number; tokenType: string }>
  >('/api/v1/auth/refresh', { refreshToken })
  if (resp.data.code !== 0 || !resp.data.data) {
    throw new Error(resp.data.message || '刷新失败')
  }
  return resp.data.data
}

function redirectToLogin() {
  if (window.location.pathname !== '/login') {
    window.location.href = '/login'
  }
}

// 处理 401：用刷新令牌换新令牌并重试原请求（仅刷新一次）
function handleUnauthorized(config: InternalAxiosRequestConfig): Promise<unknown> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) {
    clearTokens()
    redirectToLogin()
    return Promise.reject(new Error('未登录'))
  }

  if (!isRefreshing) {
    isRefreshing = true
    callRefresh(refreshToken)
      .then((tokens) => {
        setTokens(tokens.accessToken, tokens.refreshToken)
        isRefreshing = false
        onRefreshed(tokens.accessToken)
      })
      .catch(() => {
        isRefreshing = false
        onRefreshed(null)
        clearTokens()
        redirectToLogin()
      })
  }

  return new Promise((resolve, reject) => {
    subscribeTokenRefresh((newToken) => {
      if (!newToken) {
        reject(new Error('刷新失败，请重新登录'))
        return
      }
      if ((config as unknown as { _retry?: boolean })._retry) {
        reject(new Error('重试失败'))
        return
      }
      ;(config as unknown as { _retry?: boolean })._retry = true
      config.headers.Authorization = `Bearer ${newToken}`
      resolve(request(config))
    })
  })
}

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const res = response.data
    if (res.code !== 0) {
      if (res.code === 401) {
        return handleUnauthorized(response.config) as Promise<AxiosResponse<ApiResponse>>
      }
      message.error(res.message || '请求失败')
      return Promise.reject(new Error(res.message || 'Error'))
    }
    // 成功：返回后端统一响应体（调用方通过 .data 取业务数据）
    return res as unknown as AxiosResponse
  },
  (error) => {
    message.error(error?.message || '网络错误')
    return Promise.reject(error)
  }
)

export default request

// downloadFile 触发文件下载（用于报表导出）。
// 直接走 axios 而非 request 实例：导出接口返回的是文件流（非统一 JSON 响应），
// 若走 request 的响应拦截器会因 res.code 缺失被当作错误拦截。
export function downloadFile(url: string, filename: string, params?: Record<string, unknown>) {
  const token = getAccessToken()
  return axios
    .get(url, {
      baseURL: '/api/v1',
      params,
      responseType: 'blob',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    .then((resp) => {
      const blob = resp.data as Blob
      const objectUrl = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = objectUrl
      a.download = filename
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      window.URL.revokeObjectURL(objectUrl)
    })
}
