import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { setSession } from '@/lib/auth/session'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  setSession(null)
})

// jsdom has no WebGL; make that explicit (and quiet) so the 3D world falls back to its list view.
HTMLCanvasElement.prototype.getContext = (() => null) as unknown as HTMLCanvasElement['getContext']
