import { cn } from '@/lib/cn'

export type ProgressTone = 'brand' | 'success' | 'xp'

const fills: Record<ProgressTone, string> = {
  brand: 'bg-brand-600',
  success: 'bg-success-600',
  xp: 'bg-xp-500',
}

type Props = {
  value: number
  max?: number
  label: string
  /** Text shown to the right of the label, e.g. "320 / 500 XP". Defaults to a percentage. */
  valueText?: string
  tone?: ProgressTone
  showLabel?: boolean
  className?: string
}

/** Accessible progress bar (role="progressbar" with min/max/now). */
export function ProgressBar({ value, max = 100, label, valueText, tone = 'brand', showLabel = true, className }: Props) {
  const safeMax = max > 0 ? max : 1
  const clamped = Math.min(Math.max(value, 0), safeMax)
  const pct = Math.round((clamped / safeMax) * 100)
  const text = valueText ?? `${pct}%`

  return (
    <div className={className}>
      {showLabel && (
        <div className="mb-1 flex justify-between gap-2 text-sm">
          <span className="font-medium">{label}</span>
          <span className="tabular-nums text-ink-muted">{text}</span>
        </div>
      )}
      <div
        role="progressbar"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={safeMax}
        aria-valuenow={clamped}
        aria-valuetext={text}
        className="h-2.5 overflow-hidden rounded-full bg-surface-sunken"
      >
        <div className={cn('h-full rounded-full transition-[width] duration-500', fills[tone])} style={{ width: `${pct}%` }} />
      </div>
    </div>
  )
}
