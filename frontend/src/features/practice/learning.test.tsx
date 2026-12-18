import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { Attempt, LessonState, NextQuestion, Outcome, StudentQuestion, TestResult } from '@/lib/api/types'
import { fakeApi, fixtures } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'

const outcome = (o: Partial<Outcome> = {}): Outcome => ({
  xpAwarded: 0,
  totalXp: 0,
  level: 1,
  levelUp: false,
  newBadges: [],
  missionsCompleted: [],
  streak: 1,
  ...o,
})

const single: StudentQuestion = {
  id: 'q1',
  type: 'mcq_single',
  stemMd: 'What is **6 + 7**?',
  options: [
    { id: 'o1', label: 'A', bodyMd: '12' },
    { id: 'o2', label: 'B', bodyMd: '13' },
  ],
  units: null,
  marksHint: 1,
  difficulty: 1,
  topicIds: ['tp1'],
  isOfficialPyq: false,
  version: 1,
}

const numeric: StudentQuestion = { ...single, id: 'q2', type: 'numeric', stemMd: 'Type 2.5 × 4', options: [], units: 'm', marksHint: 2 }

describe('lesson viewer (Day 22)', () => {
  const state = (o: Partial<LessonState> = {}): LessonState => ({
    lesson: {
      id: 'l1', topicId: 'tp1', slug: 'demo', title: 'Phase relations', bodyMd: '## Heading\n\nFormula: $a^2 + b^2 = c^2$',
      learningLevel: 'btech', difficulty: 2, learningObjective: 'Understand phases', estMinutes: 5, minReadSeconds: 60,
      sortOrder: 1, version: 1, publishedAt: null,
    },
    startedAt: '2026-12-18T00:00:00Z',
    completedAt: null,
    canCompleteAt: new Date(Date.now() + 60_000).toISOString(),
    minReadSeconds: 60,
    ...o,
  })

  it('starts the lesson, renders Markdown and formulas, and waits before completion', async () => {
    fakeApi({ signedIn: true, routes: { 'POST /lessons/l1/start': () => jsonResponse(200, state()) } })
    const { container } = renderRoute('/app/lessons/l1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Phase relations' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'Heading' })).toBeInTheDocument()
    expect(container.querySelector('.katex')).not.toBeNull()
    expect(screen.getByRole('button', { name: 'Mark complete' })).toBeDisabled()
    expect(screen.getByText(/Available in \d+s/)).toBeInTheDocument()
  })

  it('completes the lesson and shows the reward', async () => {
    const done = state({ completedAt: '2026-12-18T00:02:00Z', canCompleteAt: '2026-12-18T00:01:00Z', progress: outcome({ xpAwarded: 20, newBadges: [{ code: 'bookworm', name: 'Bookworm', description: '', awardedAt: '' }] }) })
    fakeApi({
      signedIn: true,
      routes: {
        'POST /lessons/l1/start': () => jsonResponse(200, state({ canCompleteAt: '2026-12-18T00:01:00Z' })),
        'POST /lessons/l1/complete': () => jsonResponse(200, done),
      },
    })
    renderRoute('/app/lessons/l1')
    await userEvent.click(await screen.findByRole('button', { name: 'Mark complete' }))
    expect(await screen.findByText('Lesson complete')).toBeInTheDocument()
    expect(screen.getByText('+20 XP')).toBeInTheDocument()
    expect(screen.getByText('Badge earned: Bookworm')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Practise this topic' })).toHaveAttribute('href', '/app/practice/tp1')
  })
})

