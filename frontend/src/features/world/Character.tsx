import { useFrame } from '@react-three/fiber'
import { useMemo, useRef } from 'react'
import * as THREE from 'three'
import { expressionFor, type Emotion, type Expression } from './emotions'
import { Label } from './Label'

export type Palette = { body: string; skin: string; hat: string; pack?: string }
export type HatStyle = 'explorer' | 'helmet' | 'horns'

type Props = {
  emotion: Emotion
  palette: Palette
  hat?: HatStyle
  reducedMotion: boolean
  /** Short line shown in a speech bubble above the head. */
  speech?: string | null
  scale?: number
  /** Arm gesture that overrides the emotion's own (e.g. a wave hello). */
  gesture?: Expression['arms']
}

const HEAD_Y = 1.95
const HEAD_R = 0.42

/**
 * An original character built from simple shapes, with a face that shows
 * emotions: eyes (with blinking), eyebrows, mouth, blush, sweat, tears,
 * sparkles or dizzy stars, plus arm poses, head tilt and little jumps.
 * Motion is skipped when the student prefers reduced motion.
 */
export function Character({ emotion, palette, hat = 'explorer', reducedMotion, speech, scale = 1, gesture }: Props) {
  const ex = gesture ? { ...expressionFor(emotion), arms: gesture } : expressionFor(emotion)
  const root = useRef<THREE.Group>(null)
  const upper = useRef<THREE.Group>(null)
  const head = useRef<THREE.Group>(null)
  const eyes = useRef<THREE.Group>(null)
  const armL = useRef<THREE.Group>(null)
  const armR = useRef<THREE.Group>(null)
  const orbit = useRef<THREE.Group>(null)
  const clock = useRef({ t: 0, nextBlink: 2.5, blink: 0 })

  // Mouth: a curved tube (smile or frown) or a round open mouth.
  const mouth = useMemo(() => {
    if (ex.mouthOpen) return new THREE.CircleGeometry(ex.mouthWidth * 0.45, 16)
    const w = ex.mouthWidth
    const curve = new THREE.QuadraticBezierCurve3(
      new THREE.Vector3(-w, 0, 0),
      new THREE.Vector3(0, -2 * ex.mouthCurve, 0),
      new THREE.Vector3(w, 0, 0),
    )
    return new THREE.TubeGeometry(curve, 12, 0.022, 6, false)
  }, [ex.mouthOpen, ex.mouthWidth, ex.mouthCurve])

  const pose = useMemo(() => {
    // Angle out from the body (right arm +, left arm -) and forward swing.
    switch (ex.arms) {
      case 'cheer':
        return { l: 2.7, r: 2.7, fl: 0, fr: 0 }
      case 'wave':
        return { l: 0.12, r: 2.5, fl: 0, fr: 0 }
      case 'hips':
        return { l: 0.75, r: 0.75, fl: 0.25, fr: 0.25 }
      case 'droop':
        return { l: 0.04, r: 0.04, fl: -0.25, fr: -0.25 }
      case 'think':
        return { l: 0.12, r: 0.45, fl: 0, fr: -1.35 }
      default:
        return { l: 0.12, r: 0.12, fl: 0, fr: 0 }
    }
  }, [ex.arms])

  useFrame((_, dt) => {
    const c = clock.current
    c.t += dt
    // Blink every few seconds (eyes closed for ~0.12 s).
    if (c.t > c.nextBlink) {
      c.blink = 0.12
      c.nextBlink = c.t + 2.5 + Math.random() * 3.5
    }
    c.blink = Math.max(0, c.blink - dt)
    if (eyes.current) eyes.current.scale.y = c.blink > 0 ? 0.1 : ex.eyeScale
    if (reducedMotion) {
      if (root.current) root.current.position.y = 0
      if (armR.current) armR.current.rotation.z = pose.r
      return
    }
    if (root.current) root.current.position.y = ex.bounce > 0 ? Math.abs(Math.sin(c.t * 6)) * ex.bounce : 0
    if (armR.current) armR.current.rotation.z = pose.r + (ex.arms === 'wave' || ex.arms === 'cheer' ? Math.sin(c.t * 8) * 0.25 : 0)
    if (armL.current && ex.arms === 'cheer') armL.current.rotation.z = -pose.l - Math.sin(c.t * 8) * 0.25
    if (orbit.current) orbit.current.rotation.y += dt * 2.5
  })

  return (
    <group scale={scale}>
      <group ref={root}>
        <group ref={upper} rotation-x={ex.slump}>
          {/* Body */}
          <mesh position={[0, 0.9, 0]}>
            <capsuleGeometry args={[0.45, 0.8, 4, 12]} />
            <meshLambertMaterial color={palette.body} />
          </mesh>
          {palette.pack && (
            <mesh position={[0, 1.1, -0.5]}>
              <boxGeometry args={[0.6, 0.7, 0.3]} />
              <meshLambertMaterial color={palette.pack} />
            </mesh>
          )}
          {/* Arms pivot at the shoulders. */}
          <group ref={armL} position={[-0.5, 1.45, 0]} rotation={[pose.fl, 0, -pose.l]}>
            <mesh position={[0, -0.38, 0]}>
              <capsuleGeometry args={[0.12, 0.5, 4, 8]} />
              <meshLambertMaterial color={palette.body} />
            </mesh>
            <mesh position={[0, -0.72, 0]}>
              <sphereGeometry args={[0.13, 10, 8]} />
              <meshLambertMaterial color={palette.skin} />
            </mesh>
          </group>
          <group ref={armR} position={[0.5, 1.45, 0]} rotation={[pose.fr, 0, pose.r]}>
            <mesh position={[0, -0.38, 0]}>
              <capsuleGeometry args={[0.12, 0.5, 4, 8]} />
              <meshLambertMaterial color={palette.body} />
            </mesh>
            <mesh position={[0, -0.72, 0]}>
              <sphereGeometry args={[0.13, 10, 8]} />
              <meshLambertMaterial color={palette.skin} />
            </mesh>
          </group>
          {/* Head with the face on the +z side. */}
          <group ref={head} position={[0, HEAD_Y, 0]} rotation-z={ex.headTilt}>
            <mesh>
              <sphereGeometry args={[HEAD_R, 24, 18]} />
              <meshLambertMaterial color={palette.skin} />
            </mesh>
            <Hat style={hat} color={palette.hat} />
            <group ref={eyes} position={[0, 0.05, 0]}>
              {[-0.14, 0.14].map((x) => (
                <group key={x} position={[x, 0, HEAD_R * 0.9]}>
                  <mesh scale={[1, 1.25, 0.6]}>
                    <sphereGeometry args={[0.075, 12, 10]} />
                    <meshBasicMaterial color="#ffffff" />
                  </mesh>
                  <mesh position={[0, 0, 0.04]}>
                    <sphereGeometry args={[0.045, 10, 8]} />
                    <meshBasicMaterial color="#0f172a" />
                  </mesh>
                  <mesh position={[0.015, 0.02, 0.075]}>
                    <sphereGeometry args={[0.012, 6, 6]} />
                    <meshBasicMaterial color="#ffffff" />
                  </mesh>
                </group>
              ))}
            </group>
            {/* Eyebrows: + tilt raises the inner ends. */}
            {[-1, 1].map((side) => (
              <mesh key={side} position={[side * 0.15, 0.2 + ex.browLift, HEAD_R * 0.93]} rotation-z={-side * ex.browTilt}>
                <boxGeometry args={[0.14, 0.03, 0.02]} />
                <meshBasicMaterial color="#3b2a1a" />
              </mesh>
            ))}
            <mesh geometry={mouth} position={[0, -0.16, HEAD_R * 0.95]}>
              <meshBasicMaterial color={ex.mouthOpen ? '#4a1d1d' : '#3b1f1f'} />
            </mesh>
            {ex.blush &&
              [-0.25, 0.25].map((x) => (
                <mesh key={x} position={[x, -0.07, HEAD_R * 0.84]}>
                  <circleGeometry args={[0.06, 12]} />
                  <meshBasicMaterial color="#f28b9b" transparent opacity={0.7} />
                </mesh>
              ))}
            {ex.sweat && (
              <mesh position={[0.36, 0.2, 0.18]}>
                <sphereGeometry args={[0.06, 10, 8]} />
                <meshBasicMaterial color="#8fd3ff" />
              </mesh>
            )}
            {ex.tear && (
              <mesh position={[-0.14, -0.08, HEAD_R * 0.95]} scale={[1, 1.4, 1]}>
                <sphereGeometry args={[0.035, 8, 8]} />
                <meshBasicMaterial color="#5bb8ff" />
              </mesh>
            )}
          </group>
          {(ex.sparkle || ex.dizzy) && (
            <group ref={orbit} position={[0, HEAD_Y + (ex.dizzy ? 0.6 : 0.2), 0]}>
              {[0, 1, 2].map((i) => (
                <mesh key={i} position={[Math.cos((i * Math.PI * 2) / 3) * 0.65, 0, Math.sin((i * Math.PI * 2) / 3) * 0.65]}>
                  <octahedronGeometry args={[ex.dizzy ? 0.09 : 0.07]} />
                  <meshBasicMaterial color={ex.dizzy ? '#facc15' : '#fde047'} />
                </mesh>
              ))}
            </group>
          )}
        </group>
      </group>
      {speech && <Label text={speech} position={[0, 3.25, 0]} height={0.5} bg="rgba(255,255,255,0.95)" color="#0f172a" max={44} />}
      <mesh rotation-x={-Math.PI / 2} position={[0, 0.04, 0]}>
        <circleGeometry args={[0.6, 20]} />
        <meshBasicMaterial color="#000000" transparent opacity={0.18} />
      </mesh>
    </group>
  )
}

