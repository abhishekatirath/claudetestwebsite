import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { adminNav, studentNav } from '@/app/navigation'
import { fakeApi } from '@/test/fakeApi'
import { renderRoute } from '@/test/render'

beforeEach(() => {
  fakeApi({ signedIn: true })
})

describe('student layout', () => {
  it('shows every student section in the sidebar and marks the current page', async () => {
    renderRoute('/app/missions')
    const nav = await screen.findByRole('navigation', { name: 'Main' })
    for (const item of studentNav) {
      expect(within(nav).getByRole('link', { name: item.label })).toBeInTheDocument()
    }
    expect(within(nav).getByRole('link', { name: 'Daily Missions' })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: 'Dashboard' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('heading', { level: 1, name: 'Daily Missions' })).toBeInTheDocument()
  })

  it('has a mobile bottom bar with at most five items', async () => {
    renderRoute('/app')
    const mobile = await screen.findByRole('navigation', { name: 'Main (mobile)' })
    const links = within(mobile).getAllByRole('link')
    expect(links.length).toBeGreaterThan(0)
    expect(links.length).toBeLessThanOrEqual(5)
  })

  it('shows level and streak in the top bar', async () => {
    renderRoute('/app')
    expect((await screen.findAllByLabelText('Level 1')).length).toBeGreaterThan(0)
    expect(screen.getByLabelText('Study streak: 0 days')).toBeInTheDocument()
  })

  it('navigates between sections', async () => {
    renderRoute('/app')
    const nav = await screen.findByRole('navigation', { name: 'Main' })
    await userEvent.click(within(nav).getByRole('link', { name: 'Leaderboards' }))
    expect(screen.getByRole('heading', { level: 1, name: 'Leaderboards' })).toBeInTheDocument()
  })
})

describe('admin layout', () => {
  it('shows every admin section to an admin', async () => {
    fakeApi({ signedIn: true, roles: ['student', 'admin'] })
    renderRoute('/admin/review')
    const nav = await screen.findByRole('navigation', { name: 'Admin' })
    for (const item of adminNav) {
      expect(within(nav).getByRole('link', { name: item.label })).toBeInTheDocument()
    }
    expect(within(nav).getByRole('link', { name: 'Review queue' })).toHaveAttribute('aria-current', 'page')
  })

  it('shows authors only their sections', async () => {
    fakeApi({ signedIn: true, roles: ['student', 'author'] })
    renderRoute('/admin')
    const nav = await screen.findByRole('navigation', { name: 'Admin' })
    expect(within(nav).getByRole('link', { name: 'Content' })).toBeInTheDocument()
    expect(within(nav).queryByRole('link', { name: 'Users & invites' })).not.toBeInTheDocument()
    expect(within(nav).queryByRole('link', { name: 'Review queue' })).not.toBeInTheDocument()
  })

  it('keeps students out', async () => {
    renderRoute('/admin')
    expect(await screen.findByRole('heading', { level: 1, name: 'Staff only' })).toBeInTheDocument()
  })
})

describe('accessibility basics', () => {
  it.each(['/', '/app', '/admin'])('%s has a skip link to the main region', async (path) => {
    fakeApi({ signedIn: true, roles: ['student', 'admin'] })
    renderRoute(path)
    expect(await screen.findByRole('link', { name: 'Skip to content' })).toHaveAttribute('href', '#main')
    expect(screen.getByRole('main')).toHaveAttribute('id', 'main')
  })

  it('every page has exactly one level-1 heading', async () => {
    for (const path of ['/', '/design', '/status', '/app', '/app/profile', '/app/map/geotechnical-engineering', '/app/topics/tp1', '/login', '/register', '/admin', '/nope', '/app/nope']) {
      const { unmount } = renderRoute(path)
      expect(await screen.findAllByRole('heading', { level: 1 })).toHaveLength(1)
      unmount()
    }
  })
})
