import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, ChevronLeft, RotateCcw, XCircle } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { PageContainer } from '@/components/layout/PageHeader'
import { Alert, Button, Card, CardBody, EmptyState, ProgressBar, Skeleton } from '@/components/ui'
import { ApiError, apiGet, apiSend } from '@/lib/api/client'
import { useTopic } from '@/lib/api/hooks'
import type { AnswerInput, AnswerResult, NextQuestion } from '@/lib/api/types'
import { ReportQuestion } from '@/components/content/ReportQuestion'
import { haptic } from '@/lib/haptics'
import { QuestionView } from './QuestionView'

/** Day 23: practise one question at a time, picked for the student's level. */
export function PracticePage() {
  const { topicId } = useParams()
  const topic = useTopic(topicId)
  const qc = useQueryClient()
  const [round, setRound] = useState(0)
  const next = useQuery({
    queryKey: ['practice-next', topicId, round],
    queryFn: () => apiGet<NextQuestion>(`/practice/topics/${topicId}/next`),
    enabled: Boolean(topicId),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  })
  const [answer, setAnswer] = useState<AnswerInput | null>(null)
  const [result, setResult] = useState<AnswerResult | null>(null)
  const started = useRef(0)
  const feedbackRef = useRef<HTMLDivElement>(null)

  const question = next.data?.question ?? null
  useEffect(() => {
    started.current = Date.now()
  }, [question?.id, round])

  const submit = useMutation({
    mutationFn: () =>
      apiSend<AnswerResult>('POST', '/practice/answers', {
        questionId: question!.id,
        topicId,
        answer,
        timeSpentMs: Math.min(Date.now() - started.current, 86_400_000),
      }),
    onSuccess: (r) => {
      setResult(r)
      haptic(r.progress.levelUp ? 'levelUp' : r.isCorrect ? 'success' : 'error')
      void qc.invalidateQueries({ queryKey: ['progress'] })
      void qc.invalidateQueries({ queryKey: ['topic', topicId] })
      void qc.invalidateQueries({ queryKey: ['missions'] })
      requestAnimationFrame(() => feedbackRef.current?.focus())
    },
  })

  const goNext = () => {
    setAnswer(null)
    setResult(null)
    submit.reset()
    setRound((r) => r + 1)
  }

  const back = topic.data ? (
    <Link to={`/app/topics/${topic.data.id}`} className="inline-flex items-center gap-1 text-sm font-medium text-brand-700 underline">
      <ChevronLeft className="h-4 w-4" aria-hidden="true" /> {topic.data.name}
    </Link>
  ) : null

  if (next.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-8 w-60" />
        <Skeleton className="mt-6 h-72" />
      </PageContainer>
    )
  }
  if (next.error) {
    const locked = next.error instanceof ApiError && next.error.code === 'chapter_locked'
    return (
      <PageContainer>
        {back}
        <div className="mt-4">
          <Alert tone={locked ? 'info' : 'danger'} title={locked ? 'This region is still locked' : 'Could not load a question'}>
            {next.error.message}
          </Alert>
        </div>
      </PageContainer>
    )
  }

  const mastery = Math.round(((result?.progress.mastery ?? topic.data?.mastery) || 0) * 100)
  return (
    <PageContainer>
      {back}
      <div className="mt-2 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-2xl font-bold sm:text-3xl">Practice{topic.data ? `: ${topic.data.name}` : ''}</h1>
        <div className="w-full max-w-xs">
          <ProgressBar value={mastery} label="Topic mastery" valueText={`${mastery}%`} tone="success" />
        </div>
      </div>

      {!question ? (
        <div className="mt-8">
          <EmptyState title="No practice questions here yet">
            Questions for this topic are written and checked by our subject expert before they appear.
          </EmptyState>
        </div>
      ) : (
        <Card className="mt-6">
          <CardBody className="py-6">
            {next.data?.reason === 'review' && (
              <p className="mb-3 inline-flex items-center gap-1 text-sm font-medium text-brand-700">
                <RotateCcw className="h-4 w-4" aria-hidden="true" /> Review: you missed this one earlier
              </p>
            )}
            <QuestionView question={question} value={answer} onChange={setAnswer} reveal={result} />

            {submit.error && (
              <div className="mt-4">
                <Alert tone="danger">
                  {submit.error instanceof ApiError ? (Object.values(submit.error.fields)[0] ?? submit.error.message) : 'Could not check your answer.'}
                </Alert>
              </div>
            )}

            {!result ? (
              <div className="mt-6 flex flex-wrap gap-3">
                <Button onClick={() => submit.mutate()} disabled={!answer} loading={submit.isPending}>
                  Check answer
                </Button>
                <Button variant="ghost" onClick={goNext}>
                  Skip
                </Button>
              </div>
            ) : (
              <div ref={feedbackRef} tabIndex={-1} className="mt-6 space-y-4 outline-none" aria-live="polite">
                <p className={`inline-flex items-center gap-2 text-lg font-bold ${result.isCorrect ? 'text-success-700' : 'text-danger-700'}`}>
                  {result.isCorrect ? <CheckCircle2 className="h-6 w-6" aria-hidden="true" /> : <XCircle className="h-6 w-6" aria-hidden="true" />}
                  {result.isCorrect ? 'Correct!' : 'Not quite.'}
                </p>
                <RewardPanel outcome={result.progress} />
                {result.explanationMd && (
                  <div className="rounded-lg bg-surface-sunken p-4">
                    <h2 className="text-base font-semibold">Explanation</h2>
                    <Markdown className="mt-2">{result.explanationMd}</Markdown>
                  </div>
                )}
                <Button onClick={goNext}>Next question</Button>
                <ReportQuestion questionId={question.id} />
              </div>
            )}
          </CardBody>
        </Card>
      )}
    </PageContainer>
  )
}
