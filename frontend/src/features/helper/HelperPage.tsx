import { useMutation, useQuery } from '@tanstack/react-query'
import { BookOpen, Brain, Search } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Button, Card, CardBody, EmptyState, Skeleton, TextField } from '@/components/ui'
import { apiGet, apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import type { TutorHit } from '@/lib/api/types'

type Answer = { message: string; results: TutorHit[]; notice: string }

/**
 * Day 72 prototype: the study helper finds what our reviewed lessons and
 * revision cards say. It does not generate answers and calls no AI model.
 */
export function HelperPage() {
  const status = useQuery({ queryKey: ['tutor-status'], queryFn: () => apiGet<{ enabled: boolean }>('/tutor/status') })
  const [q, setQ] = useState('')
  const ask = useMutation({ mutationFn: (question: string) => apiSend<Answer>('POST', '/tutor/ask', { question }) })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (q.trim().length >= 3) ask.mutate(q.trim())
  }
  return (
    <PageContainer>
      <PageHeader
        title="Study helper"
        description="Ask about a topic and see what our expert-checked lessons and revision cards say."
      />
      {status.isPending ? (
        <Skeleton className="mt-6 h-24" />
      ) : !status.data?.enabled ? (
        <div className="mt-6">
          <EmptyState title="The study helper is not switched on yet">It will open during the pilot.</EmptyState>
        </div>
      ) : (
        <>
          <form onSubmit={submit} className="mt-6 flex max-w-2xl flex-wrap items-end gap-3">
            <TextField
              label="Your question"
              className="min-w-0 flex-1"
              value={q}
              maxLength={500}
              onChange={(e) => setQ(e.target.value)}
              hint="For example: what does the coefficient of consolidation mean?"
            />
            <Button type="submit" loading={ask.isPending} disabled={q.trim().length < 3}>
              <Search className="h-4 w-4" aria-hidden="true" /> Search
            </Button>
          </form>
          {ask.error && (
            <div className="mt-4">
              <Alert tone="danger">{errorText(ask.error)}</Alert>
            </div>
          )}
          {ask.data && (
            <div className="mt-6 space-y-3" aria-live="polite">
              <p className="font-medium">{ask.data.message}</p>
              {ask.data.results.map((r) => (
                <Card key={`${r.kind}-${r.id}`}>
                  <CardBody>
                    <p className="inline-flex items-center gap-2 text-sm text-ink-muted">
                      {r.kind === 'lesson' ? <BookOpen className="h-4 w-4" aria-hidden="true" /> : <Brain className="h-4 w-4" aria-hidden="true" />}
                      {r.kind === 'lesson' ? 'Lesson' : 'Revision card'} · {r.topicName}
                    </p>
                    <p className="mt-1 font-semibold">{r.title}</p>
                    <p className="mt-1 text-sm">…{r.excerpt}…</p>
                    <Link
                      to={r.kind === 'lesson' ? `/app/lessons/${r.id}` : '/app/revision'}
                      className="mt-2 inline-block text-sm font-medium text-brand-700 underline"
                    >
                      Open {r.kind === 'lesson' ? 'the lesson' : 'revision cards'}
                    </Link>
                  </CardBody>
                </Card>
              ))}
              <p className="text-xs text-ink-subtle">{ask.data.notice}</p>
            </div>
          )}
        </>
      )}
    </PageContainer>
  )
}
