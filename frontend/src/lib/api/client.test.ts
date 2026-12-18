import { describe, expect, it, vi } from 'vitest'
import { ApiError, apiGet } from './client'
import { fetchReadiness } from './health'
import { jsonResponse } from '@/test/render'

describe('apiGet', () => {
  it('calls the versioned API with JSON and cookies', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue(jsonResponse(200, { ok: true }))
    await expect(apiGet('/health')).resolves.toEqual({ ok: true })
    const [url, init] = fetchMock.mock.calls[0]!
    expect(url).toBe('/api/v1/health')
    expect(init?.credentials).toBe('include')
    expect(init?.method).toBe('GET')
  })

  it('turns API errors into ApiError with the server code', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse(404, { error: { code: 'not_found', message: 'Nope.' } }),
    )
    const err = await apiGet('/missing').catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 404, code: 'not_found', message: 'Nope.' })
  })

  it('reports network failures clearly', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(new TypeError('Failed to fetch'))
    await expect(apiGet('/health')).rejects.toMatchObject({ code: 'network_error', status: 0 })
  })
})

describe('fetchReadiness', () => {
  it('returns the health body even when the API answers 503', async () => {
    const body = { status: 'unavailable', version: 'dev', env: 'test', time: 't', checks: { database: 'unavailable' } }
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(jsonResponse(503, body))
    await expect(fetchReadiness()).resolves.toEqual(body)
  })
})