describe('practice (Days 23-26, 28)', () => {
  it('checks an answer on the server and shows the explanation', async () => {
    let n = 0
    const api = fakeApi({
      signedIn: true,
      routes: {
        'GET /practice/topics/tp1/next': () =>
          jsonResponse(200, (n++ === 0 ? { question: single, reason: 'adaptive', studentRating: 1000 } : { question: null, reason: 'none', studentRating: 1000 }) satisfies NextQuestion),
        'POST /practice/answers': (body) => {
          expect(body).toMatchObject({ questionId: 'q1', topicId: 'tp1', answer: { optionIds: ['o2'] } })
          return jsonResponse(200, { isCorrect: true, correctOptionIds: ['o2'], explanationMd: '6 + 7 = 13.', progress: outcome({ xpAwarded: 3, mastery: 0.2 }) })
        },
      },
    })
    renderRoute('/app/practice/tp1')
    expect(await screen.findByText('Choose one answer')).toBeInTheDocument()
    expect(screen.getByText('Practice question, not an official GATE question')).toBeInTheDocument()
    const check = screen.getByRole('button', { name: 'Check answer' })
    expect(check).toBeDisabled()
    await userEvent.click(screen.getByRole('radio', { name: /B\.\s*13/ }))
    await userEvent.click(check)
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    expect(screen.getByText('6 + 7 = 13.')).toBeInTheDocument()
    expect(screen.getByText('+3 XP')).toBeInTheDocument()
    expect(screen.getByText('Correct answer')).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: /12/ })).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Next question' }))
    expect(await screen.findByText('No practice questions here yet')).toBeInTheDocument()
    expect(api.calls.filter((c) => c === 'GET /practice/topics/tp1/next')).toHaveLength(2)
  })

  it('uses checkboxes for multiple-answer questions and a number box for numerical ones', async () => {
    let n = 0
    const multi: StudentQuestion = { ...single, id: 'q3', type: 'mcq_multi' }
    fakeApi({
      signedIn: true,
      routes: {
        'GET /practice/topics/tp1/next': () => jsonResponse(200, { question: n++ === 0 ? multi : numeric, reason: 'adaptive', studentRating: 1000 }),
        'POST /practice/answers': (body) => {
          const b = body as { questionId: string; answer: { value?: number } }
          if (b.questionId === 'q2') {
            expect(b.answer).toEqual({ value: 10 })
            return jsonResponse(200, { isCorrect: false, numericMin: 9.9, numericMax: 10.1, units: 'm', explanationMd: 'x', progress: outcome() })
          }
          return jsonResponse(200, { isCorrect: true, correctOptionIds: ['o1', 'o2'], explanationMd: 'both', progress: outcome() })
        },
      },
    })
    renderRoute('/app/practice/tp1')
    expect(await screen.findByText('Select all that apply (no partial marks)')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: /12/ }))
    await userEvent.click(screen.getByRole('checkbox', { name: /13/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Next question' }))
    const box = await screen.findByLabelText('Your answer (in m)')
    await userEvent.type(box, '10')
    await userEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Not quite.')).toBeInTheDocument()
    expect(screen.getByText('Accepted answer: 9.9 to 10.1 m')).toBeInTheDocument()
  })

  it('explains when a region is locked', async () => {
    fakeApi({
      signedIn: true,
      routes: { 'GET /practice/topics/tp1/next': () => jsonResponse(403, { error: { code: 'chapter_locked', message: 'This region is still locked.' } }) },
    })
    renderRoute('/app/practice/tp1')
    expect(await screen.findByText('This region is still locked', { selector: 'p' })).toBeInTheDocument()
  })
})

