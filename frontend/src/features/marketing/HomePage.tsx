import { Link } from 'react-router'
import { buttonClasses } from '@/components/ui'

/** Placeholder home page. The public landing page is built on Day 87. */
export function HomePage() {
  return (
    <section className="mx-auto max-w-6xl px-4 py-16 sm:py-24">
      <p className="font-medium text-xp-700">GATE Civil Engineering · Geotechnical first</p>
      <h1 className="mt-3 max-w-3xl text-4xl font-bold sm:text-6xl">Engineering Quest</h1>
      <p className="mt-4 text-xl text-ink-muted">Learn. Practise. Level Up. Crack Your Exam.</p>
      <p className="mt-6 max-w-prose text-ink-muted">
        The app is under construction. You can sign up and explore the Geotechnical Engineering map now; lessons, practice, missions and mock tests arrive over the coming development days.
      </p>
      <div className="mt-8 flex flex-wrap gap-3">
        <Link to="/register" className={buttonClasses('primary', 'lg')}>
          Create your free account
        </Link>
        <Link to="/status" className={buttonClasses('secondary', 'lg')}>
          Check system status
        </Link>
      </div>
    </section>
  )
}
