import { Link } from 'react-router'
import type { ReactNode } from 'react'

export { Alert, Badge, Button, Card, CardBody, CardHeader, EmptyState, Skeleton, TextField } from '@/components/ui'

/** A number with a label; links somewhere when `to` is given. */
export function StatTileLite({ label, value, to }: { label: string; value: ReactNode; to?: string }) {
  const body = (
    <div className="h-full rounded-xl bg-surface p-4 ring-1 ring-line ring-inset">
      <p className="text-sm text-ink-muted">{label}</p>
      <p className="mt-1 text-2xl font-bold">{value}</p>
    </div>
  )
  return to ? (
    <Link to={to} className="block hover:opacity-90">
      {body}
    </Link>
  ) : (
    body
  )
}
