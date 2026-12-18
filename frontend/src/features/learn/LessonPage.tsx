import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, ChevronLeft, Clock } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { PageContainer } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, buttonClasses, Card, CardBody, Skeleton } from '@/components/ui'
import { ApiError, apiSend } from '@/lib/api/client'
import type { LessonState } from '@/lib/api/types'

/**
 * Day 22: the lesson viewer. Opening the lesson starts it on the server;
 * "Mark complete" unlocks after the lesson's minimum reading time.
 */
export function LessonPage() {
  const { lessonId } = useParams()
  const qc = useQueryClient()
  const start = useQuery({
    queryKey: ['lesson-state', lessonId],
    queryFn: () => apiSend<LessonState>('POST', `/lessons/${lessonId}/start`),
    enabled: Boolean(lessonId),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    retry: false,
  })
  const complete = useMutation({
    mutationFn: () => apiSend<LessonState>('POST', `/lessons/${lessonId}/complete`),
    onSuccess: (s) => {
      qc.setQueryData(['lesson-state', lessonId], s)
      void qc.invalidateQueries({ queryKey: ['progress'] })
      void qc.invalidateQueries({ queryKey: ['missions'] })
    },
  })
  const waitLeft = useSecondsUntil(start.data?.canCompleteAt)

  if (start.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-10 w-96 max-w-full" />
        <Skeleton className="mt-6 h-80" />
      </PageContainer>
    )
  }
  if (start.error) {
    const e = start.error
    const msg =
      e instanceof ApiError && e.status === 404
        ? 'This lesson does not exist or is not published yet.'
        : e instanceof ApiError && e.code === 'chapter_locked'
          ? e.message
          : 'Could not open the lesson. Please reload.'
    return (
      <PageContainer>
        <Alert tone={e instanceof ApiError && e.code === 'chapter_locked' ? 'info' : 'danger'}>{msg}</Alert>
      </PageContainer>
    )
  }

  const { lesson, completedAt } = start.data
  const outcome = complete.data?.progress
  return (
    <PageContainer>
      <Link to={`/app/topics/${lesson.topicId}`} className="inline-flex items-center gap-1 text-sm font-medium text-brand-700 underline">
        <ChevronLeft className="h-4 w-4" aria-hidden="true" /> Back to topic
      </Link>
      <article className="mx-auto mt-4 max-w-3xl">
        <header>
          <h1 className="text-3xl font-bold">{lesson.title}</h1>
          <div className="mt-3 flex flex-wrap gap-2 text-sm">
            <Badge tone="neutral">
              <Clock className="mr-1 inline h-3.5 w-3.5" aria-hidden="true" />
              {lesson.estMinutes} min
            </Badge>
            {completedAt && <Badge tone="success">Completed</Badge>}
          </div>
          {lesson.learningObjective && <p className="mt-3 text-ink-muted">Goal: {lesson.learningObjective}</p>}
        </header>
        <Card className="mt-6">
          <CardBody className="py-6">
            <Markdown>{lesson.bodyMd}</Markdown>
          </CardBody>
        </Card>

        <div className="mt-6 space-y-4">
          {outcome && <RewardPanel outcome={outcome} />}
          {complete.error && <Alert tone="warning">{complete.error.message}</Alert>}
          {completedAt ? (
            <div className="flex flex-wrap items-center gap-3">
              <p className="inline-flex items-center gap-2 font-semibold text-success-700">
                <CheckCircle2 className="h-5 w-5" aria-hidden="true" /> Lesson complete
              </p>
              <Link to={`/app/practice/${lesson.topicId}`} className={buttonClasses('primary')}>
                Practise this topic
              </Link>
            </div>
          ) : (
            <div className="flex flex-wrap items-center gap-3">
              <Button onClick={() => complete.mutate()} disabled={waitLeft > 0} loading={complete.isPending}>
                Mark complete
              </Button>
              {waitLeft > 0 && (
                <span className="text-sm text-ink-muted" aria-live="polite">
                  Available in {waitLeft}s. Take your time reading.
                </span>
              )}
            </div>
          )}
        </div>
      </article>
    </PageContainer>
  )
}

/** Seconds until a time, ticking once a second. */
function useSecondsUntil(iso: string | undefined) {
  const [now, setNow] = useState(() => Date.now())
  const target = iso ? new Date(iso).getTime() : 0
  useEffect(() => {
    if (!target || target <= Date.now()) return
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [target])
  return Math.max(0, Math.ceil((target - now) / 1000))
}
