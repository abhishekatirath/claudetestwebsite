import { useRef, useState } from 'react'

/** Day 38: on-screen joystick for phones and tablets. */
export function Joystick({ onMove }: { onMove: (v: { x: number; z: number }) => void }) {
  const base = useRef<HTMLDivElement>(null)
  const [knob, setKnob] = useState({ x: 0, y: 0 })
  const R = 44
  const update = (e: React.PointerEvent) => {
    const b = base.current?.getBoundingClientRect()
    if (!b) return
    let dx = e.clientX - (b.left + b.width / 2)
    let dy = e.clientY - (b.top + b.height / 2)
    const d = Math.hypot(dx, dy)
    if (d > R) {
      dx = (dx / d) * R
      dy = (dy / d) * R
    }
    setKnob({ x: dx, y: dy })
    onMove({ x: dx / R, z: dy / R })
  }
  const end = () => {
    setKnob({ x: 0, y: 0 })
    onMove({ x: 0, z: 0 })
  }
  return (
    <div
      ref={base}
      role="presentation"
      className="relative h-32 w-32 touch-none rounded-full bg-ink/25 ring-2 ring-white/60 select-none"
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId)
        update(e)
      }}
      onPointerMove={(e) => e.buttons && update(e)}
      onPointerUp={end}
      onPointerCancel={end}
    >
      <div
        className="absolute top-1/2 left-1/2 h-14 w-14 rounded-full bg-white/90 shadow"
        style={{ transform: `translate(calc(-50% + ${knob.x}px), calc(-50% + ${knob.y}px))` }}
      />
    </div>
  )
}
