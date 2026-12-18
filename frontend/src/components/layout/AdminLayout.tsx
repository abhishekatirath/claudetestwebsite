import { NavLink, Outlet } from 'react-router'
import { adminNav } from '@/app/navigation'
import { cn } from '@/lib/cn'
import { Logo } from './Logo'
import { SideNav } from './SideNav'
import { SkipLink } from './SkipLink'

/** Staff area for authors, reviewers and admins. Role checks arrive on Day 46. */
export function AdminLayout() {
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <SkipLink />
      <aside className="border-b border-line bg-brand-900 p-4 text-white lg:sticky lg:top-0 lg:h-screen lg:border-r lg:border-b-0">
        <div className="flex items-center justify-between gap-2">
          <Logo to="/admin" light />
          <span className="rounded bg-xp-500 px-2 py-0.5 text-xs font-bold text-ink">Admin</span>
        </div>
        <div className="mt-6 hidden lg:block [&_a]:text-brand-100 [&_a:hover]:bg-brand-800 [&_a[aria-current=page]]:bg-brand-700 [&_a[aria-current=page]]:text-white">
          <SideNav items={adminNav} label="Admin" />
        </div>
        <nav aria-label="Admin (mobile)" className="mt-3 lg:hidden">
          <ul className="flex gap-1 overflow-x-auto">
            {adminNav.map((item) => (
              <li key={item.to}>
                <NavLink
                  to={item.to}
                  end={item.end}
                  className={({ isActive }) =>
                    cn(
                      'inline-flex min-h-11 items-center rounded-lg px-3 text-sm font-medium whitespace-nowrap',
                      isActive ? 'bg-brand-700 text-white' : 'text-brand-100',
                    )
                  }
                >
                  {item.label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
      </aside>
      <main id="main" tabIndex={-1} className="min-w-0 outline-none">
        <Outlet />
      </main>
    </div>
  )
}
