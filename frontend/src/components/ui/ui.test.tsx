import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { XPBar } from '@/components/game/XPBar'
import { Alert, Button, ProgressBar, TextField } from '.'

describe('Button', () => {
  it('is a non-submitting button by default and calls onClick', async () => {
    const onClick = vi.fn()
    render(<Button onClick={onClick}>Save</Button>)
    const btn = screen.getByRole('button', { name: 'Save' })
    expect(btn).toHaveAttribute('type', 'button')
    await userEvent.click(btn)
    expect(onClick).toHaveBeenCalledOnce()
  })

  it('is disabled and busy while loading', async () => {
    const onClick = vi.fn()
    render(
      <Button loading onClick={onClick}>
        Saving
      </Button>,
    )
    const btn = screen.getByRole('button', { name: 'Saving' })
    expect(btn).toBeDisabled()
    expect(btn).toHaveAttribute('aria-busy', 'true')
    await userEvent.click(btn)
    expect(onClick).not.toHaveBeenCalled()
  })
})

describe('ProgressBar', () => {
  it('exposes value to assistive technology and clamps out-of-range values', () => {
    render(<ProgressBar label="Mastery" value={150} max={100} />)
    const bar = screen.getByRole('progressbar', { name: 'Mastery' })
    expect(bar).toHaveAttribute('aria-valuenow', '100')
    expect(bar).toHaveAttribute('aria-valuetext', '100%')
  })

  it('handles max of zero without dividing by zero', () => {
    render(<ProgressBar label="Empty" value={0} max={0} />)
    expect(screen.getByRole('progressbar', { name: 'Empty' })).toHaveAttribute('aria-valuetext', '0%')
  })
})

describe('XPBar', () => {
  it('shows level and XP towards the next level', () => {
    render(<XPBar level={4} xpIntoLevel={320} xpForLevel={500} />)
    expect(screen.getByLabelText('Level 4')).toHaveTextContent('4')
    expect(screen.getByRole('progressbar', { name: 'Progress to level 5' })).toHaveAttribute(
      'aria-valuetext',
      '320 / 500 XP',
    )
  })
})

describe('TextField', () => {
  it('links label, hint and error for screen readers', () => {
    const { rerender } = render(<TextField label="Email" hint="We never share it." />)
    const input = screen.getByLabelText('Email')
    expect(input).toHaveAccessibleDescription('We never share it.')
    expect(input).not.toHaveAttribute('aria-invalid')

    rerender(<TextField label="Email" hint="We never share it." error="Enter a valid email." />)
    expect(screen.getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByLabelText('Email')).toHaveAccessibleDescription('Enter a valid email.')
  })
})

describe('Alert', () => {
  it('uses role=alert only for danger messages', () => {
    render(
      <>
        <Alert tone="danger">Failed</Alert>
        <Alert tone="info">Info</Alert>
      </>,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('Failed')
    expect(screen.getByRole('status')).toHaveTextContent('Info')
  })
})
