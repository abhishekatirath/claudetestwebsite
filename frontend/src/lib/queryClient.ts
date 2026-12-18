import { QueryClient } from '@tanstack/react-query'

/** Shared defaults for server data caching. */
export function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { staleTime: 30_000, refetchOnWindowFocus: false },
    },
  })
}
