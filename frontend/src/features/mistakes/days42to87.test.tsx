import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { MistakeDetail, Outcome, RevisionCard, StudentQuestion } from '@/lib/api/types'
import { fakeApi } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'

// Placeholder texts only; not technical content.

const outcome = (o: Partial<Outcome> = {}): Outcome => ({
  xpAwarded: 0, totalXp: 0, level: 1, levelUp: false, newBadges: [], missionsCompleted: [], streak: 1, ...o,
})

const q: StudentQuestion = {
  id: 'q1', type: 'mcq_single', stemMd: 'Placeholder question?', units: null, marksHint: 1, difficulty: 1, topicIds: ['tp1'],
  isOfficialPyq: false, version: 1,
  options: [
    { id: 'o1', label: 'A', bodyMd: 'Wrong' },
    { id: 'o2', label: 'B', bodyMd: 'Right' },
  ],
}

const mistake: MistakeDetail = {
  id: 'm1', questionId: 'q1', topicId: 'tp1', topicName: 'Index properties', category: 'uncategorised', status: 'open',
  followupsRequired: 2, followupsCorrect: 1, preview: 'Placeholder question?', createdAt: '', defeatedAt: null,
  question: q, yourAnswer: { optionIds: ['o1'] }, explanationMd: 'Because placeholder.', correctOptionIds: ['o2'],
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('Mistake Library (Day 42)', () => {
  it('lists open mistakes and links to the detail', async () => {
    fakeApi({
      signedIn: true,
      routes: { 'GET /me/mistakes?status=open': () => jsonResponse(200, { items: [mistake], open: 1, defeated: 0 }) },
    })
    renderRoute('/app/mistakes')
    expect(await screen.findByRole('tab', { name: 'To defeat (1)' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('link', { name: /Placeholder question/ })).toHaveAttribute('href', '/app/mistakes/m1')
    expect(screen.getByText('1/2 follow-ups')).toBeInTheDocument()
  })

  it('sorts a mistake and defeats it with a follow-up, vibrating on victory', async () => {
    const vibrate = vi.fn()
    Object.defineProperty(navigator, 'vibrate', { value: vibrate, configurable: true })
    const api = fakeApi({
      signedIn: true,
      routes: {
        'GET /mistakes/m1': () => jsonResponse(200, mistake),
        'PATCH /mistakes/m1': () => jsonResponse(200, { id: 'm1', category: 'calculation' }),
        'GET /mistakes/m1/next': () => jsonResponse(200, { question: { ...q, id: 'q9' }, mistakeId: 'm1' }),
        'POST /practice/answers': (body) => {
          expect(body).toMatchObject({ questionId: 'q9', mistakeId: 'm1' })
          return jsonResponse(200, {
            isCorrect: true, correctOptionIds: ['o2'], explanationMd: 'Placeholder.', progress: outcome({ xpAwarded: 15 }),
            mistake: { id: 'm1', status: 'defeated', followupsCorrect: 2, followupsRequired: 2 },
          })
        },
      },
    })
    renderRoute('/app/mistakes/m1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Mistake in Index properties' })).toBeInTheDocument()
    expect(screen.getByText('Because placeholder.')).toBeInTheDocument()
    await userEvent.selectOptions(screen.getByLabelText('What went wrong?'), 'calculation')
    expect(api.calls).toContain('PATCH /mistakes/m1')
    await userEvent.click(screen.getByRole('button', { name: /Defeat this mistake/ }))
    await screen.findByRole('progressbar', { name: 'Follow-ups correct in a row' })
    await userEvent.click(screen.getAllByRole('radio', { name: /Right/ }).at(-1)!)
    await userEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Mistake defeated!')).toBeInTheDocument()
    expect(vibrate).toHaveBeenCalled()
  })
})

describe('revision cards (Day 43)', () => {
  const card: RevisionCard = {
    id: 'c1', topicId: 'tp1', topicName: 'Index properties', kind: 'graph', title: 'Placeholder line', frontMd: 'What does it look like?',
    backMd: 'A straight line.', new: true, version: 1,
    graph: { xLabel: 'x', yLabel: 'y', logX: false, series: [{ name: 'line', points: [[0, 0], [1, 2]] }] },
  }
  it('flips a card, draws its graph and grades it', async () => {
    const api = fakeApi({
      signedIn: true,
      routes: {
        'GET /me/revision': () => jsonResponse(200, { items: [card], dueCount: 0 }),
        'POST /revision/cards/c1/grade': (body) => {
          expect(body).toEqual({ grade: 'good' })
          return jsonResponse(200, { dueOn: '2026-12-19', intervalDays: 1, progress: outcome({ xpAwarded: 2 }) })
        },
      },
    })
    renderRoute('/app/revision')
    expect(await screen.findByRole('heading', { level: 2, name: 'Placeholder line' })).toBeInTheDocument()
    expect(screen.queryByText('A straight line.')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Show answer' }))
    expect(screen.getByText('A straight line.')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /Graph: Placeholder line/ })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Good/ }))
    expect(await screen.findByText('All done for today')).toBeInTheDocument()
    expect(api.calls).toContain('POST /revision/cards/c1/grade')
  })
})

describe('dashboard recommendations (Day 44)', () => {
  it('shows what to do next', async () => {
    fakeApi({ signedIn: true })
    renderRoute('/app')
    expect(await screen.findByRole('link', { name: /Start: Index properties/ })).toHaveAttribute('href', '/app/topics/tp1')
  })
})

