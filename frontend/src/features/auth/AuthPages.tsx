import { useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { Alert, Button, Card, CardBody, TextField } from '@/components/ui'
import { ApiError } from '@/lib/api/client'
import { safeNext, useAuth } from './authContext'

const MIN_PASSWORD = 10

function AuthCard({ title, intro, children, footer }: { title: string; intro: string; children: ReactNode; footer: ReactNode }) {
  return (
    <div className="mx-auto max-w-md px-4 py-10 sm:py-16">
      <h1 className="text-3xl font-bold">{title}</h1>
      <p className="mt-2 text-ink-muted">{intro}</p>
      <Card className="mt-6">
        <CardBody>{children}</CardBody>
      </Card>
      <p className="mt-6 text-center text-sm text-ink-muted">{footer}</p>
    </div>
  )
}

function messageFor(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.code === 'rate_limited') return 'Too many attempts. Please wait a minute and try again.'
    return e.message
  }
  return 'Something went wrong. Please try again.'
}

function useNextPath() {
  const [params] = useSearchParams()
  return safeNext(params.get('next')) ?? '/app'
}

/** Day 15: log in with email and password. */
export function LoginPage() {
  const { login, status } = useAuth()
  const next = useNextPath()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  // Once signed in (also after a successful login below) go to the page the
  // visitor originally asked for.
  if (status === 'signedIn') return <Navigate to={next} replace />

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    if (!email.trim() || !password) {
      setError('Enter your email and password.')
      return
    }
    setBusy(true)
    try {
      await login(email.trim(), password)
    } catch (err) {
      setError(messageFor(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthCard
      title="Log in"
      intro="Welcome back. Continue where you left off."
      footer={
        <>
          New here?{' '}
          <Link to="/register" className="font-semibold text-brand-700 underline">
            Create an account
          </Link>
        </>
      }
    >
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {error && <Alert tone="danger">{error}</Alert>}
        <TextField label="Email" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
        <TextField
          label="Password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        <Button type="submit" className="w-full" loading={busy}>
          Log in
        </Button>
      </form>
    </AuthCard>
  )
}

type Fields = { displayName?: string; email?: string; password?: string }

/** Day 15: create a student account. */
export function RegisterPage() {
  const { register, status } = useAuth()
  const navigate = useNavigate()
  const [displayName, setDisplayName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [fields, setFields] = useState<Fields>({})
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  if (status === 'signedIn') return <Navigate to="/app" replace />

  function check(): Fields {
    const f: Fields = {}
    if (!displayName.trim()) f.displayName = 'Tell us what to call you.'
    else if (displayName.trim().length > 60) f.displayName = 'Use 60 characters or fewer.'
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) f.email = 'Enter a valid email address.'
    if (password.length < MIN_PASSWORD) f.password = `Use at least ${MIN_PASSWORD} characters.`
    else if (password.length > 128) f.password = 'Use 128 characters or fewer.'
    return f
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    const f = check()
    setFields(f)
    if (Object.keys(f).length) return
    setBusy(true)
    try {
      await register({ displayName: displayName.trim(), email: email.trim(), password })
      navigate('/onboarding', { replace: true })
    } catch (err) {
      if (err instanceof ApiError && err.code === 'email_taken') setFields({ email: err.message })
      else if (err instanceof ApiError && err.status === 422) setFields(err.fields as Fields)
      else setError(messageFor(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthCard
      title="Create your account"
      intro="Free to start. Choose your exam in the next step."
      footer={
        <>
          Already have an account?{' '}
          <Link to="/login" className="font-semibold text-brand-700 underline">
            Log in
          </Link>
        </>
      }
    >
      <form onSubmit={onSubmit} noValidate className="space-y-4">
        {error && <Alert tone="danger">{error}</Alert>}
        <TextField
          label="Your name"
          autoComplete="nickname"
          hint="Shown on leaderboards. You can opt out later."
          value={displayName}
          onChange={(e) => setDisplayName(e.target.value)}
          error={fields.displayName}
        />
        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          error={fields.email}
        />
        <TextField
          label="Password"
          type="password"
          autoComplete="new-password"
          hint={`At least ${MIN_PASSWORD} characters.`}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          error={fields.password}
        />
        <Button type="submit" className="w-full" loading={busy}>
          Create account
        </Button>
      </form>
    </AuthCard>
  )
}
