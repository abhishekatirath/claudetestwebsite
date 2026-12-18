import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Alert, Badge, Button, Card } from '@/components/ui'
import { ApiError } from '@/lib/api/client'
import { useReadiness } from '@/lib/api/health'

/** Shows whether the web app can reach the API and the API can reach the database. */
export function StatusPage() {
  const { data, error, isPending, refetch, isFetching } = useReadiness()

  const apiTone = isPending ? 'neutral' : error ? 'danger' : 'success'
  const dbStatus = data?.checks?.database
  const dbTone = isPending ? 'neutral' : dbStatus === 'ok' ? 'success' : 'danger'

  return (
    <PageContainer>
      <div className="max-w-2xl">
        <PageHeader title="System status" description="Checks that this web app can talk to the Engineering Quest API." />

        <Card className="mt-8">
          <dl className="divide-y divide-line">
            <div className="flex items-center justify-between gap-4 p-4">
              <dt className="font-medium">API server</dt>
              <dd>
                <Badge tone={apiTone} dot>
                  {isPending ? 'Checking…' : error ? 'Unreachable' : 'Online'}
                </Badge>
              </dd>
            </div>
            <div className="flex items-center justify-between gap-4 p-4">
              <dt className="font-medium">Database</dt>
              <dd>
                <Badge tone={dbTone} dot>
                  {isPending ? 'Checking…' : dbStatus === 'ok' ? 'Connected' : 'Unavailable'}
                </Badge>
              </dd>
            </div>
            {data && (
              <div className="grid grid-cols-2 gap-4 p-4 text-sm text-ink-muted">
                <div>
                  <dt>Version</dt>
                  <dd className="font-mono text-ink">{data.version}</dd>
                </div>
                <div>
                  <dt>Environment</dt>
                  <dd className="font-mono text-ink">{data.env}</dd>
                </div>
              </div>
            )}
          </dl>
        </Card>

        {error && (
          <div className="mt-4">
            <Alert tone="danger">{error instanceof ApiError ? error.message : 'Unexpected error.'}</Alert>
          </div>
        )}

        <Button className="mt-6" onClick={() => refetch()} loading={isFetching}>
          {isFetching ? 'Checking…' : 'Check again'}
        </Button>
      </div>
    </PageContainer>
  )
}
