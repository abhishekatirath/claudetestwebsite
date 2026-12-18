type Tone = 'ok' | 'down' | 'pending'

const styles: Record<Tone, string> = {
  ok: 'bg-emerald-100 text-emerald-800 ring-emerald-600/20',
  down: 'bg-red-100 text-red-800 ring-red-600/20',
  pending: 'bg-slate-100 text-slate-700 ring-slate-500/20',
}

const dots: Record<Tone, string> = {
  ok: 'bg-emerald-500',
  down: 'bg-red-500',
  pending: 'bg-slate-400',
}

export function StatusPill({ tone, children }: { tone: Tone; children: React.ReactNode }) {
  return (
    <span
      className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-sm font-medium ring-1 ring-inset ${styles[tone]}`}
    >
      <span aria-hidden="true" className={`h-2 w-2 rounded-full ${dots[tone]}`} />
      {children}
    </span>
  )
}