function Hat({ style, color }: { style: HatStyle; color: string }) {
  if (style === 'horns') {
    return (
      <>
        {[-0.22, 0.22].map((x) => (
          <mesh key={x} position={[x, 0.38, 0]} rotation-z={-x * 1.5}>
            <coneGeometry args={[0.08, 0.32, 8]} />
            <meshLambertMaterial color={color} />
          </mesh>
        ))}
      </>
    )
  }
  if (style === 'helmet') {
    // A site safety helmet.
    return (
      <>
        <mesh position={[0, 0.16, 0]}>
          <sphereGeometry args={[0.45, 18, 10, 0, Math.PI * 2, 0, Math.PI / 2]} />
          <meshLambertMaterial color={color} />
        </mesh>
        <mesh position={[0, 0.17, 0.12]}>
          <cylinderGeometry args={[0.55, 0.55, 0.04, 18, 1, false, -Math.PI / 2, Math.PI]} />
          <meshLambertMaterial color={color} />
        </mesh>
      </>
    )
  }
  return (
    <>
      <mesh position={[0, 0.3, 0]}>
        <cylinderGeometry args={[0.5, 0.5, 0.15, 16]} />
        <meshLambertMaterial color={color} />
      </mesh>
      <mesh position={[0, 0.43, 0]}>
        <sphereGeometry args={[0.36, 16, 8, 0, Math.PI * 2, 0, Math.PI / 2]} />
        <meshLambertMaterial color={color} />
      </mesh>
    </>
  )
}
