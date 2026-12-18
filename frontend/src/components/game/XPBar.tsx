import { ProgressBar } from '@/components/ui/ProgressBar'

type Props = {
  level: number
  /** XP earned inside the current level. */
  xpIntoLevel: number
  /** XP needed to finish the current level. */
  xpForLevel: number
  compact?: boolean
}

/** Level badge plus progress to the next level. Values always come from the server. */
export function XPBar({ level, xpIntoLevel, xpForLevel, compact = false }: Props) {
  const text = `${xpIntoLevel.toLocaleString('en-IN')} / ${xpForLevel.toLocaleString('en-IN')} XP`
  return (
    <div className="flex items-center gap-3">
      <span
        className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-xp-500 font-display text-lg font-bold text-ink"
        aria-label={`Level ${level}`}
      >
        {level}
      </span>
      <ProgressBar
        className="min-w-0 flex-1"
        value={xpIntoLevel}
        max={xpForLevel}
        label={`Progress to level ${level + 1}`}
        valueText={text}
        tone="xp"
        showLabel={!compact}
      />
    </div>
  )
}
