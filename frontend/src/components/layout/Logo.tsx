import { Link } from 'react-router'

/** Wordmark: a stepped "strata" mark (soil layers / levels) plus the name. */
export function Logo({ to = '/', light = false }: { to?: string; light?: boolean }) {
  return (
    <Link to={to} className="inline-flex items-center gap-2 rounded-md" aria-label="Engineering Quest home">
      <svg viewBox="0 0 32 32" className="h-8 w-8" aria-hidden="true">
        <rect width="32" height="32" rx="8" fill="var(--color-brand-700)" />
        <rect x="6" y="19" width="20" height="5" rx="1.5" fill="var(--color-brand-200)" />
        <rect x="9" y="13" width="14" height="5" rx="1.5" fill="var(--color-brand-500)" />
        <rect x="12" y="7" width="8" height="5" rx="1.5" fill="var(--color-xp-500)" />
      </svg>
      <span className={`font-display text-lg font-bold tracking-tight ${light ? 'text-white' : 'text-ink'}`}>
        Engineering Quest
      </span>
    </Link>
  )
}
