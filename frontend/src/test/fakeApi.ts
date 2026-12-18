import { vi } from 'vitest'
import type { ExamDetail, Profile, Progress, Session, SubjectMap, TopicDetail, User } from '@/lib/api/types'
import { jsonResponse } from './render'

/** Test data shaped like the real API. */
export const fixtures = {
  user: {
    id: 'u1',
    email: 'asha@example.com',
    displayName: 'Asha',
    roles: ['student'],
    emailVerified: false,
    createdAt: '2026-12-18T00:00:00Z',
  } satisfies User,
  profileDone: {
    examId: 'e1',
    educationLevelId: 'l2',
    trackId: 't1',
    targetExamDate: null,
    dailyMinutes: 30,
    leaderboardOptIn: true,
    onboardingStep: 'done',
  } satisfies Profile,
  progress: {
    totalXp: 0,
    level: 1,
    levelTitle: 'Site Trainee',
    levelXp: 0,
    nextLevelXp: 100,
    currentStreak: 0,
    longestStreak: 0,
    topicsMastered: 0,
  } satisfies Progress,
  exams: [
    { id: 'e1', code: 'GATE_CE', slug: 'gate-ce', name: 'GATE Civil Engineering', shortName: 'GATE CE', conductingBody: null, description: 'GATE CE paper.', isActive: true },
    { id: 'e2', code: 'ESE_CE', slug: 'ese-ce', name: 'ESE Civil', shortName: 'ESE CE', conductingBody: null, description: 'Coming later.', isActive: false },
  ],
  examDetail: {
    id: 'e1', code: 'GATE_CE', slug: 'gate-ce', name: 'GATE Civil Engineering', shortName: 'GATE CE', conductingBody: null,
    description: 'GATE CE paper.', isActive: true,
    levels: [
      { id: 'l2', code: 'btech', name: 'B.Tech / B.E.' },
      { id: 'l3', code: 'mtech', name: 'M.Tech / M.E.' },
    ],
    tracks: [{ id: 't1', slug: 'gate-ce-2027', name: 'GATE CE 2027 full preparation', description: 'Complete preparation.', targetYear: 2027 }],
    syllabus: { version: '2027', verified: false, verifiedAt: null, sourceUrl: null, notes: '' },
  } satisfies ExamDetail,
  subjectMap: {
    id: 's1', slug: 'geotechnical-engineering', name: 'Geotechnical Engineering', description: '',
    chapters: [
      { id: 'c1', slug: 'soil-properties', name: 'Soil properties and classification', part: 'Soil mechanics', unlockThreshold: 0.6, unlocked: true, mastery: 0,
        topics: [{ id: 'tp1', slug: 'index-properties', name: 'Index properties', mastery: 0, attempts: 0 }] },
      { id: 'c2', slug: 'deep-foundations', name: 'Deep foundations', part: 'Foundation engineering', unlockThreshold: 0.6, unlocked: false, mastery: 0,
        topics: [{ id: 'tp2', slug: 'pile-load-test', name: 'Pile load test', mastery: 0, attempts: 0 }] },
    ],
  } satisfies SubjectMap,
  topic: {
    id: 'tp1', slug: 'index-properties', name: 'Index properties', learningObjectives: [], expectedTimeSec: 120,
    chapter: { id: 'c1', slug: 'soil-properties', name: 'Soil properties and classification' },
    subject: { id: 's1', slug: 'geotechnical-engineering', name: 'Geotechnical Engineering' },
    lessons: [], publishedQuestions: 0, mastery: 0, attempts: 0, unlocked: true,
  } satisfies TopicDetail,
}

type Handler = (body: unknown, init: RequestInit) => Response | Promise<Response>
export type Routes = Record<string, Handler>


/**
 * Replaces fetch with a fake API. Keys are "METHOD /path" (path after
 * /api/v1, query string included). Unknown calls fail the test loudly.
 */
export function fakeApi(opts: { signedIn?: boolean; profile?: Profile; routes?: Routes; roles?: User['roles'] } = {}) {
  let signedIn = opts.signedIn ?? false
  const user: User = { ...fixtures.user, roles: opts.roles ?? fixtures.user.roles }
  const session = (): Session => ({ accessToken: 'test-token', accessTokenExpiresAt: '2099-01-01T00:00:00Z', user })
  let profile: Profile = opts.profile ?? fixtures.profileDone
  const calls: string[] = []
  const base: Routes = {
    'POST /auth/refresh': () =>
      signedIn ? jsonResponse(200, session()) : jsonResponse(401, { error: { code: 'invalid_refresh', message: 'Please log in again.' } }),
    'POST /auth/logout': () => {
      signedIn = false
      return new Response(null, { status: 204 })
    },
    'GET /me': () => jsonResponse(200, { user, profile }),
    'GET /me/progress': () => jsonResponse(200, fixtures.progress),
    'PATCH /me/profile': (body) => {
      profile = { ...profile, ...(body as Partial<Profile>) }
      profile.onboardingStep = !profile.examId ? 'exam' : !profile.educationLevelId ? 'level' : 'done'
      return jsonResponse(200, profile)
    },
    'GET /exams': () => jsonResponse(200, { items: fixtures.exams.filter((e) => e.isActive) }),
    'GET /exams?include=coming-soon': () => jsonResponse(200, { items: fixtures.exams }),
    'GET /exams/gate-ce': () => jsonResponse(200, fixtures.examDetail),
    'GET /exams/gate-ce/subjects': () =>
      jsonResponse(200, { items: [{ id: 's1', slug: 'geotechnical-engineering', name: 'Geotechnical Engineering', description: '', weightHint: null, chapterCount: 12, topicCount: 35 }] }),
    'GET /subjects/geotechnical-engineering': () => jsonResponse(200, fixtures.subjectMap),
    'GET /topics/tp1': () => jsonResponse(200, fixtures.topic),
    'GET /me/recommendations?subject=geotechnical-engineering': () =>
      jsonResponse(200, { items: [{ kind: 'start', topicId: 'tp1', topicName: 'Index properties', chapterName: 'Soil properties', reason: 'A good place to begin.', mastery: 0 }] }),
    'GET /me/mistakes?status=open': () => jsonResponse(200, { items: [], open: 0, defeated: 0 }),
    'GET /review/queue?status=in_review': () => jsonResponse(200, { items: [] }),
    'GET /review/queue': () => jsonResponse(200, { items: [] }),
    'GET /ready': () => jsonResponse(200, { status: 'ok', version: 'dev', env: 'development', time: 't', checks: { database: 'ok' } }),
  }
  const routes = { ...base, ...opts.routes }
  const mock = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init = {}) => {
    const url = new URL(String(input), 'http://localhost')
    const key = `${init.method ?? 'GET'} ${url.pathname.replace(/^\/api\/v1/, '')}${url.search}`
    calls.push(key)
    const h = routes[key]
    if (!h) throw new Error(`fakeApi: no handler for ${key}`)
    const body = typeof init.body === 'string' ? JSON.parse(init.body) : undefined
    const res = await h(body, init)
    if (key === 'POST /auth/login' || key === 'POST /auth/register') {
      if (res.ok) signedIn = true
    }
    return res
  })
  return {
    mock,
    calls,
    login: () => jsonResponse(200, session()),
    get profile() {
      return profile
    },
  }
}
