import { useEffect, useMemo } from 'react'
import * as THREE from 'three'

/**
 * A text label drawn into a texture and shown as a sprite that always faces
 * the camera. Pure WebGL, so it needs no extra DOM nodes per place.
 */
export function Label({
  text,
  position,
  bg = 'rgba(15,23,42,0.82)',
  color = '#ffffff',
  height = 0.7,
  max = 34,
}: {
  text: string
  position: [number, number, number]
  bg?: string
  color?: string
  height?: number
  /** Longer text is cut with an ellipsis. */
  max?: number
}) {
  const { texture, aspect } = useMemo(() => {
    const scale = 2
    const font = `600 ${28 * scale}px Inter, system-ui, sans-serif`
    const c = document.createElement('canvas')
    const ctx = c.getContext('2d')
    const label = text.length > max ? `${text.slice(0, max - 1)}…` : text
    if (!ctx) return { texture: null, aspect: 1 }
    ctx.font = font
    const w = Math.ceil(ctx.measureText(label).width) + 32 * scale
    const h = 48 * scale
    c.width = w
    c.height = h
    ctx.font = font
    ctx.fillStyle = bg
    ctx.beginPath()
    ctx.roundRect(0, 0, w, h, 14 * scale)
    ctx.fill()
    ctx.fillStyle = color
    ctx.textBaseline = 'middle'
    ctx.textAlign = 'center'
    ctx.fillText(label, w / 2, h / 2 + 2)
    const t = new THREE.CanvasTexture(c)
    t.colorSpace = THREE.SRGBColorSpace
    t.anisotropy = 4
    return { texture: t, aspect: w / h }
  }, [text, bg, color, max])
  useEffect(() => () => texture?.dispose(), [texture])
  if (!texture) return null
  return (
    <sprite position={position} scale={[height * aspect, height, 1]} renderOrder={10}>
      <spriteMaterial map={texture} transparent depthWrite={false} />
    </sprite>
  )
}
