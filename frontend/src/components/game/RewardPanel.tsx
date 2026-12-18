import { Award, Flame, Sparkles, Target, TrendingUp } from 'lucide-react'
import type { Outcome } from '@/lib/api/types'

/** Days 31-32 and 36: shows what an action earned. Announced to screen readers. */
export function RewardPanel({ outcome }: { outcome: Outcome | null | undefined }) {
  if (!outcome) return null
  const items: { icon: typeof Award; text: string; key: string }[] = []
  if (outcome.xpAwarded > 0) items.push({ key: 'xp', icon: Sparkles, text: `+${outcome.xpAwarded} XP` })
  if (outcome.levelUp) items.push({ key: 'lvl', icon: TrendingUp, text: `Level up! You reached level ${outcome.level}` })
  for (const b of outcome.newBadges) items.push({ key: `b-${b.code}`, icon: Award, text: `Badge earned: ${b.name}` })
  for (const m of outcome.missionsCompleted) items.push({ key: `m-${m}`, icon: Target, text: `Mission complete: ${m}` })
  if (outcome.topicMastered) items.push({ key: 'mastered', icon: Award, text: 'Topic mastered!' })
  if (items.length === 0) return null
  return (
    <div role="status" className="flex flex-wrap items-center gap-2 rounded-lg bg-xp-100 p-3 text-sm font-semibold text-xp-700 ring-1 ring-inset ring-xp-400/50">
      {items.map(({ key, icon: Icon, text }) => (
        <span key={key} className="inline-flex items-center gap-1 rounded-full bg-surface px-3 py-1">
          <Icon className="h-4 w-4" aria-hidden="true" />
          {text}
        </span>
      ))}
      {outcome.streak > 1 && (
        <span className="inline-flex items-center gap-1 rounded-full bg-surface px-3 py-1">
          <Flame className="h-4 w-4" aria-hidden="true" />
          {outcome.streak}-day streak
        </span>
      )}
    </div>
  )
}
