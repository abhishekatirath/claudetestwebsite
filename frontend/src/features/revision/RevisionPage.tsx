import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Brain, RefreshCw } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { RewardPanel } from '@/components/game/RewardPanel'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, buttonClasses, Card, CardBody, EmptyState, Skeleton } from '@/components/ui'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { apiGet, apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import type { Grade, Outcome, RevisionCard } from '@/lib/api/types'
import { haptic } from '@/lib/haptics'
import { GraphView } from './GraphView'

const kindLabel: Record<RevisionCard['kind'], string> = { formula: 'Formula', graph: 'Graph', concept: 'Concept', definition: 'Definition' }

const grades: { grade: Grade; label: string; hint: string; variant: 'danger' | 'secondary' | 'primary' | 'reward' }[] = [
  { grade: 'again', label: 'Forgot', hint: 'See it again tomorrow', variant: 'danger' },
  { grade: 'hard', label: 'Hard', hint: 'A little sooner', variant: 'secondary' },
  { grade: 'good', label: 'Good', hint: 'Normal gap', variant: 'primary' },
  { grade: 'easy', label: 'Easy', hint: 'Longer gap', variant: 'reward' },
]

/** Day 43: flashcards for formulas, graphs and concepts, spaced out over days. */
export function RevisionPage() {
  const qc = useQueryClient()
  const due = useQuery({
    queryKey: ['revision'],
    queryFn: () => apiGet<{ items: RevisionCard[]; dueCount: number }>('/me/revision'),
    refetchOnWindowFocus: false,
  })
  const [index, setIndex] = useState(0)
  const [flipped, setFlipped] = useState(false)
  const [last, setLast] = useState<{ days: number; progress: Outcome } | null>(null)
  const grade = useMutation({
    mutationFn: (v: { id: string; grade: Grade }) =>
      apiSend<{ intervalDays: number; progress: Outcome }>('POST', `/revision/cards/${v.id}/grade`, { grade: v.grade }),
    onSuccess: (r, v) => {
      haptic(v.grade === 'again' ? 'bump' : 'success')
      setLast({ days: r.intervalDays, progress: r.progress })
      setFlipped(false)
      setIndex((i) => i + 1)
      void qc.invalidateQueries({ queryKey: ['progress'] })
    },
  })

  const cards = due.data?.items ?? []
  const card = cards[index]
  return (
    <PageContainer>
      <PageHeader
        title="Revision cards"
        description="Recall the formula, graph or idea before you flip the card. Honest answers space the next review at the right time."
      />
      {due.isPending ? (
        <Skeleton className="mt-6 h-72" />
      ) : due.error ? (
        <div className="mt-6">
          <Alert tone="danger">{errorText(due.error, 'Could not load your cards.')}</Alert>
        </div>
      ) : !card ? (
        <div className="mt-6 space-y-4">
          {last && <RewardPanel outcome={last.progress} />}
          <EmptyState title={cards.length ? 'All done for today' : 'No cards due'}>
            {cards.length
              ? 'Come back tomorrow for the next set.'
              : 'Cards appear for topics you have started. They are written and checked by our subject expert.'}
          </EmptyState>
          <div className="flex flex-wrap gap-3">
            <Button variant="secondary" onClick={() => { setIndex(0); void due.refetch() }}>
              <RefreshCw className="h-4 w-4" aria-hidden="true" /> Check again
            </Button>
            <Link to={`/app/map/${DEFAULT_SUBJECT}`} className={buttonClasses('ghost')}>
              Go to topics
            </Link>
          </div>
        </div>
      ) : (
        <div className="mt-6 max-w-2xl">
          <p className="text-sm text-ink-muted" aria-live="polite">
            Card {index + 1} of {cards.length}
            {last ? ` · last card back in ${last.days} day${last.days === 1 ? '' : 's'}` : ''}
          </p>
          <Card className="mt-2">
            <CardBody className="min-h-64 space-y-4 py-6">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone="brand">{kindLabel[card.kind]}</Badge>
                {card.new && <Badge tone="xp">New</Badge>}
                <span className="text-sm text-ink-muted">{card.topicName}</span>
              </div>
              <h2 className="text-xl font-bold">{card.title}</h2>
              <Markdown>{card.frontMd}</Markdown>
              {flipped ? (
                <div className="space-y-4 border-t border-line pt-4">
                  <Markdown>{card.backMd}</Markdown>
                  {card.graph && <GraphView graph={card.graph} title={card.title} />}
                </div>
              ) : (
                <Button
                  size="lg"
                  onClick={() => {
                    haptic('tap')
                    setFlipped(true)
                  }}
                >
                  <Brain className="h-5 w-5" aria-hidden="true" /> Show answer
                </Button>
              )}
            </CardBody>
          </Card>
          {flipped && (
            <fieldset className="mt-4">
              <legend className="text-sm font-medium">How well did you remember it?</legend>
              <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4">
                {grades.map((g) => (
                  <Button
                    key={g.grade}
                    variant={g.variant}
                    onClick={() => grade.mutate({ id: card.id, grade: g.grade })}
                    loading={grade.isPending && grade.variables?.grade === g.grade}
                    disabled={grade.isPending}
                    className="flex-col"
                  >
                    <span>{g.label}</span>
                    <span className="text-xs font-normal opacity-80">{g.hint}</span>
                  </Button>
                ))}
              </div>
              {grade.error && (
                <div className="mt-2">
                  <Alert tone="danger">{errorText(grade.error)}</Alert>
                </div>
              )}
            </fieldset>
          )}
        </div>
      )}
    </PageContainer>
  )
}
