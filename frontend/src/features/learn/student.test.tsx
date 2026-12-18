import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { fakeApi, fixtures } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'

describe('onboarding (Days 17-18)', () => {
  it('walks a new student through exam and level, then opens the dashboard', async () => {
    const api = fakeApi({
      signedIn: true,
      profile: { ...fixtures.profileDone, examId: null, educationLevelId: null, trackId: null, dailyMinutes: null, onboardingStep: 'exam' },
    })
    renderRoute('/app')
    expect(await screen.findByRole('heading', { level: 1, name: 'Which exam are you preparing for?' })).toBeInTheDocument()

    // Coming-soon exams are visible but cannot be chosen.
    expect(await screen.findByRole('radio', { name: /ESE Civil/ })).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Choose an exam to continue.')

    await userEvent.click(screen.getByRole('radio', { name: /GATE Civil Engineering/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Tell us where you are' })).toBeInTheDocument()
    expect(api.profile.examId).toBe('e1')

    await userEvent.click(await screen.findByRole('radio', { name: 'B.Tech / B.E.' }))
    await userEvent.click(screen.getByRole('radio', { name: '45 min' }))
    await userEvent.click(screen.getByRole('button', { name: 'Start learning' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Hi, Asha' })).toBeInTheDocument()
    expect(api.profile).toMatchObject({ educationLevelId: 'l2', trackId: 't1', dailyMinutes: 45, onboardingStep: 'done' })
  })

  it('shows the server message when a choice is rejected', async () => {
    fakeApi({
      signedIn: true,
      profile: { ...fixtures.profileDone, educationLevelId: null, onboardingStep: 'level' },
      routes: {
        'PATCH /me/profile': () =>
          jsonResponse(422, { error: { code: 'validation_failed', message: 'Check the fields.', fields: { educationLevelId: 'This level is not offered for the chosen exam.' } } }),
      },
    })
    renderRoute('/onboarding')
    await userEvent.click(await screen.findByRole('radio', { name: 'M.Tech / M.E.' }))
    await userEvent.click(screen.getByRole('button', { name: 'Start learning' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('This level is not offered for the chosen exam.')
  })
})

describe('dashboard (Day 16)', () => {
  it('shows level, streak, goal and the exam subjects from the server', async () => {
    fakeApi({ signedIn: true })
    renderRoute('/app')
    expect(await screen.findByRole('heading', { level: 1, name: 'Hi, Asha' })).toBeInTheDocument()
    expect(await screen.findByText('Level 1 · Site Trainee')).toBeInTheDocument()
    expect(screen.getByText('30 min')).toBeInTheDocument()
    const link = await screen.findByRole('link', { name: /Geotechnical Engineering/ })
    expect(link).toHaveAttribute('href', '/app/map/geotechnical-engineering')
    expect(screen.getByText(/12 chapters · 35 topics/)).toBeInTheDocument()
  })
})

describe('subject map (Day 19)', () => {
  it('shows regions grouped by part, with locked regions marked', async () => {
    fakeApi({ signedIn: true })
    renderRoute('/app/map/geotechnical-engineering')
    expect(await screen.findByRole('heading', { level: 1, name: 'Geotechnical Engineering' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'Soil mechanics' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'Foundation engineering' })).toBeInTheDocument()

    const deep = screen.getByRole('heading', { level: 3, name: /Deep foundations/ }).closest('li')!
    expect(within(deep).getByText('Locked')).toBeInTheDocument()
    expect(within(deep).getByText(/Opens at 60% mastery/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Index properties/ })).toHaveAttribute('href', '/app/topics/tp1')
    expect(screen.getByText('Draft syllabus outline')).toBeInTheDocument()
  })

  it('says so when a subject does not exist', async () => {
    fakeApi({ signedIn: true, routes: { 'GET /subjects/nope': () => jsonResponse(404, { error: { code: 'subject_not_found', message: 'Subject not found.' } }) } })
    renderRoute('/app/map/nope')
    expect(await screen.findByRole('alert')).toHaveTextContent('This subject does not exist.')
  })
})

describe('topic details (Day 20)', () => {
  it('shows breadcrumb, mastery and honest empty states while content is in review', async () => {
    fakeApi({ signedIn: true })
    renderRoute('/app/topics/tp1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Index properties' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Geotechnical Engineering' })).toHaveAttribute('href', '/app/map/geotechnical-engineering')
    expect(screen.getByText('Lessons are on the way')).toBeInTheDocument()
    expect(screen.getByText('Practice not open yet')).toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByRole('progressbar', { name: 'Index properties mastery' })).toHaveAttribute('aria-valuenow', '0')
  })

  it('lists published lessons and opens practice when questions exist', async () => {
    fakeApi({
      signedIn: true,
      routes: {
        'GET /topics/tp1': () =>
          jsonResponse(200, {
            ...fixtures.topic,
            publishedQuestions: 12,
            lessons: [{ id: 'ls1', slug: 'intro', title: 'Placeholder lesson', learningLevel: 'btech', difficulty: 1, estMinutes: 8 }],
          }),
      },
    })
    renderRoute('/app/topics/tp1')
    expect(await screen.findByRole('link', { name: /Placeholder lesson/ })).toHaveAttribute('href', '/app/lessons/ls1')
    expect(screen.getByRole('link', { name: 'Start practice' })).toHaveAttribute('href', '/app/practice/tp1')
  })
})
