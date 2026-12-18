import '@testing-library/jest-dom/vitest'
import { cleanup, configure } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { setSession } from '@/lib/auth/session'

// Slower PCs need longer than the 1 s default for lazy pages to appear.
configure({ asyncUtilTimeout: 5000 })

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  setSession(null)
})

// jsdom has no WebGL; make that explicit (and quiet) so the 3D world falls back to its list view.
HTMLCanvasElement.prototype.getContext = (() => null) as unknown as HTMLCanvasElement['getContext']
