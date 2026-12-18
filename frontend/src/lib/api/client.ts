/**
 * Small typed wrapper around fetch for calling the Engineering Quest API.
 *
 * - Sends and expects JSON.
 * - Includes cookies (needed for login sessions from Day 9).
 * - Turns non-2xx responses into an ApiError with the server's error code.
 */

export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? '/api/v1').replace(/\/$/, '')

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  /** The parsed JSON body, if any (health checks return a body with 503). */
  readonly body: unknown

  constructor(status: number, code: string, message: string, body: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.body = body
  }
}

type ErrorBody = { error?: { code?: string; message?: string } }

export async function apiGet<T>(path: string, init?: RequestInit): Promise<T> {
  return request<T>(path, { ...init, method: 'GET' })
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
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
