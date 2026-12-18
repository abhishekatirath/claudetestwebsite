import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Clock, Flag, Grid3x3, X } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Navigate, useNavigate, useParams } from 'react-router'
import { Alert, Button, Card, CardBody, Skeleton } from '@/components/ui'
import { apiSend } from '@/lib/api/client'
import { useAttempt } from '@/lib/api/hooks'
import type { AnswerInput, Attempt, TestResult } from '@/lib/api/types'
import { cn } from '@/lib/cn'
import { QuestionView } from '@/features/practice/QuestionView'
import { paletteStatus, type PaletteStatus } from './palette'

const statusStyle: Record<PaletteStatus, string> = {
  notVisited: 'bg-surface ring-line-strong text-ink',
  notAnswered: 'bg-danger-50 ring-danger-600 text-danger-700',
  answered: 'bg-success-50 ring-success-600 text-success-700',
  marked: 'bg-brand-100 ring-brand-600 text-brand-800',
  answeredMarked: 'bg-brand-100 ring-success-600 text-brand-800',
}

const statusLabel: Record<PaletteStatus, string> = {
  notVisited: 'Not visited',
  notAnswered: 'Not answered',
  answered: 'Answered',
  marked: 'Marked for review',
  answeredMarked: 'Answered and marked for review',
}

/** Days 27-28: GATE-style timed test with a question palette and autosave. */
export function AttemptPage() {
  const { attemptId } = useParams()
  const attempt = useAttempt(attemptId)
  if (attempt.isPending) {
    return (
      <div className="mx-auto max-w-6xl p-4">
        <Skeleton className="h-12" />
        <Skeleton className="mt-4 h-96" />
      </div>
    )
  }
  if (attempt.error) {
    return (
      <div className="mx-auto max-w-3xl p-4">
        <Alert tone="danger">Could not load this test. {attempt.error.message}</Alert>
      </div>
    )
  }
  if (attempt.data.status !== 'in_progress') return <Navigate to={`/app/attempts/${attempt.data.id}/result`} replace />
  return <AttemptRunner attempt={attempt.data} />
}

