import type { ReactNode } from 'react'
import { Card } from '@/components/ui/Card'

/** One headline number with a label, e.g. accuracy or streak. */
export function StatTile({ label, value, hint }: { label: string; value: ReactNode; hint?: ReactNode }) {
  return (
    <Card className="p-4">
      <p className="text-sm text-ink-muted">{label}</p>
      <p className="mt-1 font-display text-3xl font-bold tabular-nums">{value}</p>
      {hint && <p className="mt-1 text-sm text-ink-subtle">{hint}</p>}
    </Card>
  )
}
