import { useState, useEffect, useCallback } from 'react'
import { auth, users } from '../lib/api'
import type { User } from '../types'

export function useAuth() {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const token = localStorage.getItem('access_token')
    if (token) {
      users
        .me()
        .then((res) => setUser(res.data))
        .catch(() => localStorage.removeItem('access_token'))
        .finally(() => setLoading(false))
    } else {
      setLoading(false)
    }
  }, [])

  const login = useCallback(async (email: string, password: string) => {
    const res = await auth.login({ email, password })
    localStorage.setItem('access_token', res.data.access_token)
    const me = await users.me()
    setUser(me.data)
    return res.data
  }, [])

  const register = useCallback(
    async (email: string, username: string, password: string) => {
      const res = await auth.register({ email, username, password })
      localStorage.setItem('access_token', res.data.access_token)
      const me = await users.me()
      setUser(me.data)
      return res.data
    },
    [],
  )

  const logout = useCallback(async () => {
    try {
      await auth.logout()
    } catch {
      // ignore
    }
    localStorage.removeItem('access_token')
    setUser(null)
  }, [])

  return { user, loading, login, register, logout }
}
