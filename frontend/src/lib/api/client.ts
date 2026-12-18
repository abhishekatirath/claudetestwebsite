/**
 * Small typed wrapper around fetch for calling the Engineering Quest API.
 *
 * - Sends and expects JSON.
 * - Includes cookies (the refresh-token cookie for /auth endpoints).
 * - Adds the in-memory access token as a Bearer header.
 * - On a 401 for an expired token, refreshes the session once and retries.
 * - Turns non-2xx responses into an ApiError with the server's error code.
 */
import { getAccessToken, refreshSession } from '@/lib/auth/session'

export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? '/api/v1').replace(/\/$/, '')

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  /** The parsed JSON body, if any (health checks return a body with 503). */
  readonly body: unknown
  /** Per-field messages for 422 validation errors. */
  readonly fields: Record<string, string>

  constructor(status: number, code: string, message: string, body: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.body = body
    this.fields = (body as ErrorBody | null)?.error?.fields ?? {}
  }
}

type ErrorBody = { error?: { code?: string; message?: string; fields?: Record<string, string> } }

export async function apiGet<T>(path: string, init?: RequestInit): Promise<T> {
  return request<T>(path, { ...init, method: 'GET' })
}

export async function apiSend<T>(method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

/** Raw call without token handling (used by the session code itself). */
export async function rawRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  let res: Response
  try {
    res = await fetch(`${API_BASE_URL}${path}`, {
      credentials: 'include',
      ...init,
      headers: { Accept: 'application/json', ...init.headers },
    })
  } catch {
    throw new ApiError(0, 'network_error', 'Cannot reach the server. Check that the API is running.', null)
  }

  if (res.status === 204) return undefined as T
  const body: unknown = await res.json().catch(() => null)

  if (!res.ok) {
    const err = (body as ErrorBody | null)?.error
    throw new ApiError(
      res.status,
      err?.code ?? `http_${res.status}`,
      err?.message ?? `Request failed with status ${res.status}.`,
      body,
    )
  }
  return body as T
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const withToken = (): RequestInit => {
    const token = getAccessToken()
    return token ? { ...init, headers: { ...init.headers, Authorization: `Bearer ${token}` } } : init
  }
  try {
    return await rawRequest<T>(path, withToken())
  } catch (e) {
    // Access tokens last 15 minutes. If one has expired, get a new one with
    // the refresh cookie and try once more.
    if (e instanceof ApiError && e.status === 401 && getAccessToken() && e.code === 'invalid_token') {
      if (await refreshSession()) return rawRequest<T>(path, withToken())
    }
    throw e
  }
}
