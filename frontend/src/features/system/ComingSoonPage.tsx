import { EmptyState } from '@/components/ui'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'

/** Placeholder for a screen that is planned but not built yet. */
export function ComingSoonPage({ title, description, day }: { title: string; description: string; day: number }) {
  return (
    <PageContainer>
      <PageHeader title={title} description={description} />
      <div className="mt-8">
        <EmptyState title="Under construction">
          This screen is scheduled for <strong>Day {day}</strong> of the build plan.
        </EmptyState>
      </div>
    </PageContainer>
  )
}
