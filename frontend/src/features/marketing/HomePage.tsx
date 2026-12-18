import { Link } from 'react-router'

/** Placeholder home page. The real landing page is built on Day 87. */
export function HomePage() {
  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center px-4 py-16">
      <p className="font-medium text-accent-500">GATE Civil Engineering · Geotechnical first</p>
      <h1 className="mt-3 text-4xl font-bold tracking-tight text-slate-900 sm:text-5xl">Engineering Quest</h1>
      <p className="mt-4 text-xl text-slate-600">Learn. Practise. Level Up. Crack Your Exam.</p>
      <p className="mt-6 max-w-prose text-slate-600">
        The app is under construction. Lessons, practice, missions and mock tests arrive over the coming development days.
      </p>
      <div className="mt-8">
        <Link
          to="/status"
          className="inline-flex min-h-11 items-center rounded-lg bg-brand-600 px-4 py-2 font-medium text-white hover:bg-brand-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-600"
        >
          Check system status
        </Link>
      </div>
    </main>
  )
}
