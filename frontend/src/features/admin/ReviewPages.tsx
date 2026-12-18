import { useMutation, useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, CheckCircle2, XCircle } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { Alert, Badge, Button, Card, CardBody, CardHeader, EmptyState, Skeleton } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { GraphView } from '@/features/revision/GraphView'
import { apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import type { Graph } from '@/lib/api/types'
import { AdminPage, TextArea } from './shared'
import { plain, useApi } from './useApi'

type QueueItem = { type: string; id: string; title: string; topicName: string; version: number; updatedAt: string; mine: boolean }
type Finding = { level: 'error' | 'warning'; field: string; message: string }
type Check = { findings: Finding[]; errors: number; preview: Record<string, unknown> }
type History = { items: { version: number; decision: string; comments: string; reviewerName: string; decidedAt: string }[] }

const typeLabel: Record<string, string> = { question: 'Question', lesson: 'Lesson', card: 'Revision card', interview: 'Interview' }

/** Day 51: everything waiting for the subject expert. */
export function ReviewQueuePage() {
  const [status, setStatus] = useState('in_review')
  const q = useApi<{ items: QueueItem[] }>(`/review/queue?status=${status}`)
  return (
    <AdminPage
      title="Review queue"
      description="Check each item for technical accuracy. Nobody can approve their own work. Approved items are published by a reviewer or admin."
    >
      <div className="flex flex-wrap gap-2">
        {[
          ['in_review', 'Waiting for review'],
          ['approved', 'Approved, not published'],
          ['changes_requested', 'Sent back'],
        ].map(([k, v]) => (
          <Button key={k} size="sm" variant={status === k ? 'primary' : 'secondary'} onClick={() => setStatus(k ?? 'in_review')} aria-pressed={status === k}>
            {v}
          </Button>
        ))}
      </div>
      {q.isPending ? (
        <Skeleton className="mt-4 h-40" />
      ) : q.error ? (
        <div className="mt-4">
          <Alert tone="danger">{errorText(q.error)}</Alert>
        </div>
      ) : q.data.items.length === 0 ? (
        <div className="mt-4">
          <EmptyState title="Nothing here">The queue is empty.</EmptyState>
        </div>
      ) : (
        <ul className="mt-4 space-y-2">
          {q.data.items.map((i) => (
            <li key={`${i.type}-${i.id}`}>
              <Link to={`/admin/review/${i.type}/${i.id}`} className="block rounded-xl p-4 ring-1 ring-line ring-inset hover:bg-surface-sunken">
                <div className="flex flex-wrap items-center gap-2 text-sm">
                  <Badge tone="brand">{typeLabel[i.type]}</Badge>
                  <span className="text-ink-muted">{i.topicName}</span>
                  <span className="text-ink-muted">v{i.version}</span>
                  {i.mine && <Badge tone="neutral">Your work</Badge>}
                </div>
                <p className="mt-1 font-medium">{plain(i.title)}</p>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </AdminPage>
  )
}

/** One item: preview as students will see it, automatic checks, decision. */
export function ReviewItemPage() {
  const { type = '', id = '' } = useParams()
  const qc = useQueryClient()
  const { user } = useAuth()
  const check = useApi<Check>(`/review/${type}/${id}/check`)
  const history = useApi<History>(`/review/${type}/${id}/history`)
  const [comments, setComments] = useState('')
  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ['admin'] })
  }
  const decide = useMutation({
    mutationFn: (decision: string) => apiSend<{ status: string }>('POST', `/review/${type}/${id}/decision`, { decision, comments }),
    onSuccess: refresh,
  })
  const publish = useMutation({ mutationFn: () => apiSend<{ status: string }>('POST', `/review/${type}/${id}/publish`), onSuccess: refresh })
  const p = check.data?.preview as Record<string, unknown> | undefined
  const authorId = p?.authorId as string | undefined
  const mine = authorId === user?.id

  return (
    <AdminPage title={`Review: ${typeLabel[type] ?? type}`} actions={<Link to="/admin/review" className="text-sm text-brand-700 underline">Back to the queue</Link>}>
      {check.isPending ? (
        <Skeleton className="h-64" />
      ) : check.error ? (
        <Alert tone="danger">{errorText(check.error)}</Alert>
      ) : (
        <div className="grid gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
          <Card>
            <CardHeader title="Preview" description="As students will see it, with the answer key." />
            <CardBody className="space-y-3">
              <Preview type={type} p={p ?? {}} />
            </CardBody>
          </Card>
          <div className="space-y-4">
            <Card>
              <CardHeader title="Automatic checks" description="Form only. You judge the engineering." />
              <CardBody>
                {check.data.findings.length === 0 ? (
                  <p className="inline-flex items-center gap-2 text-success-700">
                    <CheckCircle2 className="h-5 w-5" aria-hidden="true" /> No problems found
                  </p>
                ) : (
                  <ul className="space-y-2 text-sm">
                    {check.data.findings.map((f, i) => (
                      <li key={i} className="flex gap-2">
                        {f.level === 'error' ? (
                          <XCircle className="h-5 w-5 shrink-0 text-danger-600" aria-label="Error" />
                        ) : (
                          <AlertTriangle className="h-5 w-5 shrink-0 text-xp-600" aria-label="Warning" />
                        )}
                        <span>
                          <span className="font-mono text-xs">{f.field}</span> {f.message}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </CardBody>
            </Card>
            <Card>
              <CardHeader title="Decision" />
              <CardBody className="space-y-3">
                {mine && <Alert tone="info">This is your work. Another reviewer must review it.</Alert>}
                <TextArea label="Comments for the author" rows={4} value={comments} onChange={(e) => setComments(e.target.value)} hint="Required when asking for changes." />
                {(decide.error || publish.error) && <Alert tone="danger">{errorText(decide.error ?? publish.error)}</Alert>}
                {decide.data && <Alert tone="success">Saved: {decide.data.status.replace('_', ' ')}.</Alert>}
                {publish.data && <Alert tone="success">Published. Students can see it now.</Alert>}
                <div className="flex flex-wrap gap-2">
                  <Button onClick={() => decide.mutate('approved')} loading={decide.isPending && decide.variables === 'approved'} disabled={mine}>
                    Approve
                  </Button>
                  <Button variant="secondary" onClick={() => decide.mutate('changes_requested')} loading={decide.isPending && decide.variables === 'changes_requested'} disabled={mine}>
                    Ask for changes
                  </Button>
                  <Button variant="reward" onClick={() => publish.mutate()} loading={publish.isPending}>
                    Publish approved item
                  </Button>
                </div>
              </CardBody>
            </Card>
            <Card>
              <CardHeader title="History" />
              <CardBody>
                {history.data?.items.length ? (
                  <ul className="space-y-2 text-sm">
                    {history.data.items.map((h, i) => (
                      <li key={i}>
                        <span className="font-medium">v{h.version} {h.decision.replace('_', ' ')}</span> by {h.reviewerName} on {new Date(h.decidedAt).toLocaleDateString()}
                        {h.comments && <span className="block text-ink-muted">{h.comments}</span>}
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="text-sm text-ink-muted">No decisions yet.</p>
                )}
              </CardBody>
            </Card>
          </div>
        </div>
      )}
    </AdminPage>
  )
}

function Preview({ type, p }: { type: string; p: Record<string, unknown> }) {
  const s = (k: string) => (typeof p[k] === 'string' ? (p[k] as string) : '')
  if (type === 'question') {
    const options = (p.options as { id: string; label: string; bodyMd: string; isCorrect: boolean }[]) ?? []
    const num = p.numericAnswer as { min: number; max: number; units?: string } | null
    return (
      <>
        <Markdown>{s('stemMd')}</Markdown>
        {options.length > 0 && (
          <ol className="space-y-1">
            {options.map((o) => (
              <li key={o.id} className={`rounded-lg p-2 ring-1 ring-inset ${o.isCorrect ? 'bg-success-50 ring-success-600/40' : 'ring-line'}`}>
                <span className="font-semibold">{o.label}.</span> <Markdown className="inline">{o.bodyMd}</Markdown>
                {o.isCorrect && <span className="ml-2 text-sm font-semibold text-success-700">Correct</span>}
              </li>
            ))}
          </ol>
        )}
        {num && (
          <p className="text-sm">
            Accepted answer: {num.min} to {num.max} {num.units ?? ''}
          </p>
        )}
        <h3 className="font-semibold">Explanation</h3>
        <Markdown>{s('explanationMd')}</Markdown>
      </>
    )
  }
  if (type === 'lesson') {
    return (
      <>
        <h2 className="text-xl font-bold">{s('title')}</h2>
        <Markdown>{s('bodyMd')}</Markdown>
      </>
    )
  }
  if (type === 'card') {
    return (
      <>
        <h2 className="text-xl font-bold">{s('title')}</h2>
        <Markdown>{s('frontMd')}</Markdown>
        <hr className="border-line" />
        <Markdown>{s('backMd')}</Markdown>
        {p.graph ? <GraphView graph={p.graph as Graph} title={s('title')} /> : null}
      </>
    )
  }
  return (
    <>
      <Markdown>{s('questionMd')}</Markdown>
      <h3 className="font-semibold">Model answer</h3>
      <Markdown>{s('modelAnswerMd')}</Markdown>
      <ul className="list-disc pl-5 text-sm">
        {((p.keyPoints as string[]) ?? []).map((k) => (
          <li key={k}>{k}</li>
        ))}
      </ul>
    </>
  )
}
