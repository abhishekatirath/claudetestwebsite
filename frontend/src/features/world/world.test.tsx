import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { fakeApi, fixtures } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'
import { WorldControls } from './controls'
import { layoutWorld, nearestSpot, regionAt } from './layout'
import { keysToInput, step, towards } from './movement'

const missions = {
  date: '2026-12-18',
  items: [
    { code: 'practice_5', title: 'Answer 5 practice questions', target: 5, progress: 5, xpReward: 20, completed: true },
    { code: 'lesson_1', title: 'Complete a lesson', target: 1, progress: 0, xpReward: 15, completed: false },
  ],
}

describe('world layout and movement (Days 33-35)', () => {
  const layout = layoutWorld(fixtures.subjectMap)

  it('places one region per chapter with topic places and a boss gate', () => {
    expect(layout.regions).toHaveLength(2)
    const [first, second] = layout.regions
    expect(first!.locked).toBe(false)
    expect(second!.locked).toBe(true)
    expect(first!.places[0]!.topic.name).toBe('Index properties')
    expect(layout.start).toEqual({ x: first!.center.x, z: first!.center.z + 2 })
  })

  it('finds the nearby place and the current region', () => {
    const place = layout.regions[0]!.places[0]!
    expect(nearestSpot(layout, { x: place.pos.x + 1, z: place.pos.z })?.id).toBe('tp1')
    expect(nearestSpot(layout, layout.regions[0]!.boss.pos)?.kind).toBe('boss')
    // Places in locked regions cannot be entered.
    expect(nearestSpot(layout, layout.regions[1]!.places[0]!.pos)).toBeNull()
    expect(regionAt(layout, layout.regions[0]!.center)?.chapter.id).toBe('c1')
  })

  it('walks, stops at the world edge and cannot enter a locked region', () => {
    const start = layout.start
    const moved = step(layout, start, { x: 1, z: 0 }, 0.1)
    expect(moved.pos.x).toBeCloseTo(start.x + 0.7)
    const locked = layout.regions[1]!
    const into = step(layout, { x: locked.center.x - locked.radius - 0.6, z: locked.center.z }, { x: 1, z: 0 }, 0.1)
    expect(into.blocked).toBe(true)
    expect(Math.hypot(into.pos.x - locked.center.x, into.pos.z - locked.center.z)).toBeGreaterThanOrEqual(locked.radius)
    const edge = step(layout, { x: layout.bounds.min.x, z: 0 }, { x: -1, z: 0 }, 0.1)
    expect(edge.pos.x).toBe(layout.bounds.min.x)
  })

  it('reads keys and walks towards a tapped point', () => {
    expect(keysToInput(new Set(['w', 'd']))).toEqual({ x: 1, z: -1 })
    expect(towards({ x: 0, z: 0 }, { x: 3, z: 4 })).toEqual({ x: 0.6, z: 0.8 })
    const c = new WorldControls()
    c.place(layout.start)
    c.walkTo({ x: layout.start.x + 5, z: layout.start.z })
    const r = c.tick(layout, 0.1)
    expect(r.moving).toBe(true)
    c.press('w')
    c.tick(layout, 0.1)
    expect(c.target).toBeNull()
  })
})

describe('world screen (Days 36-38)', () => {
  it('falls back to an accessible list when 3D is not available', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /me/bosses': () => jsonResponse(200, { items: [{ chapterId: 'c1', defeatedAt: '2026-12-18T00:00:00Z' }] }),
        'GET /me/missions': () => jsonResponse(200, missions),
      },
    })
    renderRoute('/app/world')
    expect(await screen.findByText(/cannot show the 3D world/)).toBeInTheDocument()
    expect(await screen.findByText('Region 1: Soil properties and classification')).toBeInTheDocument()
    expect(screen.getByText('Boss defeated')).toBeInTheDocument()
    expect(screen.getByText(/Locked\. Reach 60% mastery/)).toBeInTheDocument()
    expect(await screen.findByText('Missions 1/2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /3D world/ })).toBeDisabled()
  })

  it('starts a boss challenge from the list', async () => {
    const api = fakeApi({
      signedIn: true,
      routes: {
        'GET /me/bosses': () => jsonResponse(200, { items: [] }),
        'GET /me/missions': () => jsonResponse(200, missions),
        'POST /chapters/c1/boss': () => jsonResponse(409, { error: { code: 'no_questions', message: 'There are no published questions here yet.' } }),
      },
    })
    renderRoute('/app/world')
    await userEvent.click(await screen.findByRole('button', { name: /Boss/ }))
    expect(await screen.findByText('There are no published questions here yet.')).toBeInTheDocument()
    expect(api.calls).toContain('POST /chapters/c1/boss')
  })
})

describe('missions and achievements (Days 31-32, 36, 39-40)', () => {
  it('shows today’s missions and the streak', async () => {
    fakeApi({ signedIn: true, routes: { 'GET /me/missions': () => jsonResponse(200, missions) } })
    renderRoute('/app/missions')
    expect(await screen.findByText('Answer 5 practice questions')).toBeInTheDocument()
    expect(screen.getByText('Done')).toBeInTheDocument()
    expect(screen.getByText('0 / 1')).toBeInTheDocument()
  })

  it('shows level, badges, topic performance and XP history', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /me/badges': () =>
          jsonResponse(200, {
            items: [
              { code: 'first_steps', name: 'First Steps', description: 'Answer your first practice question.', earned: true, awardedAt: '2026-12-18T00:00:00Z', criteria: { responses: 1 } },
              { code: 'century', name: 'Century', description: 'Answer 100 questions correctly.', earned: false, awardedAt: null, criteria: { correct: 100 } },
            ],
          }),
        'GET /me/xp': () => jsonResponse(200, { items: [{ rule: 'lesson_complete', amount: 20, sourceType: 'lesson', createdAt: '' }] }),
        'GET /me/stats?subject=geotechnical-engineering': () =>
          jsonResponse(200, {
            attempts: 4, correct: 3, revisionDue: [{ topicId: 'tp1', name: 'Index properties', dueOn: '2026-12-19', mastery: 0.3 }],
            topics: [{ topicId: 'tp1', name: 'Index properties', attempts: 4, correct: 3, accuracy: 0.75, mastery: 0.3, avgTimeRatio: 1, rating: 1040, lastPractisedAt: null, masteredAt: null, revisionDue: '2026-12-19' }],
          }),
      },
    })
    renderRoute('/app/achievements')
    expect(await screen.findByText('First Steps')).toBeInTheDocument()
    expect(screen.getByText('Not earned yet')).toBeInTheDocument()
    expect(await screen.findByText('Lesson completed')).toBeInTheDocument()
    expect(await screen.findByText('Due for revision')).toBeInTheDocument()
  })
})
