import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { fakeApi } from '@/test/fakeApi'
import { jsonResponse, renderRoute } from '@/test/render'

const ready = { status: 'ok', version: 'dev', env: 'development', time: 't', checks: { database: 'ok' } }

describe('StatusPage', () => {
  it('shows API online and database connected', async () => {
    fakeApi()
    renderRoute('/status')
    expect(await screen.findByText('Online')).toBeInTheDocument()
    expect(screen.getByText('Connected')).toBeInTheDocument()
    expect(screen.getByText('development')).toBeInTheDocument()
  })

  it('shows database unavailable when the API returns 503', async () => {
    fakeApi({ routes: { 'GET /ready': () => jsonResponse(503, { ...ready, status: 'unavailable', checks: { database: 'unavailable' } }) } })
    renderRoute('/status')
    expect(await screen.findByText('Unavailable')).toBeInTheDocument()
    expect(screen.getByText('Online')).toBeInTheDocument()
  })

  it('shows an error when the API cannot be reached, and can retry', async () => {
    let first = true
    const api = fakeApi({
      routes: {
        'GET /ready': () => {
          if (first) {
            first = false
            throw new TypeError('Failed to fetch')
          }
          return jsonResponse(200, ready)
        },
      },
    })
    renderRoute('/status')
    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot reach the server')
    expect(screen.getByText('Unreachable')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Check again' }))
    expect(await screen.findByText('Online')).toBeInTheDocument()
    expect(api.calls.filter((c) => c === 'GET /ready')).toHaveLength(2)
  })
})
