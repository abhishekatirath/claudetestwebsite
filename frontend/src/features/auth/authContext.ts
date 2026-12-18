import { createContext, useContext } from 'react'
import type { Profile, User } from '@/lib/api/types'

export type AuthStatus = 'checking' | 'signedIn' | 'signedOut'

export type RegisterInput = { email: string; password: string; displayName: string }

export type AuthValue = {
  status: AuthStatus
  user: User | null
  /** Study profile; null until /me has loaded. */
  profile: Profile | null
  login: (email: string, password: string) => Promise<void>
  register: (input: RegisterInput) => Promise<void>
  logout: () => Promise<void>
  /** Reload user and profile from the server (after onboarding changes). */
  reload: () => Promise<void>
}

export const AuthContext = createContext<AuthValue | null>(null)

export function useAuth(): AuthValue {
  const v = useContext(AuthContext)
  if (!v) throw new Error('useAuth must be used inside <AuthProvider>')
  return v
}

export const meKey = ['me'] as const

/** Where to go after login: only a local path, never another site. */
export function safeNext(next: string | null): string | null {
  if (!next || !next.startsWith('/') || next.startsWith('//')) return null
  return next
}
