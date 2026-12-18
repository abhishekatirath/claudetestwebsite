import { useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useNavigate } from 'react-router'
import { Alert, Badge, Button, Skeleton } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { ApiError, apiSend } from '@/lib/api/client'
import { useExamDetail, useExams, useMyExam } from '@/lib/api/hooks'
import type { Profile } from '@/lib/api/types'
import { cn } from '@/lib/cn'

function Steps({ current }: { current: 1 | 2 }) {
  const steps = ['Exam', 'Level and study plan']
  return (
    <ol className="flex gap-2 text-sm" aria-label="Setup steps">
      {steps.map((s, i) => (
        <li
          key={s}
          aria-current={i + 1 === current ? 'step' : undefined}
          className={cn('rounded-full px-3 py-1 font-medium', i + 1 === current ? 'bg-brand-600 text-white' : 'bg-surface-sunken text-ink-muted')}
        >
          {i + 1}. {s}
        </li>
      ))}
    </ol>
  )
}

function Shell({ step, title, intro, children }: { step: 1 | 2; title: string; intro: string; children: ReactNode }) {
  return (
    <div className="mx-auto max-w-2xl px-4 py-10">
      <Steps current={step} />
      <h1 className="mt-6 text-3xl font-bold">{title}</h1>
      <p className="mt-2 text-ink-muted">{intro}</p>
      <div className="mt-6">{children}</div>
    </div>
  )
}

/** A large selectable option (radio button styled as a card). */
function Choice({
  name,
  value,
  checked,
  disabled,
  onChange,
  title,
  description,
  badge,
}: {
  name: string
  value: string
  checked: boolean
  disabled?: boolean
  onChange: (v: string) => void
  title: string
  description?: string
  badge?: ReactNode
}) {
  return (
    <label
      className={cn(
        'flex cursor-pointer items-start gap-3 rounded-xl bg-surface p-4 ring-1 ring-inset',
        checked ? 'ring-2 ring-brand-600' : 'ring-line-strong hover:ring-brand-300',
        disabled && 'cursor-not-allowed opacity-60 hover:ring-line-strong',
      )}
    >
      <input
        type="radio"
        name={name}
        value={value}
        checked={checked}
        disabled={disabled}
        onChange={() => onChange(value)}
        className="mt-1 h-4 w-4 accent-brand-600"
      />
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-2 font-semibold">
          {title} {badge}
        </span>
        {description && <span className="mt-1 block text-sm text-ink-muted">{description}</span>}
      </span>
    </label>
  )
}

function useSaveProfile() {
  const { reload } = useAuth()
  const qc = useQueryClient()
  return async (body: Partial<Record<keyof Profile, unknown>>) => {
    await apiSend<Profile>('PATCH', '/me/profile', body)
    await reload()
    await qc.invalidateQueries({ queryKey: ['progress'] })
  }
}

function errorText(e: unknown) {
  if (e instanceof ApiError) return Object.values(e.fields)[0] ?? e.message
  return 'Could not save. Please try again.'
}

/** Sends the student to the step they have not finished. */
export function OnboardingIndex() {
  const { profile } = useAuth()
  if (!profile) return null
  if (profile.onboardingStep === 'done') return <Navigate to="/app" replace />
  return <Navigate to={profile.onboardingStep === 'level' ? '/onboarding/level' : '/onboarding/exam'} replace />
}

/** Day 17: choose the exam to prepare for. */
export function ExamStep() {
  const { profile } = useAuth()
  const exams = useExams(true)
  const save = useSaveProfile()
  const navigate = useNavigate()
  const [choice, setChoice] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const selected = choice ?? profile?.examId ?? null

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!selected) {
      setError('Choose an exam to continue.')
      return
    }
    setBusy(true)
    setError(null)
    try {
      await save({ examId: selected })
      navigate('/onboarding/level')
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Shell step={1} title="Which exam are you preparing for?" intro="Your lessons, tests and missions follow this exam's syllabus.">
      <form onSubmit={onSubmit} className="space-y-4">
        {error && <Alert tone="danger">{error}</Alert>}
        <fieldset className="space-y-3">
          <legend className="sr-only">Exam</legend>
          {exams.isPending && <Skeleton className="h-20" />}
          {exams.error && <Alert tone="danger">Could not load exams. Check your connection and reload.</Alert>}
          {exams.data?.items.map((e) => (
            <Choice
              key={e.id}
              name="exam"
              value={e.id}
              checked={selected === e.id}
              disabled={!e.isActive}
              onChange={setChoice}
              title={e.name}
              description={e.isActive ? e.description : 'Not available yet.'}
              badge={e.isActive ? <Badge tone="success">Available</Badge> : <Badge>Coming soon</Badge>}
            />
          ))}
        </fieldset>
        <Button type="submit" loading={busy}>
          Continue
        </Button>
      </form>
    </Shell>
  )
}