function AttemptRunner({ attempt }: { attempt: Attempt }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const qs = attempt.questions
  const [index, setIndex] = useState(0)
  const [answers, setAnswers] = useState<Record<string, AnswerInput | null>>(() =>
    Object.fromEntries(qs.map((q) => [q.question.id, q.answer])),
  )
  const [saved, setSaved] = useState<Record<string, AnswerInput | null>>(answers)
  const [marked, setMarked] = useState<Record<string, boolean>>(() => Object.fromEntries(qs.map((q) => [q.question.id, q.markedForReview])))
  const [visited, setVisited] = useState<Record<string, boolean>>(() =>
    Object.fromEntries(qs.map((q, i) => [q.question.id, i === 0 || q.answer !== null || q.markedForReview])),
  )
  const [confirming, setConfirming] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const enteredAt = useRef(0)
  const current = qs[index]
  const qid = current?.question.id
  useEffect(() => {
    enteredAt.current = Date.now()
  }, [index])

  const save = useMutation({
    mutationFn: (v: { id: string; answer: AnswerInput | null; markedForReview: boolean; timeSpentMs: number }) =>
      apiSend('PUT', `/attempts/${attempt.id}/answers/${v.id}`, {
        answer: v.answer,
        markedForReview: v.markedForReview,
        timeSpentMs: v.timeSpentMs,
      }),
    onSuccess: (_d, v) => setSaved((s) => ({ ...s, [v.id]: v.answer })),
  })

  const submit = useMutation({
    mutationFn: () => apiSend<TestResult>('POST', `/attempts/${attempt.id}/submit`),
    onSettled: (data) => {
      if (data) qc.setQueryData(['result', attempt.id], data)
      void qc.invalidateQueries({ queryKey: ['progress'] })
      void qc.invalidateQueries({ queryKey: ['attempt', attempt.id] })
      navigate(`/app/attempts/${attempt.id}/result`, { replace: true })
    },
  })

  const persist = useCallback(
    async (markForReview: boolean) => {
      if (!qid) return
      const spent = Date.now() - enteredAt.current
      setMarked((m) => ({ ...m, [qid]: markForReview }))
      await save.mutateAsync({ id: qid, answer: answers[qid] ?? null, markedForReview: markForReview, timeSpentMs: spent })
    },
    [qid, answers, save],
  )

  const goTo = (i: number) => {
    const target = qs[i]
    if (!target) return
    setVisited((v) => ({ ...v, [target.question.id]: true }))
    setIndex(i)
    setPaletteOpen(false)
  }

  const saveAndNext = async (markForReview: boolean) => {
    try {
      await persist(markForReview)
      if (index < qs.length - 1) goTo(index + 1)
    } catch {
      /* error shown below */
    }
  }

  const clear = async () => {
    if (!qid) return
    setAnswers((a) => ({ ...a, [qid]: null }))
    await save.mutateAsync({ id: qid, answer: null, markedForReview: marked[qid] ?? false, timeSpentMs: 0 }).catch(() => {})
  }

  // Timer: use the server's clock so a wrong phone clock does not matter.
  const [skew] = useState(() => new Date(attempt.serverNow).getTime() - Date.now())
  const deadline = attempt.deadlineAt ? new Date(attempt.deadlineAt).getTime() : null
  const [now, setNow] = useState(() => Date.now() + skew)
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now() + skew), 1000)
    return () => clearInterval(t)
  }, [skew])
  const left = deadline ? Math.max(0, Math.floor((deadline - now) / 1000)) : null
  const submitting = submit.isPending || submit.isSuccess
  useEffect(() => {
    if (left === 0 && !submitting) submit.mutate()
  }, [left, submitting, submit])

  const statuses = qs.map((q) =>
    paletteStatus({
      visited: visited[q.question.id] ?? false,
      answered: saved[q.question.id] != null,
      marked: marked[q.question.id] ?? false,
    }),
  )
  const counts = statuses.reduce<Record<PaletteStatus, number>>(
    (c, s) => ({ ...c, [s]: c[s] + 1 }),
    { notVisited: 0, notAnswered: 0, answered: 0, marked: 0, answeredMarked: 0 },
  )
  const unsaved = qid ? JSON.stringify(answers[qid] ?? null) !== JSON.stringify(saved[qid] ?? null) : false

  const palette = (
    <nav aria-label="Question palette">
      <ol className="grid grid-cols-5 gap-2">
        {qs.map((q, i) => {
          const st = statuses[i] ?? 'notVisited'
          return (
          <li key={q.question.id}>
            <button
              type="button"
              onClick={() => goTo(i)}
              aria-current={i === index ? 'step' : undefined}
              aria-label={`Question ${q.number}: ${statusLabel[st]}`}
              className={cn(
                'relative h-11 w-full rounded-lg text-sm font-semibold ring-1 ring-inset',
                statusStyle[st],
                i === index && 'outline-2 outline-offset-2 outline-brand-600',
              )}
            >
              {q.number}
              {st === 'answeredMarked' && <span className="absolute right-1 bottom-1 h-2 w-2 rounded-full bg-success-600" aria-hidden="true" />}
            </button>
          </li>
          )
        })}
      </ol>
      <ul className="mt-4 space-y-1 text-xs text-ink-muted">
        {(Object.keys(statusLabel) as PaletteStatus[]).map((s) => (
          <li key={s} className="flex items-center gap-2">
            <span className={cn('inline-block h-3 w-3 rounded ring-1 ring-inset', statusStyle[s])} aria-hidden="true" />
            {statusLabel[s]}: {counts[s]}
          </li>
        ))}
      </ul>
    </nav>
  )

  const mm = left === null ? '' : `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`
  return (
    <div className="mx-auto max-w-6xl px-3 py-4 sm:px-6">
      <div className="sticky top-0 z-20 -mx-3 flex flex-wrap items-center justify-between gap-2 border-b border-line bg-surface/95 px-3 py-2 backdrop-blur sm:mx-0 sm:rounded-lg sm:ring-1 sm:ring-line">
        <h1 className="min-w-0 truncate text-base font-semibold sm:text-lg">{attempt.title}</h1>
        <div className="flex items-center gap-2">
          {left !== null && (
            <span
              role="timer"
              aria-label={`Time left ${Math.floor(left / 60)} minutes ${left % 60} seconds`}
              className={cn(
                'inline-flex items-center gap-1 rounded-lg px-3 py-1.5 font-mono text-lg font-bold tabular-nums',
                left <= 60 ? 'bg-danger-50 text-danger-700' : 'bg-surface-sunken',
              )}
            >
              <Clock className="h-5 w-5" aria-hidden="true" /> {mm}
            </span>
          )}
          <Button variant="secondary" size="sm" className="lg:hidden" onClick={() => setPaletteOpen(true)} aria-expanded={paletteOpen}>
            <Grid3x3 className="h-4 w-4" aria-hidden="true" /> {counts.answered + counts.answeredMarked}/{qs.length}
          </Button>
          <Button size="sm" onClick={() => setConfirming(true)} disabled={submitting}>
            Submit
          </Button>
        </div>
      </div>
      {left !== null && left <= 60 && left > 0 && (
        <p className="sr-only" aria-live="assertive">
          {left === 60 ? 'One minute left.' : ''}
        </p>
      )}

      <div className="mt-4 grid gap-4 lg:grid-cols-[1fr_18rem]">
        <Card>
          <CardBody className="py-5">
            {current && (
              <QuestionView
                key={current.question.id}
                heading={`Question ${current.number} of ${qs.length}`}
                question={current.question}
                value={answers[current.question.id] ?? null}
                onChange={(v) => setAnswers((a) => ({ ...a, [current.question.id]: v }))}
                disabled={submitting}
              />
            )}
            {save.error && (
              <div className="mt-4">
                <Alert tone="danger">Could not save: {save.error.message}</Alert>
              </div>
            )}
            {unsaved && <p className="mt-4 text-sm text-warning-700">Answer not saved yet. Use "Save &amp; next" to save it.</p>}
            <div className="mt-6 flex flex-wrap gap-2">
              <Button onClick={() => void saveAndNext(false)} loading={save.isPending} disabled={submitting}>
                Save &amp; next
              </Button>
              <Button variant="secondary" onClick={() => void saveAndNext(true)} disabled={submitting || save.isPending}>
                <Flag className="h-4 w-4" aria-hidden="true" /> Mark for review &amp; next
              </Button>
              <Button variant="ghost" onClick={() => void clear()} disabled={submitting || save.isPending}>
                Clear response
              </Button>
            </div>
            <div className="mt-4 flex justify-between">
              <Button variant="ghost" size="sm" onClick={() => goTo(index - 1)} disabled={index === 0}>
                Previous
              </Button>
              <Button variant="ghost" size="sm" onClick={() => goTo(index + 1)} disabled={index === qs.length - 1}>
                Next without saving
              </Button>
            </div>
          </CardBody>
        </Card>
        <aside className="hidden lg:block">
          <Card>
            <CardBody>{palette}</CardBody>
          </Card>
        </aside>
      </div>

      {paletteOpen && (
        <Dialog title="Questions" onClose={() => setPaletteOpen(false)}>
          {palette}
        </Dialog>
      )}
      {confirming && (
        <Dialog title="Submit the test?" onClose={() => setConfirming(false)}>
          <p>
            Answered: <strong>{counts.answered + counts.answeredMarked}</strong> of {qs.length}. Marked for review:{' '}
            <strong>{counts.marked + counts.answeredMarked}</strong>. Not answered: <strong>{qs.length - counts.answered - counts.answeredMarked}</strong>.
          </p>
          <p className="mt-2 text-sm text-ink-muted">Only saved answers are marked. Wrong single-answer MCQs lose marks, as in GATE.</p>
          <div className="mt-5 flex flex-wrap justify-end gap-2">
            <Button variant="secondary" onClick={() => setConfirming(false)}>
              Keep working
            </Button>
            <Button onClick={() => submit.mutate()} loading={submitting}>
              Submit test
            </Button>
          </div>
        </Dialog>
      )}
    </div>
  )
}

/** In-page modal dialog (no browser pop-ups). Escape closes it. */
function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const prev = document.activeElement as HTMLElement | null
    ref.current?.focus()
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('keydown', onKey)
      prev?.focus()
    }
  }, [onClose])
  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-ink/40 p-0 sm:items-center sm:p-4">
      <div
        ref={ref}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        className="max-h-[90vh] w-full overflow-y-auto rounded-t-2xl bg-surface p-5 shadow-xl outline-none sm:max-w-md sm:rounded-2xl"
      >
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-lg font-semibold">{title}</h2>
          <button type="button" onClick={onClose} className="rounded p-2 hover:bg-surface-sunken" aria-label="Close">
            <X className="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}
