import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useState, useSyncExternalStore, type ReactNode } from 'react'
import { apiGet, rawRequest } from '@/lib/api/client'
import type { Profile, Session, User } from '@/lib/api/types'
import { getAccessToken, getSessionUser, refreshSession, setSession, subscribe } from '@/lib/auth/session'
import { AuthContext, meKey, type AuthValue, type RegisterInput } from './authContext'

type Me = { user: User; profile: Profile | null }

/** Restores the session on load and provides login, register and logout. */
export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient()
  const token = useSyncExternalStore(subscribe, getAccessToken)
  const sessionUser = useSyncExternalStore(subscribe, getSessionUser)
  const [checked, setChecked] = useState(() => getAccessToken() !== null)

  useEffect(() => {
    if (checked) return
    let alive = true
    void refreshSession().finally(() => alive && setChecked(true))
    return () => {
      alive = false
    }
  }, [checked])

  const me = useQuery({
    queryKey: [...meKey, token !== null],
    queryFn: () => apiGet<Me>('/me'),
    enabled: token !== null,
    staleTime: 60_000,
  })

  const start = useCallback(
    async (s: Session) => {
      setSession(s)
      setChecked(true)
      await qc.invalidateQueries()
    },
    [qc],
  )

  const login = useCallback(
    async (email: string, password: string) => {
      const s = await rawRequest<Session>('/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      })
      await start(s)
    },
    [start],
  )

  const register = useCallback(
    async (input: RegisterInput) => {
      const s = await rawRequest<Session>('/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input),
      })
      await start(s)
    },
    [start],
  )

  const logout = useCallback(async () => {
    await rawRequest('/auth/logout', { method: 'POST' }).catch(() => undefined)
    setSession(null)
    qc.clear()
  }, [qc])

  const reload = useCallback(async () => {
    await qc.invalidateQueries({ queryKey: meKey })
  }, [qc])

  const value = useMemo<AuthValue>(() => {
    const status = !checked ? 'checking' : token ? 'signedIn' : 'signedOut'
    return {
      status: status === 'signedIn' && me.isPending ? 'checking' : status,
      user: me.data?.user ?? sessionUser,
      profile: me.data?.profile ?? null,
      login,
      register,
      logout,
      reload,
    }
  }, [checked, token, me.isPending, me.data, sessionUser, login, register, logout, reload])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