const minuteOptions = [15, 30, 45, 60, 90, 120]

/** Day 18: choose education level, preparation track and daily study time. */
export function LevelStep() {
  const { profile } = useAuth()
  const { exam, isPending } = useMyExam()
  const detail = useExamDetail(exam?.slug)
  const save = useSaveProfile()
  const navigate = useNavigate()
  const [level, setLevel] = useState<string | null>(null)
  const [track, setTrack] = useState<string | null>(null)
  const [minutes, setMinutes] = useState<number | null>(null)
  const [date, setDate] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  if (profile && !profile.examId) return <Navigate to="/onboarding/exam" replace />

  const levelId = level ?? profile?.educationLevelId ?? null
  const trackId = track ?? profile?.trackId ?? detail.data?.tracks[0]?.id ?? null
  const daily = minutes ?? profile?.dailyMinutes ?? 30

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!levelId) {
      setError('Choose your current level of study.')
      return
    }
    setBusy(true)
    setError(null)
    try {
      await save({ educationLevelId: levelId, trackId, dailyMinutes: daily, ...(date ? { targetExamDate: date } : {}) })
      navigate('/app', { replace: true })
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Shell step={2} title="Tell us where you are" intro="We use this to pick the right starting difficulty and a daily goal you can keep.">
      <form onSubmit={onSubmit} className="space-y-8">
        {error && <Alert tone="danger">{error}</Alert>}
        {(isPending || detail.isPending) && <Skeleton className="h-40" />}
        {detail.data && (
          <>
            <fieldset className="space-y-3">
              <legend className="mb-2 font-semibold">Your current level for {detail.data.shortName}</legend>
              {detail.data.levels.map((l) => (
                <Choice key={l.id} name="level" value={l.id} checked={levelId === l.id} onChange={setLevel} title={l.name} />
              ))}
            </fieldset>

            {detail.data.tracks.length > 0 && (
              <fieldset className="space-y-3">
                <legend className="mb-2 font-semibold">Preparation track</legend>
                {detail.data.tracks.map((t) => (
                  <Choice key={t.id} name="track" value={t.id} checked={trackId === t.id} onChange={setTrack} title={t.name} description={t.description} />
                ))}
              </fieldset>
            )}

            <fieldset>
              <legend className="mb-2 font-semibold">Daily study goal</legend>
              <div className="flex flex-wrap gap-2">
                {minuteOptions.map((m) => (
                  <label
                    key={m}
                    className={cn(
                      'inline-flex min-h-11 cursor-pointer items-center rounded-lg px-4 text-sm font-medium ring-1 ring-inset',
                      daily === m ? 'bg-brand-600 text-white ring-brand-600' : 'bg-surface ring-line-strong',
                    )}
                  >
                    <input type="radio" name="minutes" value={m} checked={daily === m} onChange={() => setMinutes(m)} className="sr-only" />
                    {m} min
                  </label>
                ))}
              </div>
            </fieldset>

            <div>
              <label htmlFor="exam-date" className="block font-semibold">
                Exam date <span className="font-normal text-ink-muted">(optional)</span>
              </label>
              <input
                id="exam-date"
                type="date"
                value={date}
                onChange={(e) => setDate(e.target.value)}
                className="mt-2 block min-h-11 rounded-lg bg-surface px-3 ring-1 ring-inset ring-line-strong"
              />
            </div>
          </>
        )}
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" loading={busy} disabled={!detail.data}>
            Start learning
          </Button>
          <Link to="/onboarding/exam" className="text-sm font-medium text-brand-700 underline">
            Change exam
          </Link>
        </div>
      </form>
    </Shell>
  )
}
