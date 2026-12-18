import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { fakeApi, fixtures } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'
import { getAccessToken } from '@/lib/auth/session'
import { safeNext } from './authContext'

describe('login and registration (Day 15)', () => {
  it('sends signed-out visitors from the app to the login page and back after login', async () => {
    const api = fakeApi({
      routes: {
        'POST /auth/login': (body) => {
          const b = body as { email: string; password: string }
          return b.password === 'a-long-password'
            ? jsonResponse(200, { accessToken: 'tok', accessTokenExpiresAt: '2099-01-01T00:00:00Z', user: fixtures.user })
            : jsonResponse(401, { error: { code: 'invalid_credentials', message: 'Email or password is incorrect.' } })
        },
      },
    })
    renderRoute('/app/topics/tp1')
    expect(await screen.findByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument()

    await userEvent.type(screen.getByLabelText('Email'), 'asha@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'wrong-password')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Email or password is incorrect.')

    await userEvent.clear(screen.getByLabelText('Password'))
    await userEvent.type(screen.getByLabelText('Password'), 'a-long-password')
    await userEvent.click(screen.getByRole('button', { name: 'Log in' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Index properties' })).toBeInTheDocument()
    // The token is kept in memory only.
    expect(getAccessToken()).toBe('tok')
    expect(window.localStorage.length).toBe(0)
    expect(api.calls).toContain('GET /me')
  })

  it('checks the form before sending and shows server errors per field', async () => {
    const api = fakeApi({
      routes: {
        'POST /auth/register': () =>
          jsonResponse(409, { error: { code: 'email_taken', message: 'An account with this email already exists. Try logging in.' } }),
      },
    })
    renderRoute('/register')
    await userEvent.click(await screen.findByRole('button', { name: 'Create account' }))
    expect(screen.getByText('Tell us what to call you.')).toBeInTheDocument()
    expect(screen.getByText('Enter a valid email address.')).toBeInTheDocument()
    expect(screen.getByText('Use at least 10 characters.')).toBeInTheDocument()
    expect(api.calls).not.toContain('POST /auth/register')

    await userEvent.type(screen.getByLabelText('Your name'), 'Asha')
    await userEvent.type(screen.getByLabelText('Email'), 'asha@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'a-long-password')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText(/already exists/)).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
  })

  it('takes a new student to onboarding after registering', async () => {
    fakeApi({
      profile: { ...fixtures.profileDone, examId: null, educationLevelId: null, trackId: null, onboardingStep: 'exam' },
      routes: {
        'POST /auth/register': () =>
          jsonResponse(201, { accessToken: 'tok', accessTokenExpiresAt: '2099-01-01T00:00:00Z', user: fixtures.user }),
      },
    })
    renderRoute('/register')
    await userEvent.type(await screen.findByLabelText('Your name'), 'Asha')
    await userEvent.type(screen.getByLabelText('Email'), 'asha@example.com')
    await userEvent.type(screen.getByLabelText('Password'), 'a-long-password')
    await userEvent.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Which exam are you preparing for?' })).toBeInTheDocument()
  })

  it('restores the session from the refresh cookie on load and logs out', async () => {
    const api = fakeApi({ signedIn: true })
    renderRoute('/app/profile')
    expect(await screen.findByText('asha@example.com')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Log out' }))
    await waitFor(() => expect(api.calls).toContain('POST /auth/logout'))
    expect(await screen.findByRole('heading', { level: 1, name: 'Engineering Quest' })).toBeInTheDocument()
    expect(getAccessToken()).toBeNull()
  })

  it('only follows local "next" links', () => {
    expect(safeNext('/app/map/x')).toBe('/app/map/x')
    expect(safeNext('https://evil.test')).toBeNull()
    expect(safeNext('//evil.test')).toBeNull()
    expect(safeNext(null)).toBeNull()
  })
})
