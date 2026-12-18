import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { adminNav, studentNav } from '@/app/navigation'
import { renderRoute } from '@/test/render'

describe('student layout', () => {
  it('shows every student section in the sidebar and marks the current page', () => {
    renderRoute('/app/missions')
    const nav = screen.getByRole('navigation', { name: 'Main' })
    for (const item of studentNav) {
      expect(within(nav).getByRole('link', { name: item.label })).toBeInTheDocument()
    }
    expect(within(nav).getByRole('link', { name: 'Daily Missions' })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: 'Dashboard' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('heading', { level: 1, name: 'Daily Missions' })).toBeInTheDocument()
  })

  it('has a mobile bottom bar with at most five items', () => {
    renderRoute('/app')
    const mobile = screen.getByRole('navigation', { name: 'Main (mobile)' })
    const links = within(mobile).getAllByRole('link')
    expect(links.length).toBeGreaterThan(0)
    expect(links.length).toBeLessThanOrEqual(5)
  })

  it('shows level and streak in the top bar', () => {
    renderRoute('/app')
    expect(screen.getByLabelText('Level 1')).toBeInTheDocument()
    expect(screen.getByLabelText('Study streak: 0 days')).toBeInTheDocument()
  })

  it('navigates between sections', async () => {
    renderRoute('/app')
    const nav = screen.getByRole('navigation', { name: 'Main' })
    await userEvent.click(within(nav).getByRole('link', { name: 'Mistake Library' }))
    expect(screen.getByRole('heading', { level: 1, name: 'Mistake Library' })).toBeInTheDocument()
  })
})

describe('admin layout', () => {
  it('shows every admin section', () => {
    renderRoute('/admin/review')
    const nav = screen.getByRole('navigation', { name: 'Admin' })
    for (const item of adminNav) {
      expect(within(nav).getByRole('link', { name: item.label })).toBeInTheDocument()
    }
    expect(within(nav).getByRole('link', { name: 'Review queue' })).toHaveAttribute('aria-current', 'page')
  })
})

describe('accessibility basics', () => {
  it.each(['/', '/app', '/admin'])('%s has a skip link to the main region', (path) => {
    renderRoute(path)
    expect(screen.getByRole('link', { name: 'Skip to content' })).toHaveAttribute('href', '#main')
    expect(screen.getByRole('main')).toHaveAttribute('id', 'main')
  })

  it('every page has exactly one level-1 heading', () => {
    for (const path of ['/', '/design', '/status', '/app', '/app/profile', '/admin', '/nope', '/app/nope']) {
      const { unmount } = renderRoute(path)
      expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
      unmount()
    }
  })
})
