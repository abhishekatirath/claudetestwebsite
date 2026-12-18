import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Button, buttonClasses, Card, CardBody, CardHeader } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { useExamDetail, useMyExam } from '@/lib/api/hooks'
import { apiSend } from '@/lib/api/client'
import { haptic, hapticsEnabled, hapticsSupported, setHapticsEnabled } from '@/lib/haptics'

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-wrap justify-between gap-2 border-b border-line py-3 last:border-0">
      <dt className="text-ink-muted">{label}</dt>
      <dd className="font-medium">{value}</dd>
    </div>
  )
}

/** Account and study settings (change exam/level reuses the onboarding steps). */
export function ProfilePage() {
  const { user, profile, logout } = useAuth()
  const { exam } = useMyExam()
  const detail = useExamDetail(exam?.slug)
  const navigate = useNavigate()
  const level = detail.data?.levels.find((l) => l.id === profile?.educationLevelId)
  const track = detail.data?.tracks.find((t) => t.id === profile?.trackId)

  return (
    <PageContainer>
      <PageHeader title="Profile" description="Your account and study plan." />
      <div className="mt-8 grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader title="Account" />
          <CardBody>
            <dl>
              <Row label="Name" value={user?.displayName ?? '—'} />
              <Row label="Email" value={user?.email ?? '—'} />
            </dl>
            <Button
              variant="secondary"
              className="mt-4"
              onClick={async () => {
                await logout()
                navigate('/', { replace: true })
              }}
            >
              Log out
            </Button>
          </CardBody>
        </Card>
        <Card>
          <CardHeader title="Study plan" />
          <CardBody>
            <dl>
              <Row label="Exam" value={exam?.name ?? 'Not chosen'} />
              <Row label="Level" value={level?.name ?? 'Not chosen'} />
              <Row label="Track" value={track?.name ?? '—'} />
              <Row label="Daily goal" value={profile?.dailyMinutes ? `${profile.dailyMinutes} minutes` : '—'} />
              <Row label="Exam date" value={profile?.targetExamDate ?? '—'} />
            </dl>
            <div className="mt-4 flex flex-wrap gap-2">
              <Link to="/onboarding/level" className={buttonClasses('secondary', 'sm')}>
                Change level and goal
              </Link>
              <Link to="/onboarding/exam" className={buttonClasses('ghost', 'sm')}>
                Change exam
              </Link>
            </div>
          </CardBody>
        </Card>
        <Preferences />
      </div>
    </PageContainer>
  )
}

/** Leaderboard visibility (D-11) and phone vibration (stored on this device). */
function Preferences() {
  const { profile, reload } = useAuth()
  const [vibrate, setVibrate] = useState(hapticsEnabled)
  const [saving, setSaving] = useState(false)
  return (
    <Card>
      <CardHeader title="Preferences" />
      <CardBody className="space-y-4">
        <label className="flex min-h-11 items-center gap-3">
          <input
            type="checkbox"
            className="h-5 w-5"
            checked={profile?.leaderboardOptIn ?? true}
            disabled={saving || !profile}
            onChange={async (e) => {
              setSaving(true)
              try {
                await apiSend('PATCH', '/me/profile', { leaderboardOptIn: e.target.checked })
                await reload()
              } finally {
                setSaving(false)
              }
            }}
          />
          <span>
            Show my display name on weekly leaderboards
            <span className="block text-sm text-ink-muted">Your email is never shown.</span>
          </span>
        </label>
        <label className="flex min-h-11 items-center gap-3">
          <input
            type="checkbox"
            className="h-5 w-5"
            checked={vibrate}
            onChange={(e) => {
              setHapticsEnabled(e.target.checked)
              setVibrate(e.target.checked)
              if (e.target.checked) haptic('success')
            }}
          />
          <span>
            Vibrate on correct answers, rewards and in the 3D world
            <span className="block text-sm text-ink-muted">
              {hapticsSupported() ? 'Saved on this device.' : 'This device or browser does not support vibration.'}
            </span>
          </span>
        </label>
      </CardBody>
    </Card>
  )
}
