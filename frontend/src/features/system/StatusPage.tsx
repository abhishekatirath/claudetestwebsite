import { Link } from 'react-router'
import { StatusPill } from '@/components/StatusPill'
import { ApiError } from '@/lib/api/client'
import { useReadiness } from '@/lib/api/health'

/** Shows whether the web app can reach the API and the API can reach the database. */
export function StatusPage() {
  const { data, error, isPending, refetch, isFetching } = useReadiness()

  const apiTone = isPending ? 'pending' : error ? 'down' : 'ok'
  const dbStatus = data?.checks?.database
  const dbTone = isPending ? 'pending' : dbStatus === 'ok' ? 'ok' : 'down'

  return (
    <main className="mx-auto max-w-2xl px-4 py-12">
      <Link to="/" className="text-sm font-medium text-brand-600 hover:underline">
        ← Back home
      </Link>
      <h1 className="mt-4 text-3xl font-bold tracking-tight">System status</h1>
      <p className="mt-2 text-slate-600">Checks that this web app can talk to the Engineering Quest API.</p>

      <dl className="mt-8 divide-y divide-slate-200 rounded-xl bg-white shadow-sm ring-1 ring-slate-200">
        <div className="flex items-center justify-between gap-4 p-4">
          <dt className="font-medium">API server</dt>
          <dd>
            <StatusPill tone={apiTone}>{isPending ? 'Checking…' : error ? 'Unreachable' : 'Online'}</StatusPill>
          </dd>
        </div>
        <div className="flex items-center justify-between gap-4 p-4">
          <dt className="font-medium">Database</dt>
          <dd>
            <StatusPill tone={dbTone}>{isPending ? 'Checking…' : dbStatus === 'ok' ? 'Connected' : 'Unavailable'}</StatusPill>
          </dd>
        </div>
        {data && (
          <div className="grid grid-cols-2 gap-4 p-4 text-sm text-slate-600">
            <div>
              <dt>Version</dt>
              <dd className="font-mono text-slate-900">{data.version}</dd>
            </div>
            <div>
              <dt>Environment</dt>
              <dd className="font-mono text-slate-900">{data.env}</dd>
            </div>
          </div>
        )}
      </dl>

      {error && (
        <p role="alert" className="mt-4 rounded-lg bg-red-50 p-4 text-sm text-red-800">
          {error instanceof ApiError ? error.message : 'Unexpected error.'}
        </p>
      )}

      <button
        type="button"
        onClick={() => refetch()}
        disabled={isFetching}
        className="mt-6 min-h-11 rounded-lg bg-brand-600 px-4 py-2 font-medium text-white hover:bg-brand-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-600 disabled:opacity-60"
      >
        {isFetching ? 'Checking…' : 'Check again'}
      </button>
    </main>
  )
}
