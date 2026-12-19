import { CheckCircle2, Flame, Target } from 'lucide-react'
import { Link } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, buttonClasses, Card, CardBody, ProgressBar, Skeleton } from '@/components/ui'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { useMissions, useProgress } from '@/lib/api/hooks'
import { missionLink } from './missionLinks'

/** Day 36: today's missions and the study streak. */
export function MissionsPage() {
  const missions = useMissions()
  const progress = useProgress()
  return (
    <PageContainer>
      <PageHeader title="Daily Missions" description="New missions every day. Finish them all for a bonus." />
      <div className="mt-6 flex flex-wrap items-center gap-3">
        <span className="inline-flex items-center gap-2 rounded-full bg-xp-100 px-4 py-2 font-semibold text-xp-700">
          <Flame className="h-5 w-5" aria-hidden="true" /> {progress.data?.currentStreak ?? 0}-day streak
        </span>
        <span className="text-sm text-ink-muted">Best: {progress.data?.longestStreak ?? 0} days</span>
      </div>
      {missions.isPending ? (
        <Skeleton className="mt-6 h-48" />
      ) : missions.error ? (
        <div className="mt-6">
          <Alert tone="danger">Could not load missions.</Alert>
        </div>
      ) : (
        <ul className="mt-6 grid gap-3 sm:grid-cols-2">
          {missions.data.items.map((m) => (
            <li key={m.code}>
              <Card className={m.completed ? 'ring-success-600/40' : undefined}>
                <CardBody>
                  <div className="flex items-start gap-3">
                    {m.completed ? (
                      <CheckCircle2 className="mt-0.5 h-6 w-6 text-success-600" aria-hidden="true" />
                    ) : (
                      <Target className="mt-0.5 h-6 w-6 text-brand-600" aria-hidden="true" />
                    )}
                    <div className="min-w-0 flex-1">
                      <p className="font-semibold">{m.title}</p>
                      <p className="text-sm text-ink-muted">+{m.xpReward} XP</p>
                      <ProgressBar
                        className="mt-3"
                        value={m.progress}
                        max={m.target}
                        label={m.title}
                        showLabel={false}
                        valueText={`${m.progress} of ${m.target}`}
                        tone={m.completed ? 'success' : 'brand'}
                      />
                      <p className="mt-1 text-xs text-ink-subtle">
                        {m.completed ? 'Done' : `${m.progress} / ${m.target}`}
                      </p>
                      {!m.completed && (
                        <Link
                          to={missionLink(m.code).to}
                          className="mt-2 inline-block text-sm font-semibold text-brand-700 underline-offset-2 hover:underline"
                          aria-label={`${missionLink(m.code).label} for: ${m.title}`}
                        >
                          {missionLink(m.code).label}
                        </Link>
                      )}
                    </div>
                  </div>
                </CardBody>
              </Card>
            </li>
          ))}
        </ul>
      )}
      <div className="mt-8 flex flex-wrap gap-3">
        <Link to="/app/world" className={buttonClasses('primary')}>
          Explore the world
        </Link>
        <Link to={`/app/map/${DEFAULT_SUBJECT}`} className={buttonClasses('secondary')}>
          Open the map
        </Link>
      </div>
    </PageContainer>
  )
}
