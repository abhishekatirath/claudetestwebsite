import { Crown, Flame, List, Map as MapIcon, Sparkles, Target, X } from 'lucide-react'
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, buttonClasses, ProgressBar, Skeleton, Spinner } from '@/components/ui'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { useBosses, useMissions, useProgress, useSubjectMap } from '@/lib/api/hooks'
import { useStartTest } from '@/features/tests/useStartTest'
import { Joystick } from './Joystick'
import { layoutWorld, type BossGate, type Place, type Region } from './layout'
import { hasWebGL, loadPos, prefersReducedMotion, savePos } from './webgl'
import { World2D } from './World2D'
import { WorldControls } from './controls'
import { EmotionDirector, expressionFor, takeTestResult, type Mood, type WorldEvent } from './emotions'
import { haptic } from '@/lib/haptics'

// three.js is only downloaded when the 3D world is opened.
const WorldScene = lazy(() => import('./WorldScene'))

type View = '3d' | 'list'

/** Days 33-38: the explorable world. Walk Oscar to a place to learn, practise or take a test. */
export function WorldRoute() {
  const map = useSubjectMap(DEFAULT_SUBJECT)
  const bosses = useBosses()
  const missions = useMissions()
  const progress = useProgress()
  const startTest = useStartTest()
  const webgl = useMemo(() => hasWebGL(), [])
  const reducedMotion = useMemo(() => prefersReducedMotion(), [])
  const [view, setView] = useState<View>(webgl ? '3d' : 'list')
  const [near, setNear] = useState<Place | BossGate | null>(null)
  const [open, setOpen] = useState<Place | BossGate | null>(null)
  const [region, setRegion] = useState<Region | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const layout = useMemo(() => (map.data ? layoutWorld(map.data) : null), [map.data])
  const beaten = useMemo(() => new Set(bosses.data?.items.map((b) => b.chapterId)), [bosses.data])
  const [controls] = useState(() => new WorldControls())
  const placed = useRef(false)
  // Back from a test: Oscar celebrates or encourages.
  const [backFromTest] = useState(() => takeTestResult())
  const [director] = useState(() => {
    const d = new EmotionDirector()
    if (backFromTest !== null) d.react({ kind: 'testResult', passed: backFromTest }, Date.now())
    return d
  })
  const [mood, setMood] = useState<Mood>(() => ({ ...director.mood }))
  const streak = progress.data?.currentStreak ?? 0

  // Oscar reacts to what happens in the world, with a matching vibration.
  const react = useCallback(
    (ev: WorldEvent) => {
      setMood({ ...director.react(ev, Date.now()) })
      if (ev.kind === 'enterRegion') haptic('enter')
      else if (ev.kind === 'nearPlace' || ev.kind === 'nearBoss') haptic('tap')
      else if (ev.kind === 'blocked') haptic('bump')
      else if (ev.kind === 'testResult') haptic(ev.passed ? 'victory' : 'error')
    },
    [director],
  )
  useEffect(() => {
    if (backFromTest !== null) haptic(backFromTest ? 'victory' : 'error')
  }, [backFromTest])
  // Moods wear off after a few seconds; long idle makes Oscar sleepy.
  useEffect(() => {
    const id = setInterval(() => {
      const m = director.tick(Date.now(), streak, controls.movedAt)
      setMood((cur) => (cur.emotion === m.emotion && cur.line === m.line ? cur : { ...m }))
    }, 700)
    return () => clearInterval(id)
  }, [director, streak, controls])
  const onNear = useCallback(
    (spot: Place | BossGate | null) => {
      setNear(spot)
      if (!spot) react({ kind: 'leaveSpot' })
      else if (spot.kind === 'boss') react({ kind: 'nearBoss', beaten: beaten.has(spot.chapter.id) })
      else react({ kind: 'nearPlace', name: spot.topic.name, mastery: spot.topic.mastery ?? 0 })
    },
    [react, beaten],
  )
  const onRegion = useCallback(
    (r: Region | null) => {
      setRegion(r)
      if (r && !r.locked) react({ kind: 'enterRegion', name: r.chapter.name, mastery: r.chapter.mastery ?? 0 })
    },
    [react],
  )

  // Put Oscar at the last position (or the start) once the world is known.
  useEffect(() => {
    if (!layout || placed.current) return
    placed.current = true
    controls.place(loadPos() ?? layout.start)
  }, [layout, controls])

  // Remember where Oscar was when leaving the page.
  useEffect(() => () => savePos(controls.pos), [controls])

  // Keyboard: WASD / arrows to walk, E or Enter to enter, Escape to close.
  useEffect(() => {
    if (view !== '3d') return
    const typing = (e: KeyboardEvent) => e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement
    const down = (e: KeyboardEvent) => {
      if (typing(e)) return
      const k = e.key.toLowerCase()
      if (k === 'escape') {
        setOpen(null)
        return
      }
      if ((k === 'e' || k === 'enter') && near && !open && e.target === document.body) {
        e.preventDefault()
        setOpen(near)
        return
      }
      if (['w', 'a', 's', 'd', 'arrowup', 'arrowdown', 'arrowleft', 'arrowright'].includes(k) && !open) {
        if (k.startsWith('arrow')) e.preventDefault()
        controls.press(k)
      }
    }
    const up = (e: KeyboardEvent) => controls.release(e.key.toLowerCase())
    const blur = () => controls.releaseAll()
    window.addEventListener('keydown', down)
    window.addEventListener('keyup', up)
    window.addEventListener('blur', blur)
    return () => {
      window.removeEventListener('keydown', down)
      window.removeEventListener('keyup', up)
      window.removeEventListener('blur', blur)
    }
  }, [view, near, open, controls])

  const onBlocked = useCallback(() => {
    setNotice('That region is still locked. Raise your mastery in the region before it to open the gate.')
    react({ kind: 'blocked' })
  }, [react])
  useEffect(() => {
    if (!notice) return
    const t = setTimeout(() => setNotice(null), 4000)
    return () => clearTimeout(t)
  }, [notice])

  if (map.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-10 w-64" />
        <Skeleton className="mt-6 h-[60vh]" />
      </PageContainer>
    )
  }
  if (map.error || !layout) {
    return (
      <PageContainer>
        <Alert tone="danger">Could not load the world. Please reload.</Alert>
      </PageContainer>
    )
  }

  const doneMissions = missions.data?.items.filter((m) => m.completed).length ?? 0
  const totalMissions = missions.data?.items.length ?? 0
  const p = progress.data

  const hud = (
    <div className="flex flex-wrap items-center gap-2 text-sm font-semibold">
      {p && (
        <span className="inline-flex items-center gap-1 rounded-full bg-surface/95 px-3 py-1.5 shadow ring-1 ring-line">
          <Sparkles className="h-4 w-4 text-xp-500" aria-hidden="true" /> Lv {p.level} · {p.totalXp} XP
        </span>
      )}
      {p && (
        <span className="inline-flex items-center gap-1 rounded-full bg-surface/95 px-3 py-1.5 shadow ring-1 ring-line">
          <Flame className="h-4 w-4 text-danger-600" aria-hidden="true" /> {p.currentStreak}-day streak
        </span>
      )}
      {view === '3d' && (
        <span className="inline-flex items-center gap-1 rounded-full bg-surface/95 px-3 py-1.5 shadow ring-1 ring-line">
          <span aria-hidden="true">{expressionFor(mood.emotion).emoji}</span> Oscar: {expressionFor(mood.emotion).label}
        </span>
      )}
      <Link to="/app/missions" className="inline-flex items-center gap-1 rounded-full bg-surface/95 px-3 py-1.5 shadow ring-1 ring-line hover:bg-surface-sunken">
        <Target className="h-4 w-4 text-brand-600" aria-hidden="true" /> Missions {doneMissions}/{totalMissions}
      </Link>
    </div>
  )

  const viewToggle = (
    <div className="inline-flex rounded-lg bg-surface p-1 shadow ring-1 ring-line" role="group" aria-label="World view">
      <button
        type="button"
        aria-pressed={view === '3d'}
        disabled={!webgl}
        onClick={() => setView('3d')}
        className={`inline-flex min-h-9 items-center gap-1 rounded-md px-3 text-sm font-medium ${view === '3d' ? 'bg-brand-600 text-white' : ''} disabled:opacity-50`}
      >
        <MapIcon className="h-4 w-4" aria-hidden="true" /> 3D world
      </button>
      <button
        type="button"
        aria-pressed={view === 'list'}
        onClick={() => setView('list')}
        className={`inline-flex min-h-9 items-center gap-1 rounded-md px-3 text-sm font-medium ${view === 'list' ? 'bg-brand-600 text-white' : ''}`}
      >
        <List className="h-4 w-4" aria-hidden="true" /> List
      </button>
    </div>
  )

  if (view === 'list') {
    return (
      <PageContainer>
        <PageHeader title="The world" description="Every region and place in the world, as a list." actions={viewToggle} />
        {!webgl && (
          <div className="mt-4">
            <Alert tone="info">This device cannot show the 3D world, so you are seeing the list view. Everything works the same.</Alert>
          </div>
        )}
        <div className="mt-4">{hud}</div>
        {startTest.error && (
          <div className="mt-4">
            <Alert tone="warning">{startTest.error.message}</Alert>
          </div>
        )}
        <div className="mt-6">
          <World2D layout={layout} beaten={beaten} onBoss={(id) => startTest.mutate({ chapterId: id })} busy={startTest.isPending} />
        </div>
      </PageContainer>
    )
  }

  return (
    <div className="relative h-[calc(100dvh-8.5rem)] min-h-[420px] overflow-hidden bg-[#cfe6fb] lg:h-[calc(100dvh-4rem)]">
      <p className="sr-only" aria-live="polite">
        {mood.line ? `Oscar says: ${mood.line}` : ''}
      </p>
      <p className="sr-only">
        3D world. Move Oscar with W A S D or the arrow keys, or tap the ground. Press E near a place to enter. Screen reader users can switch to the list view.
      </p>
      <Suspense
        fallback={
          <div className="flex h-full items-center justify-center gap-2 text-ink-muted">
            <Spinner /> Loading the world…
          </div>
        }
      >
        <WorldScene
          layout={layout}
          controls={controls}
          beaten={beaten}
          reducedMotion={reducedMotion}
          onNear={onNear}
          onRegion={onRegion}
          onBlocked={onBlocked}
          mood={mood}
          regionId={region?.chapter.id ?? null}
          nearId={near?.id ?? null}
        />
      </Suspense>

      <div className="pointer-events-none absolute inset-x-0 top-0 flex flex-wrap items-start justify-between gap-2 p-3">
        <div className="pointer-events-auto">{hud}</div>
        <div className="pointer-events-auto">{viewToggle}</div>
      </div>
      {region && (
        <div className="pointer-events-none absolute top-16 left-3 hidden rounded-lg bg-ink/75 sm:block px-3 py-1.5 text-sm text-white">
          {region.chapter.name} · mastery {Math.round((region.chapter.mastery ?? 0) * 100)}%
        </div>
      )}
      {notice && (
        <div role="status" className="absolute inset-x-3 top-28 mx-auto max-w-md rounded-lg bg-warning-50 p-3 text-sm text-warning-700 shadow ring-1 ring-xp-400/40">
          {notice}
        </div>
      )}

      {near && !open && (
        <div className="absolute inset-x-0 bottom-40 flex justify-center px-3 sm:bottom-8">
          <Button size="lg" variant={near.kind === 'boss' ? 'reward' : 'primary'} onClick={() => setOpen(near)} className="shadow-lg">
            {near.kind === 'boss' ? <Crown className="h-5 w-5" aria-hidden="true" /> : null}
            Enter {near.kind === 'boss' ? 'the boss gate' : near.topic.name}
            <kbd className="ml-2 hidden rounded bg-white/25 px-1.5 text-xs sm:inline">E</kbd>
          </Button>
        </div>
      )}

      <div className="absolute bottom-6 left-6 sm:hidden">
        <Joystick onMove={(v) => controls.setJoy(v)} />
      </div>
      <p className="pointer-events-none absolute right-3 bottom-3 hidden rounded bg-surface/85 px-2 py-1 text-xs text-ink-muted sm:block">
        Move: W A S D / arrows or click the ground · Enter a place: E
      </p>

      {open && (
        <PlacePanel
          spot={open}
          beaten={open.kind === 'boss' && beaten.has(open.chapter.id)}
          onClose={() => setOpen(null)}
          onTest={(t) => {
            savePos(controls.pos)
            startTest.mutate(t)
          }}
          busy={startTest.isPending}
          error={startTest.error?.message}
        />
      )}
    </div>
  )
}

