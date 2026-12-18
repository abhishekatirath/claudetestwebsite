import type { Vec, WorldLayout } from './layout'
import { keysToInput, step, towards } from './movement'

/**
 * Mutable movement state shared by the keyboard, joystick, taps and the
 * render loop. Kept outside React state so walking does not re-render pages.
 */
export class WorldControls {
  keys = new Set<string>()
  joy = { x: 0, z: 0 }
  target: Vec | null = null
  pos: Vec = { x: 0, z: 0 }
  /** When Oscar last moved (ms since epoch), for the sleepy mood. */
  movedAt = 0

  place(p: Vec) {
    this.pos = p
    this.target = null
  }

  walkTo(p: Vec) {
    this.target = p
  }

  setJoy(v: { x: number; z: number }) {
    this.joy = v
  }

  press(key: string) {
    this.keys.add(key)
  }

  release(key: string) {
    this.keys.delete(key)
  }

  releaseAll() {
    this.keys.clear()
  }

  /** One frame of movement. Keyboard beats joystick beats tap-to-walk. */
  tick(layout: WorldLayout, dt: number) {
    let input = keysToInput(this.keys)
    if (input.x === 0 && input.z === 0) input = this.joy
    if (input.x !== 0 || input.z !== 0) this.target = null
    else input = towards(this.pos, this.target)
    const prev = this.pos
    const { pos, blocked } = step(layout, prev, input, dt)
    if (blocked) this.target = null
    this.pos = pos
    const moving = pos.x !== prev.x || pos.z !== prev.z
    if (moving) this.movedAt = Date.now()
    return { prev, pos, blocked, moving }
  }
}
