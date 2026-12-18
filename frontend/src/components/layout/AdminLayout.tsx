import { Navigate, NavLink, Outlet, useLocation } from 'react-router'
import { Spinner } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { adminNav } from '@/app/navigation'
import { cn } from '@/lib/cn'
import { Logo } from './Logo'
import { SideNav } from './SideNav'
import { SkipLink } from './SkipLink'

/** Staff area for authors, reviewers and admins (Day 46). The API checks every role again. */
export function AdminLayout() {
  const { status, user } = useAuth()
  const location = useLocation()
  if (status === 'checking') {
    return (
      <div className="flex min-h-[50vh] items-center justify-center">
        <Spinner label="Loading your account" />
      </div>
    )
  }
  if (status === 'signedOut' || !user) {
    return <Navigate to={`/login?next=${encodeURIComponent(location.pathname)}`} replace />
  }
  const roles = user.roles
  const items = adminNav.filter((i) => !i.roles || i.roles.some((r) => roles.includes(r)))
  if (!roles.some((r) => r !== 'student')) {
    return (
      <main id="main" className="mx-auto max-w-lg p-8">
        <h1 className="text-2xl font-bold">Staff only</h1>
        <p className="mt-2 text-ink-muted">This area is for content authors, reviewers and admins.</p>
        <a href="/app" className="mt-4 inline-block text-brand-700 underline">
          Back to the app
        </a>
      </main>
    )
  }
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <SkipLink />
      <aside className="border-b border-line bg-brand-900 p-4 text-white lg:sticky lg:top-0 lg:h-screen lg:border-r lg:border-b-0">
        <div className="flex items-center justify-between gap-2">
          <Logo to="/admin" light />
          <span className="rounded bg-xp-500 px-2 py-0.5 text-xs font-bold text-ink">Staff</span>
        </div>
        <div className="mt-6 hidden lg:block [&_a]:text-brand-100 [&_a:hover]:bg-brand-800 [&_a[aria-current=page]]:bg-brand-700 [&_a[aria-current=page]]:text-white">
          <SideNav items={items} label="Admin" />
        </div>
        <nav aria-label="Admin (mobile)" className="mt-3 lg:hidden">
          <ul className="flex gap-1 overflow-x-auto">
            {items.map((item) => (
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
