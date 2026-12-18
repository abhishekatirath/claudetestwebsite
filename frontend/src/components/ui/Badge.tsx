import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

export type BadgeTone = 'neutral' | 'brand' | 'success' | 'danger' | 'warning' | 'xp'

const tones: Record<BadgeTone, { box: string; dot: string }> = {
  neutral: { box: 'bg-surface-sunken text-ink-muted ring-line-strong', dot: 'bg-ink-subtle' },
  brand: { box: 'bg-brand-50 text-brand-800 ring-brand-200', dot: 'bg-brand-600' },
  success: { box: 'bg-success-50 text-success-700 ring-success-600/25', dot: 'bg-success-600' },
  danger: { box: 'bg-danger-50 text-danger-700 ring-danger-600/25', dot: 'bg-danger-600' },
  warning: { box: 'bg-warning-50 text-warning-700 ring-xp-500/30', dot: 'bg-xp-500' },
  xp: { box: 'bg-xp-100 text-xp-700 ring-xp-500/30', dot: 'bg-xp-500' },
}

/** Small status or label chip. Meaning is always in the text, never colour alone. */
export function Badge({ tone = 'neutral', dot = false, children }: { tone?: BadgeTone; dot?: boolean; children: ReactNode }) {
  const t = tones[tone]
  return (
    <span className={cn('inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-medium ring-1 ring-inset', t.box)}>
      {dot && <span aria-hidden="true" className={cn('h-2 w-2 rounded-full', t.dot)} />}
      {children}
    </span>
  )
}
