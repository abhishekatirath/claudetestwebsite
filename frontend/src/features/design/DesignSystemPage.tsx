import { useState } from 'react'
import { StatTile } from '@/components/game/StatTile'
import { XPBar } from '@/components/game/XPBar'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import {
  Alert,
  Badge,
  Button,
  Card,
  CardBody,
  CardHeader,
  EmptyState,
  ProgressBar,
  Skeleton,
  TextField,
} from '@/components/ui'

const colours = [
  { name: 'brand-700', label: 'Brand', cls: 'bg-brand-700' },
  { name: 'brand-500', label: 'Brand light', cls: 'bg-brand-500' },
  { name: 'xp-500', label: 'XP / rewards', cls: 'bg-xp-500' },
  { name: 'success-600', label: 'Correct', cls: 'bg-success-600' },
  { name: 'danger-600', label: 'Wrong', cls: 'bg-danger-600' },
  { name: 'ink', label: 'Text', cls: 'bg-ink' },
  { name: 'surface-muted', label: 'Page', cls: 'bg-surface-muted ring-1 ring-line' },
]

/**
 * Living style guide: every shared component in one place. Uses sample
 * values only; nothing here is real student data.
 */
export function DesignSystemPage() {
  const [loading, setLoading] = useState(false)

  return (
    <PageContainer>
      <PageHeader
        title="Design system"
        description="Shared colours, type and components. Sample values only. Full guide in docs/07-design-system.md."
      />

      <section aria-labelledby="ds-colour" className="mt-10">
        <h2 id="ds-colour" className="text-2xl font-semibold">
          Colour
        </h2>
        <ul className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-7">
          {colours.map((c) => (
            <li key={c.name}>
              <div className={`h-16 rounded-lg ${c.cls}`} />
              <p className="mt-2 text-sm font-medium">{c.label}</p>
              <p className="font-mono text-xs text-ink-subtle">{c.name}</p>
            </li>
          ))}
        </ul>
      </section>

      <section aria-labelledby="ds-type" className="mt-12">
        <h2 id="ds-type" className="text-2xl font-semibold">
          Type
        </h2>
        <div className="mt-4 space-y-2">
          <p className="font-display text-4xl font-bold">Space Grotesk for headings</p>
          <p className="text-lg">Inter for reading text, tuned for long lessons and numbers like 15.76 kN/m³.</p>
          <p className="text-sm text-ink-muted">Small text never goes below 13px.</p>
        </div>
      </section>

      <section aria-labelledby="ds-buttons" className="mt-12">
        <h2 id="ds-buttons" className="text-2xl font-semibold">
          Buttons
        </h2>
        <div className="mt-4 flex flex-wrap gap-3">
          <Button>Primary</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
          <Button variant="reward">Claim reward</Button>
          <Button variant="danger">Delete</Button>
          <Button disabled>Disabled</Button>
          <Button
            loading={loading}
            onClick={() => {
              setLoading(true)
              setTimeout(() => setLoading(false), 1500)
            }}
          >
            {loading ? 'Saving…' : 'Click to load'}
          </Button>
        </div>
      </section>

      <section aria-labelledby="ds-progress" className="mt-12 grid gap-6 lg:grid-cols-2">
        <div>
          <h2 id="ds-progress" className="text-2xl font-semibold">
            Progress and game elements
          </h2>
          <div className="mt-4 space-y-5">
            <XPBar level={4} xpIntoLevel={320} xpForLevel={500} />
            <ProgressBar label="Consolidation mastery" value={68} tone="success" />
            <ProgressBar label="Chapter progress" value={3} max={8} valueText="3 of 8 topics" />
          </div>
        </div>
        <div className="grid grid-cols-2 gap-3 self-start">
          <StatTile label="Accuracy" value="72%" hint="Last 50 questions" />
          <StatTile label="Streak" value="6 days" hint="Best: 11" />
        </div>
      </section>

      <section aria-labelledby="ds-badges" className="mt-12">
        <h2 id="ds-badges" className="text-2xl font-semibold">
          Badges and alerts
        </h2>
        <div className="mt-4 flex flex-wrap gap-2">
          <Badge>Draft</Badge>
          <Badge tone="brand">In review</Badge>
          <Badge tone="success" dot>
            Correct
          </Badge>
          <Badge tone="danger" dot>
            Wrong
          </Badge>
          <Badge tone="xp">+20 XP</Badge>
          <Badge tone="warning">Revision due</Badge>
        </div>
        <div className="mt-4 grid gap-3 md:grid-cols-2">
          <Alert title="Tip">Read the explanation before trying the follow-up question.</Alert>
          <Alert tone="success" title="Mistake defeated">You solved both follow-up questions.</Alert>
          <Alert tone="warning">Your revision of Shear Strength is due today.</Alert>
          <Alert tone="danger">Could not save your answer. Check your connection.</Alert>
        </div>
      </section>

      <section aria-labelledby="ds-cards" className="mt-12 grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader title="Card with header" description="Used for missions, topics and results." action={<Badge tone="xp">+50 XP</Badge>} />
          <CardBody>
            <h2 id="ds-cards" className="sr-only">
              Cards and forms
            </h2>
            <TextField label="Display name" hint="Shown on leaderboards." placeholder="e.g. Oscar" />
            <TextField className="mt-4" label="Email" type="email" defaultValue="not-an-email" error="Enter a valid email address." />
          </CardBody>
        </Card>
        <div className="space-y-4">
          <EmptyState title="No mistakes yet">Wrong answers will appear here so you can defeat them later.</EmptyState>
          <Card className="space-y-3 p-5">
            <Skeleton className="h-5 w-1/2" />
            <Skeleton />
            <Skeleton className="h-4 w-4/5" />
          </Card>
        </div>
      </section>
    </PageContainer>
  )
}
