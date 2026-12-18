import { Crown, Lock } from 'lucide-react'
import { Link } from 'react-router'
import { Badge, Button, Card, CardBody, CardHeader, ProgressBar } from '@/components/ui'
import type { WorldLayout } from './layout'

/**
 * Day 38: the same world as an accessible list. Used when 3D is not
 * available, when the student prefers it, and by screen readers.
 */
export function World2D({
  layout,
  beaten,
  onBoss,
  busy,
}: {
  layout: WorldLayout
  beaten: Set<string>
  onBoss: (chapterId: string) => void
  busy: boolean
}) {
  return (
    <ol className="space-y-4">
      {layout.regions.map((r, i) => (
        <li key={r.chapter.id}>
          <Card>
            <CardHeader
              title={
                <span className="inline-flex flex-wrap items-center gap-2">
                  {r.locked && <Lock className="h-4 w-4 text-ink-subtle" aria-hidden="true" />}
                  Region {i + 1}: {r.chapter.name}
                  {beaten.has(r.chapter.id) && <Badge tone="success">Boss defeated</Badge>}
                </span>
              }
              description={r.locked ? `Locked. Reach ${Math.round(r.chapter.unlockThreshold * 100)}% mastery in the previous region.` : r.chapter.part}
              action={
                r.locked ? undefined : (
                  <Button size="sm" variant="reward" onClick={() => onBoss(r.chapter.id)} disabled={busy}>
                    <Crown className="h-4 w-4" aria-hidden="true" /> Boss
                  </Button>
                )
              }
            />
            {!r.locked && (
              <CardBody>
                <ul className="grid gap-2 sm:grid-cols-2">
                  {r.places.map((p) => (
                    <li key={p.id}>
                      <Link to={`/app/topics/${p.topic.id}`} className="block rounded-lg p-3 ring-1 ring-inset ring-line hover:bg-surface-sunken">
                        <span className="font-medium">{p.topic.name}</span>
                        <ProgressBar
                          className="mt-2"
                          value={Math.round((p.topic.mastery ?? 0) * 100)}
                          label={`${p.topic.name} mastery`}
                          showLabel={false}
                          valueText={`${Math.round((p.topic.mastery ?? 0) * 100)}%`}
                          tone="success"
                        />
                      </Link>
                    </li>
                  ))}
                </ul>
              </CardBody>
            )}
          </Card>
        </li>
      ))}
    </ol>
  )
}
