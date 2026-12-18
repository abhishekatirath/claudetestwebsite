import { Award, Lock } from 'lucide-react'
import { StatTile } from '@/components/game/StatTile'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Card, CardBody, CardHeader, ProgressBar, Skeleton } from '@/components/ui'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { useBadges, useProgress, useStats, useXPHistory } from '@/lib/api/hooks'
import { cn } from '@/lib/cn'

const ruleName: Record<string, string> = {
  correct_answer: 'Correct answer',
  lesson_complete: 'Lesson completed',
  mission_complete: 'Mission completed',
  all_missions_bonus: 'All missions bonus',
  topic_mastered: 'Topic mastered',
  test_submitted: 'Test submitted',
  boss_defeated: 'Boss defeated',
}

/** Days 31-32 and 39-40: level, XP history, badges and topic performance. */
export function AchievementsPage() {
  const progress = useProgress()
  const badges = useBadges()
  const xp = useXPHistory()
  const stats = useStats(DEFAULT_SUBJECT)
  const p = progress.data
  const span = p ? Math.max(1, p.nextLevelXp - p.levelXp) : 1
  return (
    <PageContainer>
      <PageHeader title="Achievements" description="Your level, badges and how each topic is going." />
      {p && (
        <div className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
          <StatTile label="Level" value={p.level} hint={p.levelTitle} />
          <StatTile label="Total XP" value={p.totalXp} />
          <StatTile label="Topics mastered" value={p.topicsMastered} />
          <StatTile label="Best streak" value={`${p.longestStreak} d`} />
        </div>
      )}
      {p && (
        <div className="mt-4">
          <ProgressBar
            value={p.totalXp - p.levelXp}
            max={span}
            label={`Progress to level ${p.level + 1}`}
            valueText={`${p.totalXp - p.levelXp} / ${span} XP`}
            tone="xp"
          />
        </div>
      )}

      <h2 className="mt-10 text-xl font-semibold">Badges</h2>
      {badges.isPending ? (
        <Skeleton className="mt-4 h-40" />
      ) : badges.error ? (
        <Alert tone="danger">Could not load badges.</Alert>
      ) : (
        <ul className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          {badges.data.items.map((b) => (
            <li key={b.code}>
              <Card className={cn('h-full p-4', !b.earned && 'opacity-60')}>
                <div className="flex items-center gap-2">
                  {b.earned ? (
                    <Award className="h-6 w-6 text-xp-500" aria-hidden="true" />
                  ) : (
                    <Lock className="h-5 w-5 text-ink-subtle" aria-hidden="true" />
                  )}
                  <p className="font-semibold">{b.name}</p>
                </div>
                <p className="mt-1 text-sm text-ink-muted">{b.description}</p>
                <p className="mt-2 text-xs text-ink-subtle">
                  {b.earned && b.awardedAt ? `Earned ${new Date(b.awardedAt).toLocaleDateString()}` : 'Not earned yet'}
                </p>
              </Card>
            </li>
          ))}
        </ul>
      )}

      <div className="mt-10 grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader title="Topic performance" description="Mastery uses recent accuracy, overall accuracy and speed." />
          <CardBody>
            {stats.data && stats.data.topics.some((t) => t.attempts > 0) ? (
              <ul className="space-y-3">
                {stats.data.topics
                  .filter((t) => t.attempts > 0)
                  .map((t) => (
                    <li key={t.topicId}>
                      <ProgressBar
                        value={Math.round(t.mastery * 100)}
                        label={t.name}
                        valueText={`${Math.round(t.mastery * 100)}% · ${t.correct}/${t.attempts} correct`}
                        tone="success"
                      />
                    </li>
                  ))}
              </ul>
            ) : (
              <p className="text-ink-muted">Answer some practice questions to see your performance here.</p>
            )}
            {stats.data && stats.data.revisionDue.length > 0 && (
              <div className="mt-5">
                <h3 className="font-semibold">Due for revision</h3>
                <ul className="mt-2 list-disc pl-5 text-sm">
                  {stats.data.revisionDue.map((r) => (
                    <li key={r.topicId}>{r.name}</li>
                  ))}
                </ul>
              </div>
            )}
          </CardBody>
        </Card>
        <Card>
          <CardHeader title="Recent XP" />
          <CardBody>
            {xp.data && xp.data.items.length > 0 ? (
              <ul className="divide-y divide-line">
                {xp.data.items.map((x, i) => (
                  <li key={i} className="flex justify-between py-2 text-sm">
                    <span>{ruleName[x.rule] ?? x.rule}</span>
                    <span className="font-semibold text-xp-700">+{x.amount} XP</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-ink-muted">No XP yet. Complete a lesson or answer a question.</p>
            )}
          </CardBody>
        </Card>
      </div>
    </PageContainer>
  )
}
