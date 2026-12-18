import type { Vec, WorldLayout } from './layout'

export type Input = { x: number; z: number } // -1..1 each, screen-relative (z<0 = forward/up)

export const SPEED = 7 // metres per second

/**
 * Day 33: moves Oscar one frame. Locked regions are solid (Oscar is gently
 * pushed back to their edge) and the world has edges.
 */
export function step(layout: WorldLayout, pos: Vec, input: Input, dt: number, speed = SPEED): { pos: Vec; blocked: boolean } {
  const len = Math.hypot(input.x, input.z)
  if (len < 0.05) return { pos, blocked: false }
  const k = (Math.min(1, len) * speed * Math.min(dt, 0.1)) / len
  let next = { x: pos.x + input.x * k, z: pos.z + input.z * k }
  let blocked = false
  for (const r of layout.regions) {
    if (!r.locked) continue
    const edge = r.radius + 0.5
    const dx = next.x - r.center.x
    const dz = next.z - r.center.z
    const d = Math.hypot(dx, dz)
    if (d < edge) {
      blocked = true
      const s = d === 0 ? 0 : edge / d
      next = d === 0 ? { x: r.center.x + edge, z: r.center.z } : { x: r.center.x + dx * s, z: r.center.z + dz * s }
    }
  }
  const { min, max } = layout.bounds
  next = { x: clamp(next.x, min.x, max.x), z: clamp(next.z, min.z, max.z) }
  return { pos: next, blocked }
}

/** Direction towards a target, or zero when close enough (tap/click to walk). */
export function towards(pos: Vec, target: Vec | null, stopAt = 0.3): Input {
  if (!target) return { x: 0, z: 0 }
  const dx = target.x - pos.x
  const dz = target.z - pos.z
  const d = Math.hypot(dx, dz)
  if (d < stopAt) return { x: 0, z: 0 }
  return { x: dx / d, z: dz / d }
}

/** Keyboard state to an input vector (WASD and arrow keys). */
export function keysToInput(keys: Set<string>): Input {
  const x = (keys.has('d') || keys.has('arrowright') ? 1 : 0) - (keys.has('a') || keys.has('arrowleft') ? 1 : 0)
  const z = (keys.has('s') || keys.has('arrowdown') ? 1 : 0) - (keys.has('w') || keys.has('arrowup') ? 1 : 0)
  return { x, z }
}

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))
