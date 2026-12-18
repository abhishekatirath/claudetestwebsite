import { cn } from '@/lib/cn'

/** Grey placeholder shown while data loads. Hidden from screen readers. */
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden="true" className={cn('animate-pulse rounded-md bg-surface-sunken', className ?? 'h-4 w-full')} />
}
