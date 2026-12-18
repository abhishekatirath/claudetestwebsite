/** True when the browser can draw WebGL (the 3D world). */
export function hasWebGL(): boolean {
  try {
    const c = document.createElement('canvas')
    return Boolean(c.getContext('webgl2') ?? c.getContext('webgl'))
  } catch {
    return false
  }
}

export function prefersReducedMotion(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

const POS_KEY = 'eq-world-pos'

/** Oscar's last position this browser session (so returning from a lesson resumes there). */
export function loadPos(): { x: number; z: number } | null {
  try {
    const v = JSON.parse(sessionStorage.getItem(POS_KEY) ?? 'null') as { x: number; z: number } | null
    return v && Number.isFinite(v.x) && Number.isFinite(v.z) ? v : null
  } catch {
    return null
  }
}

export function savePos(p: { x: number; z: number }) {
  try {
    sessionStorage.setItem(POS_KEY, JSON.stringify({ x: Math.round(p.x * 10) / 10, z: Math.round(p.z * 10) / 10 }))
  } catch {
    /* storage may be disabled */
  }
}
