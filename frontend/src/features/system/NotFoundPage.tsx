import { Link } from 'react-router'
import { buttonClasses } from '@/components/ui'

export function NotFoundPage() {
  return (
    <section className="mx-auto max-w-2xl px-4 py-16 text-center">
      <h1 className="text-3xl font-bold">Page not found</h1>
      <p className="mt-2 text-ink-muted">The page you were looking for does not exist.</p>
      <Link to="/" className={buttonClasses('secondary', 'md', 'mt-6')}>
        Go home
      </Link>
    </section>
  )
}
