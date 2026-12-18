import { useQuery } from '@tanstack/react-query'
import { apiGet } from '@/lib/api/client'

export function useApi<T>(path: string | null, key?: unknown[]) {
  return useQuery({ queryKey: key ?? ['admin', path], queryFn: () => apiGet<T>(path!), enabled: Boolean(path) })
}


export const plain = (md: string, n = 120) => {
  const s = md.replace(/[*#>`_|]/g, '').replace(/\s+/g, ' ').trim()
  return s.length > n ? `${s.slice(0, n)}…` : s
}
