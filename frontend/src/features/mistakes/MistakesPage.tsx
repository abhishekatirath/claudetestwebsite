import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, ChevronLeft, Skull, Swords, XCircle } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, buttonClasses, Card, CardBody, EmptyState, ProgressBar, Skeleton } from '@/components/ui'
import { QuestionView } from '@/features/practice/QuestionView'
import { haptic } from '@/lib/haptics'
import { apiGet, apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import type { AnswerInput, AnswerResult, Mistake, MistakeCategory, MistakeDetail, MistakeProgress, StudentQuestion } from '@/lib/api/types'
import { cn } from '@/lib/cn'

const categoryLabels: Record<MistakeCategory, string> = {
  uncategorised: 'Not sorted yet',
  conceptual: 'Concept not clear',
  calculation: 'Calculation slip',
  formula: 'Wrong or forgotten formula',
  misreading: 'Misread the question',
  time_management: 'Rushed / ran out of time',
  guessing: 'Guessed',
  forgotten: 'Knew it, forgot it',
}

type List = { items: Mistake[]; open: number; defeated: number }

/** Day 42: every wrong answer becomes a mistake to defeat with follow-ups. */
export function MistakesPage() {
  const [tab, setTab] = useState<'open' | 'defeated'>('open')
  const list = useQuery({ queryKey: ['mistakes', tab], queryFn: () => apiGet<List>(`/me/mistakes?status=${tab}`) })
  return (
    <PageContainer>
      <PageHeader
        title="Mistake Library"
        description="Each mistake is a monster to defeat. Read the explanation, then answer follow-up questions on the same topic correctly."
      />
      <div role="tablist" aria-label="Mistakes" className="mt-6 inline-flex rounded-lg bg-surface-sunken p-1">
        {(['open', 'defeated'] as const).map((t) => (
          <button
            key={t}
            role="tab"
            aria-selected={tab === t}
            onClick={() => setTab(t)}
            className={cn('min-h-11 rounded-md px-4 text-sm font-semibold', tab === t ? 'bg-surface shadow-sm' : 'text-ink-muted')}
          >
            {t === 'open' ? `To defeat (${list.data?.open ?? '…'})` : `Defeated (${list.data?.defeated ?? '…'})`}
          </button>
        ))}
      </div>
      {list.isPending ? (
        <Skeleton className="mt-6 h-48" />
      ) : list.error ? (
        <div className="mt-6">
          <Alert tone="danger">Could not load your mistakes.</Alert>
        </div>
      ) : list.data.items.length === 0 ? (
        <div className="mt-6">
          <EmptyState title={tab === 'open' ? 'No mistakes to defeat' : 'Nothing defeated yet'}>
            {tab === 'open' ? 'Wrong answers in practice and tests appear here.' : 'Defeat a mistake by answering two follow-ups correctly in a row.'}
          </EmptyState>
        </div>
      ) : (
        <ul className="mt-6 grid gap-3 sm:grid-cols-2">
          {list.data.items.map((m) => (
            <li key={m.id}>
              <Link to={`/app/mistakes/${m.id}`} className="block rounded-xl focus-visible:outline-2">
                <Card className="h-full transition hover:ring-brand-300">
                  <CardBody>
                    <div className="flex items-start gap-3">
                      <Skull className={cn('mt-0.5 h-6 w-6 shrink-0', m.status === 'defeated' ? 'text-success-600' : 'text-danger-600')} aria-hidden="true" />
                      <div className="min-w-0 flex-1">
                        <p className="text-sm text-ink-muted">{m.topicName}</p>
                        <p className="mt-1 line-clamp-2 font-medium">{m.preview.replace(/[*#>$`]/g, '')}</p>
                        <div className="mt-2 flex flex-wrap gap-2">
                          <Badge tone={m.category === 'uncategorised' ? 'neutral' : 'brand'}>{categoryLabels[m.category]}</Badge>
                          {m.status === 'defeated' ? (
                            <Badge tone="success">Defeated</Badge>
                          ) : (
                            <Badge tone="warning">
                              {m.followupsCorrect}/{m.followupsRequired} follow-ups
                            </Badge>
                          )}
                        </div>
                      </div>
                    </div>
                  </CardBody>
                </Card>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </PageContainer>
  )
}

/** One mistake: what you answered, the right answer, why, and the battle. */
export function MistakeDetailPage() {
  const { mistakeId } = useParams()
  const qc = useQueryClient()
  const detail = useQuery({ queryKey: ['mistake', mistakeId], queryFn: () => apiGet<MistakeDetail>(`/mistakes/${mistakeId}`) })
  const sort = useMutation({
    mutationFn: (category: MistakeCategory) => apiSend('PATCH', `/mistakes/${mistakeId}`, { category }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['mistake', mistakeId] })
      void qc.invalidateQueries({ queryKey: ['mistakes'] })
    },
  })
  const [battle, setBattle] = useState(false)

  const back = (
    <Link to="/app/mistakes" className="inline-flex items-center gap-1 text-sm font-medium text-brand-700 underline">
      <ChevronLeft className="h-4 w-4" aria-hidden="true" /> Mistake Library
    </Link>
  )
  if (detail.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-72" />
      </PageContainer>
    )
  }
  if (detail.error) {
    return (
      <PageContainer>
        {back}
        <div className="mt-4">
          <Alert tone="danger">{errorText(detail.error, 'Could not load this mistake.')}</Alert>
        </div>
      </PageContainer>
    )
  }
  const m = detail.data
  return (
    <PageContainer>
      {back}
      <h1 className="mt-2 text-2xl font-bold sm:text-3xl">Mistake in {m.topicName}</h1>
      <Card className="mt-6">
        <CardBody className="space-y-4 py-6">
          <QuestionView
            question={m.question}
            value={m.yourAnswer}
            onChange={() => {}}
            reveal={{ correctOptionIds: m.correctOptionIds, numericMin: m.numericMin, numericMax: m.numericMax, explanationMd: m.explanationMd }}
            heading="Your answer is marked; the correct one is ticked"
          />
          {m.explanationMd && (
            <div className="rounded-lg bg-surface-sunken p-4">
              <h2 className="text-base font-semibold">Why</h2>
              <Markdown className="mt-2">{m.explanationMd}</Markdown>
            </div>
          )}
          <div>
            <label htmlFor="category" className="block text-sm font-medium">
              What went wrong?
            </label>
            <select
              id="category"
              className="mt-1 min-h-11 w-full max-w-sm rounded-lg bg-surface px-3 ring-1 ring-line-strong ring-inset"
              value={m.category}
              onChange={(e) => sort.mutate(e.target.value as MistakeCategory)}
            >
              {Object.entries(categoryLabels).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            {sort.error && <p className="mt-1 text-sm text-danger-700">{errorText(sort.error)}</p>}
          </div>
        </CardBody>
      </Card>

      {m.status === 'defeated' ? (
        <div className="mt-6">
          <Alert tone="success" title="Defeated!">
            You answered the follow-ups correctly. This topic will still come back in revision.
          </Alert>
        </div>
      ) : battle ? (
        <FollowUp mistake={m} />
      ) : (
        <div className="mt-6">
          <Button variant="reward" size="lg" onClick={() => setBattle(true)}>
            <Swords className="h-5 w-5" aria-hidden="true" /> Defeat this mistake
          </Button>
          <p className="mt-2 text-sm text-ink-muted">
            Answer {m.followupsRequired} follow-up questions on this topic correctly in a row.
          </p>
        </div>
      )}
    </PageContainer>
  )
}

function FollowUp({ mistake }: { mistake: MistakeDetail }) {
  const qc = useQueryClient()
  const [round, setRound] = useState(0)
  const next = useQuery({
    queryKey: ['mistake-next', mistake.id, round],
    queryFn: () => apiGet<{ question: StudentQuestion | null; mistakeId: string }>(`/mistakes/${mistake.id}/next`),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  })
  const [answer, setAnswer] = useState<AnswerInput | null>(null)
  const [result, setResult] = useState<(AnswerResult & { mistake?: MistakeProgress }) | null>(null)
  const started = useRef(0)
  const q = next.data?.question ?? null
  useEffect(() => {
    started.current = Date.now()
  }, [q?.id])
  const submit = useMutation({
    mutationFn: () =>
      apiSend<AnswerResult & { mistake?: MistakeProgress }>('POST', '/practice/answers', {
        questionId: q!.id,
        answer,
        mistakeId: mistake.id,
        timeSpentMs: Math.min(Date.now() - started.current, 86_400_000),
      }),
    onSuccess: (r) => {
      setResult(r)
      haptic(r.mistake?.status === 'defeated' ? 'victory' : r.isCorrect ? 'success' : 'error')
      void qc.invalidateQueries({ queryKey: ['mistakes'] })
      void qc.invalidateQueries({ queryKey: ['progress'] })
      if (r.mistake?.status === 'defeated') void qc.invalidateQueries({ queryKey: ['mistake', mistake.id] })
    },
  })
  if (next.isPending) return <Skeleton className="mt-6 h-64" />
  if (next.error || !q) {
    return (
      <div className="mt-6">
        <Alert tone="info">{next.error ? errorText(next.error) : 'No follow-up questions are available for this topic yet.'}</Alert>
      </div>
    )
  }
  const p = result?.mistake
  return (
    <Card className="mt-6">
      <CardBody className="space-y-4 py-6">
        <ProgressBar
          value={p?.followupsCorrect ?? mistake.followupsCorrect}
          max={mistake.followupsRequired}
          label="Follow-ups correct in a row"
          valueText={`${p?.followupsCorrect ?? mistake.followupsCorrect} of ${mistake.followupsRequired}`}
          tone="success"
        />
        <QuestionView question={q} value={answer} onChange={setAnswer} reveal={result} heading="Follow-up question" />
        {submit.error && <Alert tone="danger">{errorText(submit.error)}</Alert>}
        {!result ? (
          <Button onClick={() => submit.mutate()} disabled={!answer} loading={submit.isPending}>
            Check answer
          </Button>
        ) : (
          <div className="space-y-3" aria-live="polite">
            <p className={cn('inline-flex items-center gap-2 text-lg font-bold', result.isCorrect ? 'text-success-700' : 'text-danger-700')}>
              {result.isCorrect ? <CheckCircle2 className="h-6 w-6" aria-hidden="true" /> : <XCircle className="h-6 w-6" aria-hidden="true" />}
              {p?.status === 'defeated' ? 'Mistake defeated!' : result.isCorrect ? 'Correct! Keep going.' : 'Not quite. The count starts again.'}
            </p>
            <RewardPanel outcome={result.progress} />
            {result.explanationMd && (
              <div className="rounded-lg bg-surface-sunken p-4">
                <Markdown>{result.explanationMd}</Markdown>
              </div>
            )}
            {p?.status === 'defeated' ? (
              <Link to="/app/mistakes" className={buttonClasses('primary')}>
                Back to the library
              </Link>
            ) : (
              <Button
                onClick={() => {
                  setAnswer(null)
                  setResult(null)
                  submit.reset()
                  setRound((r) => r + 1)
                }}
              >
                Next follow-up
              </Button>
            )}
          </div>
        )}
      </CardBody>
    </Card>
  )
}
