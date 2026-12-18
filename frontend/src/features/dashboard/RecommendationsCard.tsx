import { useQuery } from '@tanstack/react-query'
import { ArrowRight, BookOpen, Brain, Compass, Dumbbell, Skull } from 'lucide-react'
import { Link } from 'react-router'
import { Alert, Card, CardBody, CardHeader, EmptyState, Skeleton } from '@/components/ui'
import { apiGet } from '@/lib/api/client'
import type { Recommendation } from '@/lib/api/types'

const look: Record<Recommendation['kind'], { icon: typeof Skull; to: (r: Recommendation) => string; action: string }> = {
  mistakes: { icon: Skull, to: () => '/app/mistakes', action: 'Defeat mistakes' },
  revise: { icon: Brain, to: (r) => `/app/practice/${r.topicId}`, action: 'Revise' },
  weak: { icon: Dumbbell, to: (r) => `/app/practice/${r.topicId}`, action: 'Practise' },
  lesson: { icon: BookOpen, to: (r) => `/app/topics/${r.topicId}`, action: 'Read the lesson' },
  start: { icon: Compass, to: (r) => `/app/topics/${r.topicId}`, action: 'Start' },
}

/** Day 44: what to do next, from mistakes, revision dates and weak topics. */
export function RecommendationsCard({ subject }: { subject: string | undefined }) {
  const recs = useQuery({
    queryKey: ['recommendations', subject],
    queryFn: () => apiGet<{ items: Recommendation[] }>(`/me/recommendations?subject=${subject}`),
    enabled: Boolean(subject),
  })
  return (
    <Card>
      <CardHeader
        title={
          <span className="inline-flex items-center gap-2">
            <Compass className="h-5 w-5 text-brand-600" aria-hidden="true" /> Recommended next
          </span>
        }
        description="Picked from your mistakes, revision dates and weaker topics."
      />
      <CardBody>
        {!subject || recs.isPending ? (
          <Skeleton className="h-24" />
        ) : recs.error ? (
          <Alert tone="danger">Could not load suggestions.</Alert>
        ) : recs.data.items.length === 0 ? (
          <EmptyState title="Nothing to suggest yet">Open a topic on the map to begin.</EmptyState>
        ) : (
          <ul className="space-y-2">
            {recs.data.items.map((r) => {
              const l = look[r.kind]
              const Icon = l.icon
              return (
                <li key={`${r.kind}-${r.topicId}`}>
                  <Link to={l.to(r)} className="flex items-center gap-3 rounded-xl p-3 ring-1 ring-inset ring-line hover:bg-surface-sunken">
                    <Icon className="h-6 w-6 shrink-0 text-brand-600" aria-hidden="true" />
                    <span className="min-w-0 flex-1">
                      <span className="block font-semibold">
                        {l.action}: {r.topicName}
                      </span>
                      <span className="block text-sm text-ink-muted">{r.reason}</span>
                    </span>
                    <ArrowRight className="h-5 w-5 text-ink-subtle" aria-hidden="true" />
                  </Link>
                </li>
              )
            })}
          </ul>
        )}
      </CardBody>
    </Card>
  )
}
