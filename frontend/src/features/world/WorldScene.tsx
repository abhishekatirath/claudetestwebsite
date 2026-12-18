import { Canvas, useFrame, useThree, type ThreeEvent } from '@react-three/fiber'
import { useMemo, useRef } from 'react'
import * as THREE from 'three'
import { nearestSpot, regionAt, type BossGate, type Place, type Region, type Vec, type WorldLayout } from './layout'
import type { WorldControls } from './controls'
import { Character } from './Character'
import { bossEmotion, mentorEmotion, type Mood } from './emotions'
import { Label } from './Label'

type Props = {
  layout: WorldLayout
  controls: WorldControls
  beaten: Set<string>
  reducedMotion: boolean
  onNear: (spot: Place | BossGate | null) => void
  onRegion: (r: Region | null) => void
  onBlocked: () => void
  /** Oscar's current emotion and speech line. */
  mood: Mood
  /** Region Oscar is in and the spot Oscar is next to (for the other characters' moods). */
  regionId: string | null
  nearId: string | null
}

/**
 * Days 33-38: the 3D world. Everything is built from simple shapes (no
 * downloaded models), so it loads fast and looks the same everywhere.
 * Pixel ratio is capped for phones; nothing renders while the tab is hidden.
 */
export default function WorldScene(props: Props) {
  return (
    <Canvas
      dpr={[1, 1.5]}
      gl={{ antialias: true, powerPreference: 'low-power' }}
      camera={{ position: [0, 14, 14], fov: 50, near: 0.5, far: 300 }}
      aria-hidden="true"
    >
      <color attach="background" args={['#cfe6fb']} />
      <fog attach="fog" args={['#cfe6fb', 45, 110]} />
      <hemisphereLight args={['#ffffff', '#8aa37a', 1.1]} />
      <directionalLight position={[10, 20, 8]} intensity={1.3} />
      <Ground layout={props.layout} controls={props.controls} />
      {props.layout.regions.map((r) => (
        <RegionMesh
          key={r.chapter.id}
          region={r}
          beaten={props.beaten.has(r.chapter.id)}
          controls={props.controls}
          oscarHere={props.regionId === r.chapter.id}
          bossNear={props.nearId === r.boss.id}
          reducedMotion={props.reducedMotion}
        />
      ))}
      <Paths layout={props.layout} />
      <Oscar {...props} />
    </Canvas>
  )
}

function Ground({ layout, controls }: { layout: WorldLayout; controls: WorldControls }) {
  const { min, max } = layout.bounds
  const w = max.x - min.x + 40
  const d = max.z - min.z + 40
  const onDown = (e: ThreeEvent<PointerEvent>) => {
    e.stopPropagation()
    controls.walkTo({ x: e.point.x, z: e.point.z })
  }
  return (
    <mesh rotation-x={-Math.PI / 2} position={[(min.x + max.x) / 2, 0, (min.z + max.z) / 2]} onPointerDown={onDown}>
      <planeGeometry args={[w, d]} />
      <meshLambertMaterial color="#9cc58a" />
    </mesh>
  )
}

function Paths({ layout }: { layout: WorldLayout }) {
  const segs = layout.regions.slice(1).map((r, i) => {
    const a = layout.regions[i]!.center
    const b = r.center
    const len = Math.hypot(b.x - a.x, b.z - a.z)
    const angle = Math.atan2(b.x - a.x, b.z - a.z)
    return { key: r.chapter.id, x: (a.x + b.x) / 2, z: (a.z + b.z) / 2, len, angle }
  })
  return (
    <>
      {segs.map((s) => (
        <mesh key={s.key} position={[s.x, 0.02, s.z]} rotation={[-Math.PI / 2, 0, s.angle]}>
          <planeGeometry args={[2.2, s.len]} />
          <meshLambertMaterial color="#d9c49a" />
        </mesh>
      ))}
    </>
  )
}

const masteryColor = (m: number) => new THREE.Color('#9aa4b2').lerp(new THREE.Color('#19a35b'), Math.min(1, Math.max(0, m)))

type RegionProps = { region: Region; beaten: boolean; controls: WorldControls; oscarHere: boolean; bossNear: boolean; reducedMotion: boolean }