describe('timed test and result (Days 27-29)', () => {
  const attempt: Attempt = {
    id: 'a1', kind: 'topic', title: 'Topic test: Index properties', status: 'in_progress',
    startedAt: new Date().toISOString(), deadlineAt: new Date(Date.now() + 10 * 60_000).toISOString(), submittedAt: null,
    serverNow: new Date().toISOString(), topicId: 'tp1', chapterId: 'c1', passFraction: null,
    questions: [
      { number: 1, question: single, marks: 1, answer: null, markedForReview: false },
      { number: 2, question: numeric, marks: 2, answer: null, markedForReview: false },
    ],
  }
  const result: TestResult = {
    attemptId: 'a1', title: attempt.title, kind: 'topic', status: 'submitted', score: 1, maxScore: 3, correct: 1, wrong: 1, unanswered: 0,
    timeTakenSec: 95, passed: null, chapterId: 'c1', topicId: 'tp1', submittedAt: '2026-12-18T00:02:00Z',
    progress: outcome({ xpAwarded: 10 }),
    questions: [
      { ...attempt.questions[0]!, answer: { optionIds: ['o2'] }, isCorrect: true, marksAwarded: 1, correctOptionIds: ['o2'], explanationMd: 'Thirteen.' },
      { ...attempt.questions[1]!, answer: { value: 11 }, isCorrect: false, marksAwarded: 0, numericMin: 10, numericMax: 10, explanationMd: 'Ten.' },
    ],
  }

  it('saves answers, marks for review, confirms and submits, then shows the review', async () => {
    const saved: unknown[] = []
    const api = fakeApi({
      signedIn: true,
      routes: {
        'GET /attempts/a1': () => jsonResponse(200, attempt),
        'PUT /attempts/a1/answers/q1': (b) => (saved.push(b), jsonResponse(200, { saved: true })),
        'PUT /attempts/a1/answers/q2': (b) => (saved.push(b), jsonResponse(200, { saved: true })),
        'POST /attempts/a1/submit': () => jsonResponse(200, result),
        'GET /attempts/a1/result': () => jsonResponse(200, { ...result, progress: undefined }),
      },
    })
    renderRoute('/app/attempts/a1')
    expect(await screen.findByRole('heading', { name: 'Topic test: Index properties' })).toBeInTheDocument()
    expect(screen.getByRole('timer')).toHaveTextContent(/9:5\d|10:00/)
    const palette = screen.getAllByRole('navigation', { name: 'Question palette' })[0]!
    expect(within(palette).getByRole('button', { name: 'Question 2: Not visited' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('radio', { name: /13/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Save & next' }))
    expect(await within(palette).findByRole('button', { name: 'Question 1: Answered' })).toBeInTheDocument()
    await userEvent.type(await screen.findByLabelText('Your answer (in m)'), '11')
    await userEvent.click(screen.getByRole('button', { name: /Mark for review & next/ }))
    expect(await within(palette).findByRole('button', { name: 'Question 2: Answered and marked for review' })).toBeInTheDocument()
    expect(saved).toMatchObject([
      { answer: { optionIds: ['o2'] }, markedForReview: false },
      { answer: { value: 11 }, markedForReview: true },
    ])

    await userEvent.click(screen.getByRole('button', { name: 'Submit' }))
    const dialog = await screen.findByRole('dialog', { name: 'Submit the test?' })
    expect(dialog).toHaveTextContent('Answered: 2 of 2')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Submit test' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Test result' })).toBeInTheDocument()
    expect(screen.getByText('1 / 3')).toBeInTheDocument()
    expect(screen.getByText('Thirteen.')).toBeInTheDocument()
    expect(screen.getByText('Accepted answer: 10')).toBeInTheDocument()
    expect(api.calls).toContain('POST /attempts/a1/submit')
  })

  it('sends a finished attempt straight to its result', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /attempts/a1': () => jsonResponse(200, { ...attempt, status: 'expired' }),
        'GET /attempts/a1/result': () => jsonResponse(200, { ...result, status: 'expired' }),
      },
    })
    renderRoute('/app/attempts/a1')
    expect(await screen.findByText(/submitted automatically when time ran out/)).toBeInTheDocument()
  })
})

describe('topic page test button (Day 27)', () => {
  it('starts a timed test from the topic page', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /topics/tp1': () => jsonResponse(200, { ...fixtures.topic, publishedQuestions: 8 }),
        'POST /topics/tp1/tests': () => jsonResponse(201, { id: 'a9', kind: 'topic', title: 'Topic test: X', status: 'in_progress', startedAt: '', deadlineAt: null, submittedAt: null, serverNow: new Date().toISOString(), topicId: 'tp1', chapterId: 'c1', passFraction: null, questions: [{ number: 1, question: single, marks: 1, answer: null, markedForReview: false }] }),
        'GET /attempts/a9': () => jsonResponse(200, { id: 'a9', kind: 'topic', title: 'Topic test: X', status: 'in_progress', startedAt: '', deadlineAt: null, submittedAt: null, serverNow: new Date().toISOString(), topicId: 'tp1', chapterId: 'c1', passFraction: null, questions: [{ number: 1, question: single, marks: 1, answer: null, markedForReview: false }] }),
      },
    })
    renderRoute('/app/topics/tp1')
    await userEvent.click(await screen.findByRole('button', { name: /Take a timed topic test/ }))
    expect(await screen.findByRole('heading', { name: 'Topic test: X' })).toBeInTheDocument()
  })
})
