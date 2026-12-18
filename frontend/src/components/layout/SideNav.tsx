import { NavLink } from 'react-router'
import type { NavItem } from '@/app/navigation'
import { cn } from '@/lib/cn'

/** Vertical navigation for desktop sidebars. */
export function SideNav({ items, label }: { items: NavItem[]; label: string }) {
  return (
    <nav aria-label={label}>
      <ul className="space-y-1">
        {items.map(({ to, label: text, icon: Icon, end }) => (
          <li key={to}>
            <NavLink
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  'flex min-h-11 items-center gap-3 rounded-lg px-3 font-medium transition-colors',
                  isActive ? 'bg-brand-50 text-brand-800' : 'text-ink-muted hover:bg-surface-sunken hover:text-ink',
                )
              }
            >
              <Icon className="h-5 w-5 shrink-0" aria-hidden="true" />
              {text}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  )
}

/** Fixed bottom tab bar for phones. */
export function BottomNav({ items }: { items: NavItem[] }) {
  return (
    <nav
      aria-label="Main (mobile)"
      className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] lg:hidden"
    >
      <ul className="grid" style={{ gridTemplateColumns: `repeat(${items.length}, minmax(0, 1fr))` }}>
        {items.map(({ to, label, icon: Icon, end }) => (
          <li key={to}>
            <NavLink
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  'flex min-h-14 flex-col items-center justify-center gap-0.5 px-1 text-xs font-medium',
                  isActive ? 'text-brand-700' : 'text-ink-subtle',
                )
              }
            >
              <Icon className="h-5 w-5" aria-hidden="true" />
              <span className="truncate">{label.replace('Daily ', '').replace(' Library', 's')}</span>
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  )
}
