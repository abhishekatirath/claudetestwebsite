import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { jsonResponse, renderRoute } from '@/test/render'

const ready = { status: 'ok', version: 'dev', env: 'development', time: 't', checks: { database: 'ok' } }

describe('StatusPage', () => {
  it('shows API online and database connected', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(jsonResponse(200, ready))
    renderRoute('/status')
    expect(await screen.findByText('Online')).toBeInTheDocument()
    expect(screen.getByText('Connected')).toBeInTheDocument()
    expect(screen.getByText('development')).toBeInTheDocument()
  })

  it('shows database unavailable when the API returns 503', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse(503, { ...ready, status: 'unavailable', checks: { database: 'unavailable' } }),
    )
    renderRoute('/status')
    expect(await screen.findByText('Unavailable')).toBeInTheDocument()
    expect(screen.getByText('Online')).toBeInTheDocument()
  })

  it('shows an error when the API cannot be reached, and can retry', async () => {
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockRejectedValueOnce(new TypeError('Failed to fetch'))
      .mockResolvedValue(jsonResponse(200, ready))
    renderRoute('/status')
    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot reach the server')
    expect(screen.getByText('Unreachable')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Check again' }))
    expect(await screen.findByText('Online')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })
})

describe('routing', () => {
  it('renders the home page', () => {
    renderRoute('/')
    expect(screen.getByRole('heading', { name: 'Engineering Quest' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Check system status' })).toHaveAttribute('href', '/status')
  })

  it('renders a not-found page for unknown URLs', () => {
    renderRoute('/does-not-exist')
    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
  })
})
