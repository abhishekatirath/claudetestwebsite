import { useQuery } from '@tanstack/react-query'
import { ApiError, apiGet } from './client'

/** Matches the Health schema in api/openapi.yaml. */
export type Health = {
  status: 'ok' | 'unavailable'
  version: string
  env: string
  time: string
  checks?: Record<string, 'ok' | 'unavailable'>
}

/**
 * Asks the API whether it is ready. A 503 still carries a Health body, so we
 * return it instead of treating it as an unknown error.
 */
export async function fetchReadiness(): Promise<Health> {
  try {
    return await apiGet<Health>('/ready')
  } catch (e) {
    if (e instanceof ApiError && e.status === 503 && e.body) {
      return e.body as Health
    }
    throw e
  }
}

export function useReadiness() {
  return useQuery({
    queryKey: ['system', 'readiness'],
    queryFn: fetchReadiness,
    refetchInterval: 15_000,
    retry: false,
  })
}
