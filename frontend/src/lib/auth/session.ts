/**
 * The signed-in session.
 *
 * The access token lives only in memory (never localStorage), so a page
 * script cannot read it after a reload. The long-lived refresh token is an
 * httpOnly cookie the browser sends to /api/v1/auth only. On page load the
 * app calls /auth/refresh to get a new access token from that cookie.
 */
import type { Session, User } from '@/lib/api/types'
import { rawRequest } from '@/lib/api/client'

type State = { token: string | null; user: User | null }

let state: State = { token: null, user: null }
const listeners = new Set<() => void>()

export function getAccessToken() {
  return state.token
}

export function getSessionUser() {
  return state.user
}

export function setSession(s: Session | null) {
  state = s ? { token: s.accessToken, user: s.user } : { token: null, user: null }
  listeners.forEach((l) => l())
}

export function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

let inFlight: Promise<boolean> | null = null

/** Gets a new access token using the refresh cookie. Only one call runs at a time. */
export function refreshSession(): Promise<boolean> {
  inFlight ??= rawRequest<Session>('/auth/refresh', { method: 'POST' })
    .then((s) => {
      setSession(s)
      return true
    })
    .catch(() => {
      setSession(null)
      return false
    })
    .finally(() => {
      inFlight = null
    })
  return inFlight
}
