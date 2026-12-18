import { Link } from 'react-router'

export function NotFoundPage() {
  return (
    <main className="mx-auto max-w-2xl px-4 py-16 text-center">
      <h1 className="text-3xl font-bold">Page not found</h1>
      <p className="mt-2 text-slate-600">The page you were looking for does not exist.</p>
      <Link to="/" className="mt-6 inline-block font-medium text-brand-600 hover:underline">
        Go home
      </Link>
    </main>
  )
}
