import { ArrowRight, BookOpen, Flame, ListChecks, Target } from 'lucide-react'
import { Link } from 'react-router'
import { StatTile } from '@/components/game/StatTile'
import { XPBar } from '@/components/game/XPBar'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, buttonClasses, Card, CardBody, CardHeader, EmptyState, Skeleton } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { useExamSubjects, useMyExam, useProgress } from '@/lib/api/hooks'

function daysUntil(date: string | null): number | null {
  if (!date) return null
  const ms = new Date(`${date}T00:00:00`).getTime() - new Date().setHours(0, 0, 0, 0)
  return Math.max(0, Math.round(ms / 86_400_000))
}

/** Day 16: the student's home screen. */
export function DashboardPage() {
  const { user, profile } = useAuth()
  const progress = useProgress()
  const { exam } = useMyExam()
  const subjects = useExamSubjects(exam?.slug)
  const p = progress.data
  const left = daysUntil(profile?.targetExamDate ?? null)

  return (
    <PageContainer>
      <PageHeader
        title={`Hi, ${user?.displayName ?? 'there'}`}
        description={exam ? `Preparing for ${exam.name}.` : 'Choose an exam to get started.'}
        actions={
          <Link to="/app/profile" className={buttonClasses('secondary', 'sm')}>
            Study settings
          </Link>
        }
      />

      <div className="mt-8 grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader title={p ? `Level ${p.level} · ${p.levelTitle}` : 'Your level'} description="XP comes from lessons, practice and tests." />
          <CardBody>
            {progress.isPending && <Skeleton className="h-10" />}
            {progress.error && <Alert tone="danger">Could not load your progress.</Alert>}
            {p && (
              <XPBar
                level={p.level}
                xpIntoLevel={p.totalXp - p.levelXp}
                xpForLevel={Math.max(1, p.nextLevelXp - p.levelXp)}
              />
            )}
          </CardBody>
        </Card>
        <div className="grid grid-cols-2 gap-4">
          <StatTile
            label="Study streak"
            value={
              <span className="inline-flex items-center gap-1">
                <Flame className="h-5 w-5 text-xp-500" aria-hidden="true" />
                {p?.currentStreak ?? 0}
              </span>
            }
            hint={p ? `Best ${p.longestStreak}` : undefined}
          />
          <StatTile label="Topics mastered" value={p?.topicsMastered ?? 0} />
          <StatTile label="Daily goal" value={profile?.dailyMinutes ? `${profile.dailyMinutes} min` : '—'} />
          <StatTile label="Days to exam" value={left ?? '—'} hint={left === null ? 'Add a date in settings' : undefined} />
        </div>
      </div>

      <div className="mt-8 grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader
            title={
              <span className="inline-flex items-center gap-2">
                <ListChecks className="h-5 w-5 text-brand-600" aria-hidden="true" /> Today's missions
              </span>
            }
          />
          <CardBody>
            <EmptyState title="Missions start soon">
              Daily missions picked from your weak topics arrive once practice opens. For now, explore the syllabus map.
            </EmptyState>
          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title={
              <span className="inline-flex items-center gap-2">
                <BookOpen className="h-5 w-5 text-brand-600" aria-hidden="true" /> Your subjects
              </span>
            }
          />
          <CardBody>
            {subjects.isPending && <Skeleton className="h-16" />}
            {subjects.data?.items.length === 0 && <EmptyState title="No subjects yet">The syllabus for this exam is being prepared.</EmptyState>}
            <ul className="space-y-3">
              {subjects.data?.items.map((s) => (
                <li key={s.id}>
                  <Link
                    to={`/app/map/${s.slug}`}
                    className="flex items-center gap-3 rounded-xl p-3 ring-1 ring-inset ring-line hover:bg-surface-sunken"
                  >
                    <Target className="h-6 w-6 shrink-0 text-xp-500" aria-hidden="true" />
                    <span className="min-w-0 flex-1">
                      <span className="block font-semibold">{s.name}</span>
                      <span className="block text-sm text-ink-muted">
                        {s.chapterCount} chapters · {s.topicCount} topics
                      </span>
                    </span>
                    <ArrowRight className="h-5 w-5 text-ink-subtle" aria-hidden="true" />
                  </Link>
                </li>
              ))}
            </ul>
            {subjects.data && subjects.data.items.length > 0 && (
              <p className="mt-4 text-sm text-ink-muted">
                <Badge tone="warning">Draft</Badge> Syllabus outline is being checked against the official document by our subject expert.
              </p>
            )}
          </CardBody>
        </Card>
      </div>
    </PageContainer>
  )
}
