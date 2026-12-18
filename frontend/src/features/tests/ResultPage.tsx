import { ChevronLeft } from 'lucide-react'
import { useEffect } from 'react'
import { Link, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { StatTile } from '@/components/game/StatTile'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, buttonClasses, Card, CardBody, Skeleton } from '@/components/ui'
import { ApiError } from '@/lib/api/client'
import { useResult } from '@/lib/api/hooks'
import { QuestionView } from '@/features/practice/QuestionView'
import { rememberTestResult } from '@/features/world/emotions'
import { haptic } from '@/lib/haptics'

/** Day 29: score, accuracy and a question-by-question review. */
export function ResultPage() {
  const { attemptId } = useParams()
  const result = useResult(attemptId)
  const data = result.data
  // Tell the 3D world how it went, so Oscar can react, and buzz the phone.
  useEffect(() => {
    if (!data || data.status === 'in_progress') return
    const passed = data.passed ?? (data.maxScore > 0 && data.score / data.maxScore >= 0.6)
    rememberTestResult(passed)
    haptic(passed ? 'victory' : 'error')
  }, [data])
  if (result.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-10 w-72" />
        <Skeleton className="mt-6 h-40" />
      </PageContainer>
    )
  }
  if (result.error) {
    const inProgress = result.error instanceof ApiError && result.error.code === 'attempt_in_progress'
    return (
      <PageContainer>
        <Alert tone={inProgress ? 'info' : 'danger'}>
          {inProgress ? (
            <>
              This test is still running. <Link className="underline" to={`/app/attempts/${attemptId}`}>Go back to the test</Link>.
            </>
          ) : (
            'Could not load the result.'
          )}
        </Alert>
      </PageContainer>
    )
  }
  const r = result.data
  const answered = r.correct + r.wrong
  const accuracy = answered ? Math.round((r.correct / answered) * 100) : 0
  const mins = Math.floor(r.timeTakenSec / 60)
  return (
    <PageContainer>
      <Link
        to={r.topicId ? `/app/topics/${r.topicId}` : '/app/world'}
        className="inline-flex items-center gap-1 text-sm font-medium text-brand-700 underline"
      >
        <ChevronLeft className="h-4 w-4" aria-hidden="true" /> {r.topicId ? 'Back to topic' : 'Back to the world'}
      </Link>
      <div className="mt-2">
        <PageHeader
          title={r.kind === 'boss' ? (r.passed ? 'Boss defeated!' : 'The boss held the gate') : 'Test result'}
          description={`${r.title}${r.status === 'expired' ? ' · submitted automatically when time ran out' : ''}`}
        />
      </div>
      {r.kind === 'boss' && (
        <div className="mt-4">
          <Alert tone={r.passed ? 'success' : 'warning'} title={r.passed ? 'You beat the region boss' : 'Not this time'}>
            {r.passed
              ? 'Your score passed the boss challenge.'
              : 'You need at least 60% of the marks. Review the explanations below and try again.'}
          </Alert>
        </div>
      )}
      <div className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <StatTile label="Score" value={`${fmt(r.score)} / ${fmt(r.maxScore)}`} />
        <StatTile label="Correct" value={String(r.correct)} />
        <StatTile label="Wrong" value={String(r.wrong)} />
        <StatTile label="Accuracy" value={`${accuracy}%`} hint={`${r.unanswered} unanswered · ${mins} min`} />
      </div>
      {r.progress && (
        <div className="mt-4">
          <RewardPanel outcome={r.progress} />
        </div>
      )}

      <h2 className="mt-10 text-xl font-semibold">Review</h2>
      <ol className="mt-4 space-y-4">
        {r.questions.map((q) => (
          <li key={q.question.id}>
            <Card>
              <CardBody className="py-5">
                <p
                  className={`mb-2 text-sm font-semibold ${q.isCorrect === null ? 'text-ink-muted' : q.isCorrect ? 'text-success-700' : 'text-danger-700'}`}
                >
                  {q.isCorrect === null ? 'Not answered' : q.isCorrect ? 'Correct' : 'Wrong'} · {fmt(q.marksAwarded)} mark
                  {Math.abs(q.marksAwarded) === 1 ? '' : 's'}
                </p>
                <QuestionView heading={`Question ${q.number}`} question={q.question} value={q.answer} onChange={() => {}} reveal={q} />
                {q.explanationMd && (
                  <div className="mt-4 rounded-lg bg-surface-sunken p-4">
                    <h3 className="text-base font-semibold">Explanation</h3>
                    <Markdown className="mt-2">{q.explanationMd}</Markdown>
                  </div>
                )}
              </CardBody>
            </Card>
          </li>
        ))}
      </ol>
      <div className="mt-8 flex flex-wrap gap-3">
        {r.topicId && (
          <Link to={`/app/practice/${r.topicId}`} className={buttonClasses('primary')}>
            Practise this topic
          </Link>
        )}
        <Link to="/app" className={buttonClasses('secondary')}>
          Dashboard
        </Link>
      </div>
    </PageContainer>
  )
}

const fmt = (n: number) => (Number.isInteger(n) ? String(n) : n.toFixed(2))
