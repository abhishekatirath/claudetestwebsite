import { BookOpen, ChevronLeft, Clock, Lock, PenLine, Timer } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, buttonClasses, Card, CardBody, CardHeader, EmptyState, ProgressBar, Skeleton } from '@/components/ui'
import { ApiError } from '@/lib/api/client'
import { useTopic } from '@/lib/api/hooks'
import { useStartTest } from '@/features/tests/useStartTest'

/** Day 20: one topic with its objectives, lessons and practice. */
export function TopicPage() {
  const { topicId } = useParams()
  const topic = useTopic(topicId)
  const startTest = useStartTest()

  if (topic.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-10 w-80" />
        <Skeleton className="mt-6 h-48" />
      </PageContainer>
    )
  }
  if (topic.error) {
    const notFound = topic.error instanceof ApiError && topic.error.status === 404
    return (
      <PageContainer>
        <Alert tone="danger">{notFound ? 'This topic does not exist.' : 'Could not load the topic. Please reload.'}</Alert>
      </PageContainer>
    )
  }

  const t = topic.data
  const mastery = Math.round((t.mastery ?? 0) * 100)
  const locked = t.unlocked === false
  return (
    <PageContainer>
      <nav aria-label="Breadcrumb" className="mb-4 text-sm">
        <Link to={`/app/map/${t.subject.slug}`} className="inline-flex items-center gap-1 font-medium text-brand-700 underline">
          <ChevronLeft className="h-4 w-4" aria-hidden="true" />
          {t.subject.name}
        </Link>
        <span className="text-ink-subtle"> / {t.chapter.name}</span>
      </nav>
      <PageHeader title={t.name} description={`Part of ${t.chapter.name}.`} />

      {locked && (
        <div className="mt-6">
          <Alert tone="info" title="This region is still locked">
            Build mastery in the earlier regions first. You can read lessons here, but practice and tests open when the region unlocks.
          </Alert>
        </div>
      )}

      <div className="mt-8 grid gap-4 lg:grid-cols-3">
        <div className="space-y-4 lg:col-span-2">
          <Card>
            <CardHeader title="What you will learn" />
            <CardBody>
              {t.learningObjectives.length > 0 ? (
                <ul className="list-disc space-y-1 pl-5">
                  {t.learningObjectives.map((o) => (
                    <li key={o}>{o}</li>
                  ))}
                </ul>
              ) : (
                <p className="text-ink-muted">Learning objectives for this topic are being written and reviewed by our subject expert.</p>
              )}
            </CardBody>
          </Card>

          <Card>
            <CardHeader
              title={
                <span className="inline-flex items-center gap-2">
                  <BookOpen className="h-5 w-5 text-brand-600" aria-hidden="true" /> Lessons
                </span>
              }
            />
            <CardBody>
              {t.lessons.length === 0 ? (
                <EmptyState title="Lessons are on the way">
                  Each lesson is checked by a qualified Civil Engineering expert before it appears here.
                </EmptyState>
              ) : (
                <ul className="space-y-2">
                  {t.lessons.map((l) => (
                    <li key={l.id}>
                      <Link
                        to={`/app/lessons/${l.id}`}
                        className="flex min-h-11 items-center gap-3 rounded-lg p-3 ring-1 ring-inset ring-line hover:bg-surface-sunken"
                      >
                        <span className="min-w-0 flex-1 font-medium">{l.title}</span>
                        <span className="inline-flex items-center gap-1 text-sm text-ink-muted">
                          <Clock className="h-4 w-4" aria-hidden="true" />
                          {l.estMinutes} min
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>
        </div>

        <div className="space-y-4">
          <Card>
            <CardHeader title="Your mastery" />
            <CardBody>
              <ProgressBar value={mastery} label={`${t.name} mastery`} valueText={`${mastery}%`} tone="success" />
              <p className="mt-2 text-sm text-ink-muted">
                {t.attempts ? `${t.attempts} questions answered.` : 'Answer practice questions to build mastery.'}
              </p>
            </CardBody>
          </Card>
          <Card>
            <CardHeader
              title={
                <span className="inline-flex items-center gap-2">
                  <PenLine className="h-5 w-5 text-brand-600" aria-hidden="true" /> Practice
                </span>
              }
            />
            <CardBody>
              <p className="text-sm text-ink-muted">
                {t.publishedQuestions > 0 ? `${t.publishedQuestions} reviewed questions available.` : 'Reviewed questions for this topic are on the way.'}
              </p>
              {locked || t.publishedQuestions === 0 ? (
                <span className={buttonClasses('secondary', 'md', 'mt-4 w-full cursor-not-allowed opacity-60')} aria-disabled="true">
                  {locked && <Lock className="h-4 w-4" aria-hidden="true" />} Practice not open yet
                </span>
              ) : (
                <>
                  <Link to={`/app/practice/${t.id}`} className={buttonClasses('primary', 'md', 'mt-4 w-full')}>
                    Start practice
                  </Link>
                  <Button
                    variant="secondary"
                    className="mt-2 w-full"
                    loading={startTest.isPending}
                    onClick={() => startTest.mutate({ topicId: t.id })}
                  >
                    <Timer className="h-4 w-4" aria-hidden="true" /> Take a timed topic test
                  </Button>
                  {startTest.error && (
                    <p role="alert" className="mt-2 text-sm text-danger-700">
                      {startTest.error.message}
                    </p>
                  )}
                </>
              )}
              <p className="mt-3">
                <Badge tone="warning">Practice questions are original and not official GATE questions</Badge>
              </p>
            </CardBody>
          </Card>
        </div>
      </div>
    </PageContainer>
  )
}
