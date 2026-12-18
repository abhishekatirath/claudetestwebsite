import { Flame } from 'lucide-react'
import { Outlet } from 'react-router'
import { studentNav } from '@/app/navigation'
import { XPBar } from '@/components/game/XPBar'
import { Logo } from './Logo'
import { BottomNav, SideNav } from './SideNav'
import { SkipLink } from './SkipLink'

/**
 * Student area: sidebar on desktop, bottom tab bar on phones, and a top bar
 * with level, XP and streak. Progress values are starting values until the
 * gamification API exists (Day 31).
 */
export function AppLayout() {
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <SkipLink />
      <aside className="hidden border-r border-line bg-surface lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col lg:gap-6 lg:p-4">
        <Logo to="/app" />
        <SideNav items={studentNav} label="Main" />
      </aside>

      <div className="flex min-h-screen flex-col pb-16 lg:pb-0">
        <header className="sticky top-0 z-20 border-b border-line bg-surface/95 backdrop-blur">
          <div className="flex items-center gap-4 px-4 py-2.5">
            <div className="lg:hidden">
              <Logo to="/app" />
            </div>
            <div className="ml-auto flex min-w-0 items-center gap-4 sm:w-80">
              <div className="hidden min-w-0 flex-1 sm:block">
                <XPBar level={1} xpIntoLevel={0} xpForLevel={100} compact />
              </div>
              <span
                className="inline-flex items-center gap-1 rounded-full bg-surface-sunken px-2.5 py-1 text-sm font-semibold"
                aria-label="Study streak: 0 days"
              >
                <Flame className="h-4 w-4 text-xp-500" aria-hidden="true" />0
              </span>
            </div>
          </div>
        </header>
        <main id="main" tabIndex={-1} className="flex-1 outline-none">
          <Outlet />
        </main>
      </div>

      <BottomNav items={studentNav.filter((i) => i.mobile)} />
    </div>
  )
}
