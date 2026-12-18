import { Crown, Lock, Timer } from 'lucide-react'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, Card, CardBody, CardHeader, Skeleton } from '@/components/ui'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { useBosses, useSubjectMap } from '@/lib/api/hooks'
import { useStartTest } from './useStartTest'

/** Timed topic tests and region boss challenges (Days 27-29, 37). */
export function TestsPage() {
  const map = useSubjectMap(DEFAULT_SUBJECT)
  const bosses = useBosses()
  const start = useStartTest()
  const beaten = new Set(bosses.data?.items.map((b) => b.chapterId))
  return (
    <PageContainer>
      <PageHeader
        title="Tests"
        description="Timed, GATE-style tests. Wrong single-answer MCQs lose one third of their marks; MSQ and numerical questions have no negative marks."
      />
      {start.error && (
        <div className="mt-4">
          <Alert tone="warning">{start.error.message}</Alert>
        </div>
      )}
      {map.isPending ? (
        <Skeleton className="mt-6 h-64" />
      ) : map.error ? (
        <div className="mt-6">
          <Alert tone="danger">Could not load tests.</Alert>
        </div>
      ) : (
        <div className="mt-6 space-y-4">
          {map.data.chapters.map((c) => (
            <Card key={c.id}>
              <CardHeader
                title={
                  <span className="inline-flex flex-wrap items-center gap-2">
                    {c.unlocked === false && <Lock className="h-4 w-4 text-ink-subtle" aria-hidden="true" />}
                    {c.name}
                    {beaten.has(c.id) && <Badge tone="success">Boss defeated</Badge>}
                  </span>
                }
                description={c.part}
                action={
                  c.unlocked === false ? undefined : (
                    <Button size="sm" variant="reward" onClick={() => start.mutate({ chapterId: c.id })} disabled={start.isPending}>
                      <Crown className="h-4 w-4" aria-hidden="true" /> Boss challenge
                    </Button>
                  )
                }
              />
              {c.unlocked !== false && (
                <CardBody>
                  <ul className="grid gap-2 sm:grid-cols-2">
                    {c.topics.map((t) => (
                      <li key={t.id}>
                        <button
                          type="button"
                          onClick={() => start.mutate({ topicId: t.id })}
                          disabled={start.isPending}
                          className="flex min-h-11 w-full items-center gap-2 rounded-lg p-3 text-left ring-1 ring-inset ring-line hover:bg-surface-sunken"
                        >
                          <Timer className="h-4 w-4 shrink-0 text-brand-600" aria-hidden="true" />
                          <span className="min-w-0 flex-1">{t.name}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                </CardBody>
              )}
            </Card>
          ))}
        </div>
      )}
    </PageContainer>
  )
}