function PlacePanel({
  spot,
  beaten,
  onClose,
  onTest,
  busy,
  error,
}: {
  spot: Place | BossGate
  beaten: boolean
  onClose: () => void
  onTest: (t: { topicId: string } | { chapterId: string }) => void
  busy: boolean
  error?: string
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => ref.current?.focus(), [])
  const title = spot.kind === 'boss' ? `Boss of ${spot.chapter.name}` : spot.topic.name
  return (
    <div className="absolute inset-x-0 bottom-0 z-20 flex justify-center p-3 sm:inset-y-0 sm:right-0 sm:left-auto sm:w-96 sm:items-center">
      <div ref={ref} role="dialog" aria-label={title} tabIndex={-1} className="w-full rounded-2xl bg-surface p-5 shadow-xl ring-1 ring-line outline-none">
        <div className="flex items-start justify-between gap-2">
          <h2 className="text-xl font-semibold">{title}</h2>
          <button type="button" className="rounded p-2 hover:bg-surface-sunken" onClick={onClose} aria-label="Close">
            <X className="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
        {spot.kind === 'topic' ? (
          <>
            <p className="mt-1 text-sm text-ink-muted">{spot.chapter.name}</p>
            <ProgressBar
              className="mt-4"
              value={Math.round((spot.topic.mastery ?? 0) * 100)}
              label="Mastery"
              valueText={`${Math.round((spot.topic.mastery ?? 0) * 100)}%`}
              tone="success"
            />
            <div className="mt-5 grid gap-2">
              <Link to={`/app/topics/${spot.topic.id}`} className={buttonClasses('secondary')}>
                Lessons and topic page
              </Link>
              <Link to={`/app/practice/${spot.topic.id}`} className={buttonClasses('primary')}>
                Practise here
              </Link>
              <Button variant="secondary" loading={busy} onClick={() => onTest({ topicId: spot.topic.id })}>
                Timed topic test
              </Button>
            </div>
          </>
        ) : (
          <>
            <p className="mt-2 text-sm text-ink-muted">
              A timed challenge with questions from the whole region. Score at least 60% to defeat the boss.
            </p>
            {beaten && (
              <p className="mt-3">
                <Badge tone="success">Already defeated. You can challenge it again for practice.</Badge>
              </p>
            )}
            <Button className="mt-5 w-full" variant="reward" loading={busy} onClick={() => onTest({ chapterId: spot.chapter.id })}>
              <Crown className="h-4 w-4" aria-hidden="true" /> Challenge the boss
            </Button>
          </>
        )}
        {error && (
          <p role="alert" className="mt-3 text-sm text-danger-700">
            {error}
          </p>
        )}
      </div>
    </div>
  )
}
