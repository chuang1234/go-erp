import { createContext, useContext, useState, useEffect, type ReactNode } from 'react'
import * as authApi from '@/api/auth'
import type { SafeUser, RegisterRequest } from '@/types'
import { getAccessToken, setTokens, clearTokens } from '@/auth/token'

interface AuthContextValue {
  user: SafeUser | null
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  register: (data: RegisterRequest) => Promise<void>
  logout: () => Promise<void>
  refreshUser: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<SafeUser | null>(null)
  const [loading, setLoading] = useState(true)

  // 启动时若有令牌则拉取当前用户
  useEffect(() => {
    const token = getAccessToken()
    if (!token) {
      setLoading(false)
      return
    }
    authApi
      .getProfile()
      .then((res) => setUser(res.data))
      .catch(() => {
        clearTokens()
        setUser(null)
      })
      .finally(() => setLoading(false))
  }, [])

  const login = async (username: string, password: string) => {
    const res = await authApi.login({ username, password })
    setTokens(res.data.token.accessToken, res.data.token.refreshToken)
    setUser(res.data.user)
  }

  const register = async (data: RegisterRequest) => {
    const res = await authApi.register(data)
    setTokens(res.data.token.accessToken, res.data.token.refreshToken)
    setUser(res.data.user)
  }

  const logout = async () => {
    try {
      await authApi.logout()
    } catch {
      // 忽略错误，前端直接清理本地状态
    }
    clearTokens()
    setUser(null)
    window.location.href = '/login'
  }

  const refreshUser = async () => {
    const res = await authApi.getProfile()
    setUser(res.data)
  }

  return (
    <AuthContext.Provider value={{ user, loading, login, register, logout, refreshUser }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth 必须在 AuthProvider 内使用')
  }
  return ctx
}
