import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { Spinner } from '@/components/ui'
import { useAuth } from './authContext'

type Props = {
  children: ReactNode
  /** Send students who have not finished onboarding to /onboarding. */
  requireOnboarding?: boolean
}

/** Shows children only to signed-in users; others go to the login page. */
export function RequireAuth({ children, requireOnboarding = false }: Props) {
  const { status, profile } = useAuth()
  const location = useLocation()

  if (status === 'checking') {
    return (
      <div className="flex min-h-[50vh] items-center justify-center">
        <Spinner label="Loading your account" />
      </div>
    )
  }
  if (status === 'signedOut') {
    const next = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?next=${next}`} replace />
  }
  if (requireOnboarding && profile && profile.onboardingStep !== 'done') {
    return <Navigate to="/onboarding" replace />
  }
  return <>{children}</>
}
