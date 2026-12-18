import { CheckCircle2, Lock, MapPin } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, ProgressBar, Skeleton } from '@/components/ui'
import { ApiError } from '@/lib/api/client'
import { useSubjectMap } from '@/lib/api/hooks'
import type { ChapterNode } from '@/lib/api/types'
import { cn } from '@/lib/cn'

const pct = (v: number | null | undefined) => Math.round((v ?? 0) * 100)

/**
 * Day 19: the subject as a map. Chapters are regions and topics are places
 * to visit. This 2D map stays as the fallback for the 3D world (Days 33-38).
 */
export function SubjectMapPage() {
  const { subjectSlug } = useParams()
  const map = useSubjectMap(subjectSlug)

  if (map.isPending) {
    return (
      <PageContainer>
        <Skeleton className="h-10 w-64" />
        <Skeleton className="mt-6 h-64" />
      </PageContainer>
    )
  }
  if (map.error) {
    const notFound = map.error instanceof ApiError && map.error.status === 404
    return (
      <PageContainer>
        <Alert tone="danger">{notFound ? 'This subject does not exist.' : 'Could not load the map. Please reload.'}</Alert>
      </PageContainer>
    )
  }

  const parts = [...new Set(map.data.chapters.map((c) => c.part))]
  return (
    <PageContainer>
      <PageHeader
        title={map.data.name}
        description="Each region is a chapter. Clear a region to open the next one. Choose a topic to see its lessons and practice."
      />
      <Alert tone="warning" title="Draft syllabus outline">
        Topic names follow the published GATE syllabus headings and are being checked by our subject expert.
      </Alert>
      {parts.map((part) => (
        <section key={part} className="mt-8" aria-labelledby={`part-${part}`}>
          <h2 id={`part-${part}`} className="text-xl font-bold">
            {part}
          </h2>
          <ol className="mt-4 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {map.data.chapters
              .filter((c) => c.part === part)
              .map((c) => (
                <Region key={c.id} chapter={c} number={map.data.chapters.indexOf(c) + 1} />
              ))}
          </ol>
        </section>
      ))}
    </PageContainer>
  )
}

function Region({ chapter, number }: { chapter: ChapterNode; number: number }) {
  const locked = chapter.unlocked === false
  return (
    <li
      className={cn(
        'rounded-[var(--radius-card)] bg-surface p-4 shadow-[var(--shadow-card)] ring-1 ring-line',
        locked && 'bg-surface-sunken',
      )}
    >
      <div className="flex items-start justify-between gap-3">
        <h3 className="font-semibold">
          <span className="text-ink-subtle">Region {number} · </span>
          {chapter.name}
        </h3>
        {locked ? (
          <Badge>
            <Lock className="h-3.5 w-3.5" aria-hidden="true" /> Locked
          </Badge>
        ) : pct(chapter.mastery) >= 80 ? (
          <Badge tone="success">
            <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" /> Cleared
          </Badge>
        ) : (
          <Badge tone="brand">Open</Badge>
        )}
      </div>
      {chapter.mastery !== null && (
        <ProgressBar className="mt-3" value={pct(chapter.mastery)} label={`${chapter.name} mastery`} valueText={`${pct(chapter.mastery)}%`} tone="success" showLabel={false} />
      )}
      {locked && (
        <p className="mt-2 text-sm text-ink-muted">
          Opens at {pct(chapter.unlockThreshold)}% mastery in the previous region. You can still read about its topics.
        </p>
      )}
      <ul className="mt-3 space-y-1">
        {chapter.topics.map((t) => (
          <li key={t.id}>
            <Link
              to={`/app/topics/${t.id}`}
              className="flex min-h-11 items-center gap-2 rounded-lg px-2 text-sm hover:bg-surface-sunken"
            >
              <MapPin className={cn('h-4 w-4 shrink-0', locked ? 'text-ink-subtle' : 'text-brand-600')} aria-hidden="true" />
              <span className="min-w-0 flex-1">{t.name}</span>
              {t.mastery !== null && <span className="text-xs tabular-nums text-ink-muted">{pct(t.mastery)}%</span>}
            </Link>
          </li>
        ))}
      </ul>
    </li>
  )
}