function RegionMesh({ region, beaten, controls, oscarHere, bossNear, reducedMotion }: RegionProps) {
  const { center, radius, locked, chapter } = region
  const walkTo = (p: Vec) => (e: ThreeEvent<PointerEvent>) => {
    e.stopPropagation()
    controls.walkTo({ x: p.x, z: p.z + 1.2 })
  }
  return (
    <group>
      <mesh rotation-x={-Math.PI / 2} position={[center.x, 0.03, center.z]} onPointerDown={walkTo(center)}>
        <circleGeometry args={[radius, 48]} />
        <meshLambertMaterial color={locked ? '#b7bcc4' : '#b9dca2'} />
      </mesh>
      <Label
        text={`${locked ? 'Locked: ' : ''}${chapter.name}`}
        position={[center.x, 1, center.z + radius + 1.2]}
        bg="rgba(255,255,255,0.92)"
        color="#0f172a"
        height={1.1}
      />
      {locked ? (
        <mesh position={[center.x, 2.5, center.z]}>
          <sphereGeometry args={[radius, 24, 12, 0, Math.PI * 2, 0, Math.PI / 2]} />
          <meshLambertMaterial color="#8a93a3" transparent opacity={0.35} />
        </mesh>
      ) : (
        <>
          {region.places.map((p) => (
            <group key={p.id} position={[p.pos.x, 0, p.pos.z]} onPointerDown={walkTo(p.pos)}>
              <mesh position={[0, 0.6, 0]}>
                <cylinderGeometry args={[0.9, 1, 1.2, 8]} />
                <meshLambertMaterial color={masteryColor(p.topic.mastery ?? 0)} />
              </mesh>
              <mesh position={[0, 1.6, 0]}>
                <coneGeometry args={[1.2, 0.9, 8]} />
                <meshLambertMaterial color="#c2574a" />
              </mesh>
              {(p.topic.mastery ?? 0) >= 0.8 && (
                <mesh position={[0.9, 2.4, 0]}>
                  <boxGeometry args={[0.6, 0.4, 0.05]} />
                  <meshLambertMaterial color="#f2b632" />
                </mesh>
              )}
              <Label text={p.topic.name} position={[0, 2.7, 0]} height={0.55} />
            </group>
          ))}
          <group position={[region.boss.pos.x, 0, region.boss.pos.z]} onPointerDown={walkTo(region.boss.pos)}>
            {[-1.6, 1.6].map((x) => (
              <mesh key={x} position={[x, 1.6, 0]}>
                <boxGeometry args={[0.6, 3.2, 0.6]} />
                <meshLambertMaterial color={beaten ? '#19a35b' : '#7a2e2e'} />
              </mesh>
            ))}
            <mesh position={[0, 3.4, 0]}>
              <boxGeometry args={[4, 0.5, 0.7]} />
              <meshLambertMaterial color={beaten ? '#19a35b' : '#7a2e2e'} />
            </mesh>
            <Label text={beaten ? 'Boss defeated' : 'Region boss'} position={[0, 4.3, 0]} height={0.55} bg={beaten ? 'rgba(19,138,74,0.9)' : 'rgba(161,29,29,0.9)'} />
            {/* The boss guardian stands in the gate: fierce, or dizzy once beaten. */}
            <group position={[0, 0, 0.4]}>
              <Character
                emotion={bossEmotion(beaten, bossNear)}
                palette={{ body: '#5b2130', skin: '#8e6bb8', hat: '#f1e3c4' }}
                hat="horns"
                reducedMotion={reducedMotion}
                speech={bossNear && !beaten ? 'Think you are ready?' : null}
                scale={1.15}
              />
            </group>
          </group>
          {/* A site mentor greets Oscar in each open region. */}
          <Mentor
            pos={{ x: center.x - 2.2, z: center.z + 1.5 }}
            controls={controls}
            emotion={mentorEmotion(oscarHere, chapter.mastery ?? 0)}
            reducedMotion={reducedMotion}
            speech={oscarHere ? ((chapter.mastery ?? 0) >= 0.8 ? 'Well done here!' : 'Visit a hut to learn.') : null}
          />
        </>
      )}
    </group>
  )
}

const OFFSET = new THREE.Vector3(0, 19, 15)

function Oscar({ layout, controls, reducedMotion, onNear, onRegion, onBlocked, mood }: Props) {
  const group = useRef<THREE.Group>(null)
  const body = useRef<THREE.Group>(null)
  const { camera } = useThree()
  const last = useRef<{ spot: string | null; region: string | null; blockedAt: number }>({ spot: '?', region: '?', blockedAt: 0 })
  const tmp = useMemo(() => new THREE.Vector3(), [])
  const t = useRef(0)

  useFrame((_, dt) => {
    const g = group.current
    if (!g) return
    const { prev, pos, blocked, moving } = controls.tick(layout, dt)
    if (moving) g.rotation.y = Math.atan2(pos.x - prev.x, pos.z - prev.z)
    if (blocked) {
      const now = performance.now()
      if (now - last.current.blockedAt > 2500) {
        last.current.blockedAt = now
        onBlocked()
      }
    }
    g.position.set(pos.x, 0, pos.z)
    // Walking bob (off with reduced motion).
    t.current += moving && !reducedMotion ? dt * 10 : 0
    if (body.current) body.current.position.y = moving && !reducedMotion ? Math.abs(Math.sin(t.current)) * 0.15 : 0
    // Follow camera.
    tmp.set(pos.x + OFFSET.x, OFFSET.y, pos.z + OFFSET.z)
    if (reducedMotion) camera.position.copy(tmp)
    else camera.position.lerp(tmp, 1 - Math.pow(0.001, dt))
    camera.lookAt(pos.x, 0.5, pos.z)

    const spot = nearestSpot(layout, pos)
    const sid = spot?.id ?? null
    if (sid !== last.current.spot) {
      last.current.spot = sid
      onNear(spot)
    }
    const region = regionAt(layout, pos)
    const rid = region?.chapter.id ?? null
    if (rid !== last.current.region) {
      last.current.region = rid
      onRegion(region)
    }
  })

  return (
    <group ref={group}>
      <group ref={body}>
        <Character
          emotion={mood.emotion}
          palette={{ body: '#2554c0', skin: '#f1c27d', hat: '#f2b632', pack: '#c2574a' }}
          reducedMotion={reducedMotion}
          speech={mood.line}
        />
      </group>
    </group>
  )
}

function Mentor({ pos, controls, emotion, reducedMotion, speech }: { pos: Vec; controls: WorldControls; emotion: Mood['emotion']; reducedMotion: boolean; speech: string | null }) {
  const g = useRef<THREE.Group>(null)
  // Turn to face Oscar.
  useFrame(() => {
    if (!g.current) return
    const o = controls.pos
    g.current.rotation.y = Math.atan2(o.x - pos.x, o.z - pos.z)
  })
  return (
    <group ref={g} position={[pos.x, 0, pos.z]}>
      <Character
        emotion={emotion}
        gesture={emotion === 'happy' ? 'wave' : undefined}
        palette={{ body: '#2f7d4f', skin: '#c68642', hat: '#ffffff' }}
        hat="helmet"
        reducedMotion={reducedMotion}
        speech={speech}
        scale={0.95}
      />
    </group>
  )
}
