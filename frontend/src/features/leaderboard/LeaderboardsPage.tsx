import { useQuery } from '@tanstack/react-query'
import { Medal } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Card, CardBody, EmptyState, Skeleton } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { ApiError, apiGet } from '@/lib/api/client'
import type { Leaderboard } from '@/lib/api/types'
import { cn } from '@/lib/cn'

const kinds = {
  accuracy: { label: 'Accuracy', help: 'Share of correct answers this week', fmt: (v: number) => `${Math.round(v * 100)}%` },
  consistency: { label: 'Consistency', help: 'Days studied this week', fmt: (v: number) => `${v} day${v === 1 ? '' : 's'}` },
  mastery: { label: 'Topics mastered', help: 'Topics mastered this week', fmt: (v: number) => String(v) },
} as const
type Kind = keyof typeof kinds

/** Day 68: weekly boards. Display names only; there is no all-time XP board. */
export function LeaderboardsPage() {
  const { profile } = useAuth()
  const [kind, setKind] = useState<Kind>('consistency')
  const board = useQuery({ queryKey: ['leaderboard', kind], queryFn: () => apiGet<Leaderboard>(`/leaderboards/${kind}`) })
  const k = kinds[kind]
  return (
    <PageContainer>
      <PageHeader
        title="Leaderboards"
        description="Weekly rankings that reward steady work, reset every Monday. Only display names are shown."
      />
      {profile && !profile.leaderboardOptIn && (
        <div className="mt-4">
          <Alert tone="info">
            You are hidden from leaderboards. You can change this in <Link to="/app/profile" className="underline">Profile</Link>.
          </Alert>
        </div>
      )}
      <div role="tablist" aria-label="Leaderboard" className="mt-6 flex flex-wrap gap-2">
        {(Object.keys(kinds) as Kind[]).map((key) => (
          <button
            key={key}
            role="tab"
            aria-selected={kind === key}
            onClick={() => setKind(key)}
            className={cn('min-h-11 rounded-full px-4 text-sm font-medium ring-1 ring-inset', kind === key ? 'bg-brand-600 text-white ring-brand-600' : 'ring-line-strong')}
          >
            {kinds[key].label}
          </button>
        ))}
      </div>
      <p className="mt-3 text-sm text-ink-muted">
        {k.help}
        {kind === 'accuracy' && board.data ? ` (at least ${board.data.minAnswers} answers to appear)` : ''}.
      </p>
      {board.isPending ? (
        <Skeleton className="mt-4 h-64" />
      ) : board.error ? (
        <div className="mt-4">
          <Alert tone={board.error instanceof ApiError && board.error.code === 'leaderboards_off' ? 'info' : 'danger'}>
            {board.error instanceof ApiError ? board.error.message : 'Could not load the leaderboard.'}
          </Alert>
        </div>
      ) : board.data.items.length === 0 ? (
        <div className="mt-4">
          <EmptyState title="No one on this board yet">Keep studying this week to be the first.</EmptyState>
        </div>
      ) : (
        <Card className="mt-4">
          <CardBody>
            <ol className="divide-y divide-line">
              {board.data.items.map((e) => (
                <li key={`${e.rank}-${e.displayName}`} className={cn('flex items-center gap-3 py-3', e.me && 'font-semibold')}>
                  <span className="w-8 text-right tabular-nums">{e.rank}</span>
                  {e.rank <= 3 ? <Medal className="h-5 w-5 text-xp-500" aria-label={`Rank ${e.rank}`} /> : <span className="w-5" />}
                  <span className="min-w-0 flex-1 truncate">
                    {e.displayName}
                    {e.me ? ' (you)' : ''}
                  </span>
                  <span className="tabular-nums">{k.fmt(e.value)}</span>
                </li>
              ))}
            </ol>
            {board.data.me && !board.data.items.some((e) => e.me) && (
              <p className="mt-3 border-t border-line pt-3 text-sm">
                Your rank: {board.data.me.rank} ({k.fmt(board.data.me.value)})
              </p>
            )}
          </CardBody>
        </Card>
      )}
    </PageContainer>
  )
}
