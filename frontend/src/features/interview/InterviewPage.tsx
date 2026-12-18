import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Mic, Star } from 'lucide-react'
import { useId, useState } from 'react'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, Card, CardBody, EmptyState, Skeleton } from '@/components/ui'
import { apiGet, apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import type { InterviewQuestion, Outcome } from '@/lib/api/types'
import { haptic } from '@/lib/haptics'
import { cn } from '@/lib/cn'

type List = { items: InterviewQuestion[]; roles: Record<string, string> }
type Reveal = { modelAnswerMd: string; keyPoints: string[]; progress: Outcome }

const confidence = [
  { v: 1, label: 'Unsure' },
  { v: 2, label: 'Partly' },
  { v: 3, label: 'Confident' },
]

/** Day 71: the Interview Hall. Answer aloud or in writing, then compare. */
export function InterviewPage() {
  const [role, setRole] = useState('')
  const list = useQuery({
    queryKey: ['interview', role],
    queryFn: () => apiGet<List>(`/interview/questions${role ? `?role=${role}` : ''}`),
  })
  const [open, setOpen] = useState<string | null>(null)
  return (
    <PageContainer>
      <PageHeader
        title="Interview Hall"
        description="Practise questions asked in PSU, site, design and M.Tech interviews. Say or write your answer first, then compare with the model answer."
      />
      <div className="mt-6 flex flex-wrap gap-2" role="group" aria-label="Interview type">
        {[['', 'All'], ...Object.entries(list.data?.roles ?? {})].map(([k, v]) => (
          <button
            key={k}
            aria-pressed={role === k}
            onClick={() => setRole(k ?? '')}
            className={cn(
              'min-h-11 rounded-full px-4 text-sm font-medium ring-1 ring-inset',
              role === k ? 'bg-brand-600 text-white ring-brand-600' : 'ring-line-strong',
            )}
          >
            {v}
          </button>
        ))}
      </div>
      {list.isPending ? (
        <Skeleton className="mt-6 h-48" />
      ) : list.error ? (
        <div className="mt-6">
          <Alert tone="danger">{errorText(list.error)}</Alert>
        </div>
      ) : list.data.items.length === 0 ? (
        <div className="mt-6">
          <EmptyState title="No interview questions yet">
            Questions and model answers are being written and checked by our subject expert.
          </EmptyState>
        </div>
      ) : (
        <ul className="mt-6 space-y-3">
          {list.data.items.map((q) => (
            <li key={q.id}>
              <Card>
                <CardBody>
                  <div className="flex flex-wrap items-center gap-2 text-sm">
                    <Badge tone="brand">{list.data.roles[q.role] ?? q.role}</Badge>
                    {q.topicName && <span className="text-ink-muted">{q.topicName}</span>}
                    {q.tries > 0 && (
                      <span className="inline-flex items-center gap-1 text-ink-muted">
                        <Star className="h-4 w-4 text-xp-500" aria-hidden="true" /> Best: {confidence[q.bestConfidence - 1]?.label}
                      </span>
                    )}
                  </div>
                  <Markdown className="mt-2 font-medium">{q.questionMd}</Markdown>
                  {open === q.id ? (
                    <Practice question={q} onClose={() => setOpen(null)} />
                  ) : (
                    <Button className="mt-3" variant="secondary" onClick={() => setOpen(q.id)}>
                      <Mic className="h-4 w-4" aria-hidden="true" /> Practise this
                    </Button>
                  )}
                </CardBody>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </PageContainer>
  )
}

function Practice({ question, onClose }: { question: InterviewQuestion; onClose: () => void }) {
  const qc = useQueryClient()
  const notesId = useId()
  const [notes, setNotes] = useState('')
  const [level, setLevel] = useState(0)
  const send = useMutation({
    mutationFn: () => apiSend<Reveal>('POST', `/interview/questions/${question.id}/attempts`, { confidence: level, notes }),
    onSuccess: () => {
      haptic('success')
      void qc.invalidateQueries({ queryKey: ['interview'] })
      void qc.invalidateQueries({ queryKey: ['progress'] })
    },
  })
  if (send.data) {
    return (
      <div className="mt-4 space-y-3" aria-live="polite">
        <div className="rounded-lg bg-surface-sunken p-4">
          <h3 className="font-semibold">Model answer</h3>
          <Markdown className="mt-2">{send.data.modelAnswerMd}</Markdown>
          {send.data.keyPoints.length > 0 && (
            <>
              <h4 className="mt-3 text-sm font-semibold">Did you cover these points?</h4>
              <ul className="mt-1 list-disc pl-5 text-sm">
                {send.data.keyPoints.map((k) => (
                  <li key={k}>{k}</li>
                ))}
              </ul>
            </>
          )}
        </div>
        <RewardPanel outcome={send.data.progress} />
        <Button variant="ghost" onClick={onClose}>
          Close
        </Button>
      </div>
    )
  }
  return (
    <div className="mt-4 space-y-3">
      <div>
        <label htmlFor={notesId} className="block text-sm font-medium">
          Your answer or notes (private, optional)
        </label>
        <textarea
          id={notesId}
          rows={4}
          maxLength={4000}
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
          className="mt-1 w-full rounded-lg bg-surface p-3 ring-1 ring-line-strong ring-inset"
          placeholder="Tip: answer aloud as if in the interview, then jot the main points."
        />
      </div>
      <fieldset>
        <legend className="text-sm font-medium">How confident was your answer?</legend>
        <div className="mt-1 flex flex-wrap gap-2">
          {confidence.map((c) => (
            <button
              key={c.v}
              aria-pressed={level === c.v}
              onClick={() => setLevel(c.v)}
              className={cn('min-h-11 rounded-lg px-4 text-sm font-medium ring-1 ring-inset', level === c.v ? 'bg-brand-600 text-white ring-brand-600' : 'ring-line-strong')}
            >
              {c.label}
            </button>
          ))}
        </div>
      </fieldset>
      {send.error && <Alert tone="danger">{errorText(send.error)}</Alert>}
      <div className="flex gap-2">
        <Button onClick={() => send.mutate()} disabled={!level} loading={send.isPending}>
          Show model answer
        </Button>
        <Button variant="ghost" onClick={onClose}>
          Cancel
        </Button>
      </div>
    </div>
  )
}
