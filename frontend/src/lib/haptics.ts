/**
 * Phone vibration feedback (D-16 request: make the game feel real).
 *
 * Uses the Vibration API, which works on most Android browsers. iPhones and
 * desktops ignore it silently. Students can switch it off on the Profile
 * page; the choice is kept on this device only.
 */
export type HapticKind = 'tap' | 'step' | 'bump' | 'success' | 'error' | 'victory' | 'levelUp' | 'enter'

const patterns: Record<HapticKind, number | number[]> = {
  tap: 8,
  step: 4,
  bump: [30, 30, 30],
  success: [18, 40, 18],
  error: [70, 50, 70],
  victory: [30, 50, 30, 50, 140],
  levelUp: [40, 60, 40, 60, 40, 60, 200],
  enter: 25,
}

const KEY = 'eq-haptics'

export function hapticsSupported(): boolean {
  return typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function'
}

export function hapticsEnabled(): boolean {
  try {
    return localStorage.getItem(KEY) !== 'off'
  } catch {
    return true
  }
}

export function setHapticsEnabled(on: boolean) {
  try {
    localStorage.setItem(KEY, on ? 'on' : 'off')
  } catch {
    // Private mode: the choice lasts for this page only.
  }
}

let last = 0

/** Vibrate for an event. Very frequent calls (like steps) are thinned out. */
export function haptic(kind: HapticKind) {
  if (!hapticsSupported() || !hapticsEnabled()) return
  // Browsers only allow vibration after the person has tapped the page.
  const activation = (navigator as Navigator & { userActivation?: { hasBeenActive: boolean } }).userActivation
  if (activation && !activation.hasBeenActive) return
  const now = Date.now()
  if (kind === 'step' && now - last < 250) return
  last = now
  try {
    navigator.vibrate(patterns[kind])
  } catch {
    // Some browsers throw when the page is not focused; ignore.
  }
}

export const hapticPatterns = patterns
