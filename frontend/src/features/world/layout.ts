import type { ChapterNode, SubjectMap, TopicNode } from '@/lib/api/types'

/** Plain 2D vector on the ground plane (x, z). */
export type Vec = { x: number; z: number }

export type Place = {
  kind: 'topic'
  id: string
  topic: TopicNode
  chapter: ChapterNode
  pos: Vec
}

export type BossGate = {
  kind: 'boss'
  id: string
  chapter: ChapterNode
  pos: Vec
}

export type Region = {
  chapter: ChapterNode
  center: Vec
  radius: number
  locked: boolean
  places: Place[]
  boss: BossGate
}

export type WorldLayout = { regions: Region[]; start: Vec; bounds: { min: Vec; max: Vec } }

export const REGION_RADIUS = 10
const SPACING = 28
const PER_ROW = 4

/**
 * Day 34: lays out the subject map as a walkable world. Each chapter is a
 * region on a winding path (left to right, then right to left), its topics
 * are places on a ring, and its boss guards the way to the next region.
 * Pure function so it is easy to test and the same on every device.
 */
export function layoutWorld(map: SubjectMap): WorldLayout {
  const regions = map.chapters.map((chapter, i): Region => {
    const row = Math.floor(i / PER_ROW)
    const col = row % 2 === 0 ? i % PER_ROW : PER_ROW - 1 - (i % PER_ROW)
    const center = { x: col * SPACING, z: -row * SPACING }
    const n = Math.max(1, chapter.topics.length)
    const places = chapter.topics.map(
      (topic, k): Place => ({
        kind: 'topic',
        id: topic.id,
        topic,
        chapter,
        pos: {
          x: round(center.x + Math.cos((2 * Math.PI * k) / n + Math.PI / 2) * 6),
          z: round(center.z + Math.sin((2 * Math.PI * k) / n + Math.PI / 2) * 6),
        },
      }),
    )
    return {
      chapter,
      center,
      radius: REGION_RADIUS,
      locked: chapter.unlocked === false,
      places,
      boss: { kind: 'boss', id: `boss-${chapter.id}`, chapter, pos: { x: center.x, z: round(center.z - 7.5) } },
    }
  })
  const xs = regions.map((r) => r.center.x)
  const zs = regions.map((r) => r.center.z)
  const pad = REGION_RADIUS + 6
  return {
    regions,
    start: regions[0] ? { x: regions[0].center.x, z: regions[0].center.z + 2 } : { x: 0, z: 0 },
    bounds: {
      min: { x: Math.min(0, ...xs) - pad, z: Math.min(0, ...zs) - pad },
      max: { x: Math.max(0, ...xs) + pad, z: Math.max(0, ...zs) + pad },
    },
  }
}

const round = (n: number) => Math.round(n * 100) / 100

export const dist = (a: Vec, b: Vec) => Math.hypot(a.x - b.x, a.z - b.z)

/** The place or boss gate Oscar is standing next to, if any. */
export function nearestSpot(layout: WorldLayout, pos: Vec, reach = 2.2): Place | BossGate | null {
  let best: Place | BossGate | null = null
  let bestD = reach
  for (const r of layout.regions) {
    if (r.locked) continue
    for (const s of [...r.places, r.boss]) {
      const d = dist(s.pos, pos)
      if (d < bestD) {
        best = s
        bestD = d
      }
    }
  }
  return best
}

/** The region Oscar is in, if any. */
export function regionAt(layout: WorldLayout, pos: Vec): Region | null {
  return layout.regions.find((r) => dist(r.center, pos) <= r.radius + 1) ?? null
}
