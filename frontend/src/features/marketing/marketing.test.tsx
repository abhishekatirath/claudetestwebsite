import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { fakeApi } from '@/test/fakeApi'
import { renderRoute } from '@/test/render'

describe('public pages (Days 86-87)', () => {
  it('landing page explains the app without promising marks', async () => {
    fakeApi({ signedIn: false })
    renderRoute('/')
    expect(await screen.findByRole('heading', { level: 1, name: 'Engineering Quest' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Explore a 3D world' })).toBeInTheDocument()
    expect(screen.getByText(/We do not predict selection or promise marks/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Privacy' })).toHaveAttribute('href', '/privacy')
    expect(screen.getByRole('link', { name: 'Terms' })).toHaveAttribute('href', '/terms')
  })

  it('privacy and terms pages say they are drafts', async () => {
    fakeApi({ signedIn: false })
    renderRoute('/privacy')
    expect(await screen.findByRole('heading', { level: 1, name: 'Privacy policy (draft)' })).toBeInTheDocument()
    expect(screen.getByText(/Draft for legal review/)).toBeInTheDocument()
  })

  it('terms say the app does not guarantee results', async () => {
    fakeApi({ signedIn: false })
    renderRoute('/terms')
    expect(await screen.findByRole('heading', { level: 1, name: 'Terms of use (draft)' })).toBeInTheDocument()
    expect(screen.getByText(/does not predict exam selection/)).toBeInTheDocument()
  })
})
