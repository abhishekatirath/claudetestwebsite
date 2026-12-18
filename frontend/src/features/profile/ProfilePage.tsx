import { Link, useNavigate } from 'react-router'
import { PageContainer, PageHeader } from '@/components/layout/PageHeader'
import { Button, buttonClasses, Card, CardBody, CardHeader } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { useExamDetail, useMyExam } from '@/lib/api/hooks'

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
      </div>
    </PageContainer>
  )
}
