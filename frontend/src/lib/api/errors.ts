import { ApiError } from './client'

/** A short message for an error from a mutation or query. */
export function errorText(e: unknown, fallback = 'Something went wrong. Please try again.'): string {
  if (e instanceof ApiError) {
    const first = Object.entries(e.fields)[0]
    return first ? `${first[1]}` : e.message
  }
  return fallback
}