describe('Interview Hall (Day 71)', () => {
  it('hides the model answer until the student has tried', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /interview/questions': () =>
          jsonResponse(200, {
            items: [{ id: 'i1', topicId: null, role: 'psu', difficulty: 2, questionMd: 'Placeholder interview question?', tries: 0, bestConfidence: 0 }],
            roles: { general: 'General', psu: 'PSU interview' },
          }),
        'POST /interview/questions/i1/attempts': (body) => {
          expect(body).toMatchObject({ confidence: 2 })
          return jsonResponse(200, { modelAnswerMd: 'Placeholder model answer.', keyPoints: ['Point one'], progress: outcome({ xpAwarded: 5 }) })
        },
      },
    })
    renderRoute('/app/interview')
    await userEvent.click(await screen.findByRole('button', { name: /Practise this/ }))
    expect(screen.getByRole('button', { name: 'Show model answer' })).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Partly' }))
    await userEvent.click(screen.getByRole('button', { name: 'Show model answer' }))
    expect(await screen.findByText('Placeholder model answer.')).toBeInTheDocument()
    expect(screen.getByText('Point one')).toBeInTheDocument()
  })
})

describe('leaderboards and study helper (Days 68, 72)', () => {
  it('shows display names and the student’s own row', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /leaderboards/consistency': () =>
          jsonResponse(200, { kind: 'consistency', weekStart: '', minAnswers: 20, me: { rank: 2, displayName: 'Asha', value: 3, me: true },
            items: [{ rank: 1, displayName: 'Ravi', value: 5, me: false }, { rank: 2, displayName: 'Asha', value: 3, me: true }] }),
      },
    })
    renderRoute('/app/leaderboards')
    const ravi = await screen.findByText('Ravi')
    const list = ravi.closest('ol')!
    expect(within(list).getByText(/Asha \(you\)/)).toBeInTheDocument()
    expect(within(list).getByText('5 days')).toBeInTheDocument()
  })

  it('says when the study helper is off', async () => {
    fakeApi({ signedIn: true, routes: { 'GET /tutor/status': () => jsonResponse(200, { enabled: false }) } })
    renderRoute('/app/helper')
    expect(await screen.findByText('The study helper is not switched on yet')).toBeInTheDocument()
  })

  it('shows only reviewed content when on', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /tutor/status': () => jsonResponse(200, { enabled: true }),
        'POST /tutor/ask': () =>
          jsonResponse(200, { message: 'Here is what our reviewed lessons and revision cards say.', notice: 'Nothing here is generated.',
            results: [{ kind: 'lesson', id: 'l1', title: 'Placeholder lesson', topicId: 'tp1', topicName: 'Index properties', excerpt: 'placeholder text' }] }),
      },
    })
    renderRoute('/app/helper')
    await userEvent.type(await screen.findByLabelText('Your question'), 'placeholder')
    await userEvent.click(screen.getByRole('button', { name: /Search/ }))
    expect(await screen.findByText('Placeholder lesson')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the lesson' })).toHaveAttribute('href', '/app/lessons/l1')
  })
})

describe('staff screens (Days 46-53)', () => {
  it('reviewer approves an item from the queue', async () => {
    const api = fakeApi({
      signedIn: true,
      roles: ['student', 'reviewer'],
      routes: {
        'GET /review/question/q1/check': () =>
          jsonResponse(200, { errors: 0, findings: [{ level: 'warning', field: 'units', message: 'No units given.' }],
            preview: { stemMd: 'Placeholder stem', explanationMd: 'Placeholder why', authorId: 'someone-else',
              options: [{ id: 'o1', label: 'A', bodyMd: 'One', isCorrect: true }] } }),
        'GET /review/question/q1/history': () => jsonResponse(200, { items: [] }),
        'POST /review/question/q1/decision': (body) => {
          expect(body).toMatchObject({ decision: 'approved' })
          return jsonResponse(200, { status: 'approved' })
        },
      },
    })
    renderRoute('/admin/review/question/q1')
    expect(await screen.findByText('Placeholder stem')).toBeInTheDocument()
    expect(screen.getByText('No units given.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Approve' }))
    expect(await screen.findByText('Saved: approved.')).toBeInTheDocument()
    expect(api.calls).toContain('POST /review/question/q1/decision')
  })

  it('author writes a question draft', async () => {
    fakeApi({
      signedIn: true,
      roles: ['student', 'author'],
      routes: {
        'POST /author/questions': (body) => {
          expect(body).toMatchObject({ type: 'mcq_single', topicIds: ['tp1'], options: [{ bodyMd: 'Yes', isCorrect: true }, { bodyMd: 'No', isCorrect: false }] })
          return jsonResponse(201, { id: 'new1' })
        },
        'GET /author/questions/new1': () => jsonResponse(200, { id: 'new1', type: 'mcq_single', stemMd: 'Placeholder draft', reviewStatus: 'draft', topicIds: ['tp1'], options: [], version: 1 }),
      },
    })
    renderRoute('/admin/content/questions/new')
    await screen.findByRole('option', { name: 'Index properties' })
    await userEvent.selectOptions(screen.getByLabelText('Topic'), 'tp1')
    await userEvent.type(screen.getByLabelText('Question'), 'Placeholder draft')
    await userEvent.type(screen.getByLabelText('Option A'), 'Yes')
    await userEvent.click(screen.getByLabelText('Option A is correct'))
    await userEvent.type(screen.getByLabelText('Option B'), 'No')
    await userEvent.click(screen.getByRole('button', { name: 'Save draft' }))
    expect(await screen.findByRole('button', { name: 'Send for review' })).toBeInTheDocument()
  })
})
