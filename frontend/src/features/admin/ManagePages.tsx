import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { Alert, Badge, Button, Card, CardBody, CardHeader, EmptyState, Skeleton, StatTileLite, TextField } from './ui'
import { ApiError, apiSend, request } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import { useExams, useSubjectMap } from '@/lib/api/hooks'
import { AdminPage, Select, Table, TextArea } from './shared'
import { plain, useApi } from './useApi'

// ---------- Overview (Day 46) ----------

type Analytics = {
  funnel: { registered: number; onboarded: number; openedLesson: number; answeredQuestion: number; finishedTest: number; activeEver: number }
  activeToday: number
  activeInWindow: number
  returningInWindow: number
  missions: { assigned: number; completed: number }
  mistakes: { total: number; defeated: number; explained: number }
  mistakeCategories: { category: string; n: number }[]
  xpByRule: { ruleCode: string; events: number; xp: number; students: number }[]
  levels: { level: number; students: number }[]
}

export function OverviewPage() {
  const queue = useApi<{ items: unknown[] }>('/review/queue')
  return (
    <AdminPage title="Overview" description="Where content stands and what needs attention.">
      <div className="grid gap-4 sm:grid-cols-3">
        <StatTileLite label="Waiting for review" value={queue.data?.items.length ?? '—'} to="/admin/review" />
        <StatTileLite label="Write content" value="Editor" to="/admin/content/questions" />
        <StatTileLite label="Content guide" value="docs/11" />
      </div>
      <Card className="mt-6">
        <CardHeader title="How content gets to students" />
        <CardBody>
          <ol className="list-decimal space-y-1 pl-5 text-sm">
            <li>An author writes a draft (question, lesson, revision card or interview question) and sends it for review.</li>
            <li>The subject expert checks the engineering and approves it, or sends it back with comments.</li>
            <li>A reviewer or admin publishes approved items. Students see only published content.</li>
            <li>Students can report problems; admins can withdraw an item at once.</li>
          </ol>
        </CardBody>
      </Card>
    </AdminPage>
  )
}

// ---------- Reported errors (Day 65) ----------

type Report = { id: string; questionId: string; reason: string; details: string; status: string; stemPreview: string; createdAt: string }

export function ReportsPage() {
  const qc = useQueryClient()
  const [status, setStatus] = useState('open')
  const list = useApi<{ items: Report[] }>(`/admin/reports?status=${status}`)
  const resolve = useMutation({
    mutationFn: (v: { id: string; status: string }) => apiSend('PATCH', `/admin/reports/${v.id}`, { status: v.status }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  return (
    <AdminPage title="Reported errors" description="Problems students found in questions. Withdraw a question from the review page if it is wrong.">
      <Select label="Show" value={status} onChange={(e) => setStatus(e.target.value)} className="w-48">
        <option value="open">Open</option>
        <option value="fixed">Fixed</option>
        <option value="rejected">Rejected</option>
      </Select>
      <div className="mt-4">
        {list.isPending ? (
          <Skeleton className="h-40" />
        ) : list.error ? (
          <Alert tone="danger">{errorText(list.error)}</Alert>
        ) : list.data.items.length === 0 ? (
          <EmptyState title="No reports">Nothing to look at.</EmptyState>
        ) : (
          <Table head={['Question', 'Reason', 'Details', '']}>
            {list.data.items.map((r) => (
              <tr key={r.id}>
                <td className="px-3 py-2">
                  <Link to={`/admin/review/question/${r.questionId}`} className="text-brand-700 underline">
                    {plain(r.stemPreview, 80)}
                  </Link>
                </td>
                <td className="px-3 py-2">{r.reason.replace('_', ' ')}</td>
                <td className="px-3 py-2">{r.details || '—'}</td>
                <td className="px-3 py-2">
                  {r.status === 'open' && (
                    <div className="flex gap-1">
                      <Button size="sm" onClick={() => resolve.mutate({ id: r.id, status: 'fixed' })}>
                        Fixed
                      </Button>
                      <Button size="sm" variant="ghost" onClick={() => resolve.mutate({ id: r.id, status: 'rejected' })}>
                        Not a problem
                      </Button>
                    </div>
                  )}
                </td>
              </tr>
            ))}
          </Table>
        )}
      </div>
    </AdminPage>
  )
}

// ---------- Users, roles and invites (Days 46, 60) ----------

type UserRow = { id: string; email: string; displayName: string; status: string; roles: string[]; createdAt: string }
type Invite = { code: string; note: string; maxUses: number; uses: number; expiresAt: string | null; disabled: boolean }
const staffRoles = ['author', 'reviewer', 'admin']

export function UsersPage() {
  const qc = useQueryClient()
  const [q, setQ] = useState('')
  const [search, setSearch] = useState('')
  const users = useApi<{ items: UserRow[] }>(`/admin/users?q=${encodeURIComponent(search)}`)
  const invites = useApi<{ items: Invite[] }>('/admin/invites')
  const roles = useMutation({
    mutationFn: (v: { id: string; roles: string[] }) => apiSend('PUT', `/admin/users/${v.id}/roles`, { roles: v.roles }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  const status = useMutation({
    mutationFn: (v: { id: string; status: string }) => apiSend('PATCH', `/admin/users/${v.id}`, { status: v.status }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  const [note, setNote] = useState('')
  const [uses, setUses] = useState('30')
  const invite = useMutation({
    mutationFn: () => apiSend('POST', '/admin/invites', { note, maxUses: Number(uses) }),
    onSuccess: () => {
      setNote('')
      void qc.invalidateQueries({ queryKey: ['admin'] })
    },
  })
  const disable = useMutation({
    mutationFn: (v: { code: string; disabled: boolean }) => apiSend('PATCH', `/admin/invites/${v.code}`, { disabled: v.disabled }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  return (
    <AdminPage title="Users & invites" description="Give staff roles, suspend accounts, and create invite codes for the closed pilot.">
      <form
        className="flex flex-wrap items-end gap-2"
        onSubmit={(e: FormEvent) => {
          e.preventDefault()
          setSearch(q)
        }}
      >
        <TextField label="Search by name or email" value={q} onChange={(e) => setQ(e.target.value)} className="min-w-64" />
        <Button type="submit" variant="secondary">
          Search
        </Button>
      </form>
      {(roles.error || status.error) && (
        <div className="mt-3">
          <Alert tone="danger">{errorText(roles.error ?? status.error)}</Alert>
        </div>
      )}
      <div className="mt-4">
        {users.isPending ? (
          <Skeleton className="h-40" />
        ) : users.error ? (
          <Alert tone="danger">{errorText(users.error)}</Alert>
        ) : (
          <Table head={['User', 'Staff roles', 'Status']}>
            {users.data.items.map((u) => (
              <tr key={u.id}>
                <td className="px-3 py-2">
                  <span className="font-medium">{u.displayName}</span>
                  <span className="block text-xs text-ink-muted">{u.email}</span>
                </td>
                <td className="px-3 py-2">
                  <div className="flex flex-wrap gap-3">
                    {staffRoles.map((r) => (
                      <label key={r} className="inline-flex min-h-11 items-center gap-1">
                        <input
                          type="checkbox"
                          checked={u.roles.includes(r)}
                          onChange={(e) => {
                            const next = u.roles.filter((x) => staffRoles.includes(x) && x !== r)
                            roles.mutate({ id: u.id, roles: e.target.checked ? [...next, r] : next })
                          }}
                        />
                        {r}
                      </label>
                    ))}
                  </div>
                </td>
                <td className="px-3 py-2">
                  <Button size="sm" variant={u.status === 'active' ? 'ghost' : 'secondary'} onClick={() => status.mutate({ id: u.id, status: u.status === 'active' ? 'suspended' : 'active' })}>
                    {u.status === 'active' ? 'Suspend' : 'Reactivate'}
                  </Button>
                  {u.status !== 'active' && <Badge tone="danger">{u.status}</Badge>}
                </td>
              </tr>
            ))}
          </Table>
        )}
      </div>

      <h2 className="mt-10 text-xl font-bold">Invite codes</h2>
      <p className="mt-1 text-sm text-ink-muted">Used when the server runs with REGISTRATION_MODE=invite (closed pilot).</p>
      <form
        className="mt-3 flex flex-wrap items-end gap-2"
        onSubmit={(e: FormEvent) => {
          e.preventDefault()
          invite.mutate()
        }}
      >
        <TextField label="Note (e.g. college batch)" value={note} onChange={(e) => setNote(e.target.value)} />
        <TextField label="Uses allowed" type="number" min={1} max={1000} value={uses} onChange={(e) => setUses(e.target.value)} className="w-32" />
        <Button type="submit" loading={invite.isPending}>
          Create code
        </Button>
      </form>
      {invite.error && <Alert tone="danger">{errorText(invite.error)}</Alert>}
      <ul className="mt-4 space-y-2">
        {invites.data?.items.map((i) => (
          <li key={i.code} className="flex flex-wrap items-center gap-3 rounded-lg p-3 ring-1 ring-line ring-inset">
            <code className="text-lg font-bold">{i.code}</code>
            <span className="text-sm text-ink-muted">
              {i.uses}/{i.maxUses} used {i.note && `· ${i.note}`}
            </span>
            {i.disabled && <Badge tone="danger">Disabled</Badge>}
            <Button size="sm" variant="ghost" onClick={() => disable.mutate({ code: i.code, disabled: !i.disabled })}>
              {i.disabled ? 'Enable' : 'Disable'}
            </Button>
          </li>
        ))}
      </ul>
    </AdminPage>
  )
}

// ---------- Pilot analytics, quality and coverage (Days 61-76) ----------

type Coverage = {
  topics: { chapterName: string; topicName: string; lessons: number; questions: number; easy: number; medium: number; hard: number; cards: number; interview: number; inProgress: number; gaps: string[] }[]
  readyTopics: number
  targets: { lessons: number; questions: number; cards: number }
}
type Quality = { items: { id: string; stemPreview: string; answers: number; accuracy: number; avgMs: number; openReports: number; flag: string }[] }

export function AnalyticsPage() {
  const [days, setDays] = useState('7')
  const a = useApi<Analytics>(`/admin/analytics?days=${days}`)
  const cov = useApi<Coverage>(`/admin/coverage?subject=${DEFAULT_SUBJECT}`)
  const quality = useApi<Quality>('/admin/question-quality')
  const pct = (n: number, d: number) => (d ? `${Math.round((n / d) * 100)}%` : '—')
  return (
    <AdminPage title="Pilot analytics" description="Counts only. No answers of individual students are shown here.">
      <Select label="Window" value={days} onChange={(e) => setDays(e.target.value)} className="w-40">
        <option value="7">Last 7 days</option>
        <option value="14">Last 14 days</option>
        <option value="30">Last 30 days</option>
      </Select>
      {a.isPending ? (
        <Skeleton className="mt-4 h-40" />
      ) : a.error ? (
        <Alert tone="danger">{errorText(a.error)}</Alert>
      ) : (
        <>
          <h2 className="mt-6 text-lg font-bold">Sign-up funnel</h2>
          <div className="mt-2 grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
            <StatTileLite label="Registered" value={a.data.funnel.registered} />
            <StatTileLite label="Finished setup" value={`${a.data.funnel.onboarded} (${pct(a.data.funnel.onboarded, a.data.funnel.registered)})`} />
            <StatTileLite label="Opened a lesson" value={a.data.funnel.openedLesson} />
            <StatTileLite label="Answered a question" value={a.data.funnel.answeredQuestion} />
            <StatTileLite label="Finished a test" value={a.data.funnel.finishedTest} />
            <StatTileLite label="Active today" value={a.data.activeToday} />
          </div>
          <h2 className="mt-6 text-lg font-bold">Engagement</h2>
          <div className="mt-2 grid gap-3 sm:grid-cols-4">
            <StatTileLite label="Active in window" value={a.data.activeInWindow} />
            <StatTileLite label="Came back (2+ days)" value={`${a.data.returningInWindow} (${pct(a.data.returningInWindow, a.data.activeInWindow)})`} />
            <StatTileLite label="Missions completed" value={pct(a.data.missions.completed, a.data.missions.assigned)} />
            <StatTileLite label="Mistakes defeated" value={pct(a.data.mistakes.defeated, a.data.mistakes.total)} />
          </div>
          <div className="mt-6 grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader title="XP by rule (game balance)" />
              <CardBody>
                <Table head={['Rule', 'Events', 'XP', 'Students']}>
                  {a.data.xpByRule.map((x) => (
                    <tr key={x.ruleCode}>
                      <td className="px-3 py-1">{x.ruleCode}</td>
                      <td className="px-3 py-1">{x.events}</td>
                      <td className="px-3 py-1">{x.xp}</td>
                      <td className="px-3 py-1">{x.students}</td>
                    </tr>
                  ))}
                </Table>
              </CardBody>
            </Card>
            <Card>
              <CardHeader title="Why students made mistakes" />
              <CardBody>
                <ul className="space-y-1 text-sm">
                  {a.data.mistakeCategories.map((m) => (
                    <li key={m.category} className="flex justify-between">
                      <span>{m.category.replace('_', ' ')}</span>
                      <span className="tabular-nums">{m.n}</span>
                    </li>
                  ))}
                </ul>
              </CardBody>
            </Card>
          </div>
        </>
      )}

      <h2 className="mt-10 text-lg font-bold">Content coverage</h2>
      {cov.data && (
        <>
          <p className="mt-1 text-sm text-ink-muted">
            {cov.data.readyTopics} of {cov.data.topics.length} topics meet the targets ({cov.data.targets.lessons} lesson, {cov.data.targets.questions} questions with easy, medium and hard, {cov.data.targets.cards} revision cards).
          </p>
          <div className="mt-2">
            <Table head={['Topic', 'Lessons', 'Questions (E/M/H)', 'Cards', 'Interview', 'Drafts', 'Gaps']}>
              {cov.data.topics.map((t) => (
                <tr key={`${t.chapterName}-${t.topicName}`}>
                  <td className="px-3 py-1">
                    {t.topicName}
                    <span className="block text-xs text-ink-muted">{t.chapterName}</span>
                  </td>
                  <td className="px-3 py-1">{t.lessons}</td>
                  <td className="px-3 py-1">
                    {t.questions} ({t.easy}/{t.medium}/{t.hard})
                  </td>
                  <td className="px-3 py-1">{t.cards}</td>
                  <td className="px-3 py-1">{t.interview}</td>
                  <td className="px-3 py-1">{t.inProgress}</td>
                  <td className="px-3 py-1 text-xs">{t.gaps.join(', ').replace(/_/g, ' ') || 'Ready'}</td>
                </tr>
              ))}
            </Table>
          </div>
        </>
      )}

      <h2 className="mt-10 text-lg font-bold">Question quality</h2>
      <p className="mt-1 text-sm text-ink-muted">After 20 answers, very high or very low accuracy is flagged for the expert to recheck.</p>
      <div className="mt-2">
        {quality.data && (
          <Table head={['Question', 'Answers', 'Accuracy', 'Avg time', 'Flag']}>
            {quality.data.items.map((q) => (
              <tr key={q.id}>
                <td className="px-3 py-1">
                  <Link className="text-brand-700 underline" to={`/admin/review/question/${q.id}`}>
                    {plain(q.stemPreview, 70)}
                  </Link>
                </td>
                <td className="px-3 py-1">{q.answers}</td>
                <td className="px-3 py-1">{Math.round(q.accuracy * 100)}%</td>
                <td className="px-3 py-1">{Math.round(q.avgMs / 1000)} s</td>
                <td className="px-3 py-1">{q.flag ? <Badge tone="warning">{q.flag.replace(/_/g, ' ')}</Badge> : ''}</td>
              </tr>
            ))}
          </Table>
        )}
      </div>
    </AdminPage>
  )
}

// ---------- Game rules and switches (Days 45, 66, 72) ----------

type XPRule = { code: string; description: string; baseXp: number; dailyCap: number | null; active: boolean }
type Rules = { xpRules: XPRule[]; mastery: { version: number; settings: Record<string, unknown> } }
type Setting = { key: string; value: boolean; description: string }

export function SettingsPage() {
  const qc = useQueryClient()
  const rules = useApi<Rules>('/admin/game-rules')
  const settings = useApi<{ items: Setting[] }>('/admin/settings')
  const saveRule = useMutation({
    mutationFn: (r: XPRule) => apiSend('PUT', `/admin/game-rules/xp/${r.code}`, { baseXp: r.baseXp, dailyCap: r.dailyCap, active: r.active }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  const toggle = useMutation({
    mutationFn: (s: Setting) => apiSend('PUT', `/admin/settings/${s.key}`, { value: !s.value }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
  const [mastery, setMastery] = useState<string | null>(null)
  const saveMastery = useMutation({
    mutationFn: () => apiSend('PUT', '/admin/game-rules/mastery', { settings: JSON.parse(mastery ?? '{}') }),
    onSuccess: () => {
      setMastery(null)
      void qc.invalidateQueries({ queryKey: ['admin'] })
    },
  })
  return (
    <AdminPage title="Game rules" description="Change XP, caps and mastery settings without a new release. Every change is recorded in the audit log.">
      <h2 className="text-lg font-bold">Switches</h2>
      <ul className="mt-2 space-y-2">
        {settings.data?.items.map((s) => (
          <li key={s.key}>
            <label className="flex min-h-11 items-center gap-3">
              <input type="checkbox" className="h-5 w-5" checked={s.value} onChange={() => toggle.mutate(s)} />
              <span>
                <span className="font-medium">{s.key.replace(/_/g, ' ')}</span>
                <span className="block text-sm text-ink-muted">{s.description}</span>
              </span>
            </label>
          </li>
        ))}
      </ul>

      <h2 className="mt-8 text-lg font-bold">XP rules</h2>
      {saveRule.error && <Alert tone="danger">{errorText(saveRule.error)}</Alert>}
      {rules.data && (
        <div className="mt-2">
          <Table head={['Rule', 'XP', 'Daily cap', 'On', '']}>
            {rules.data.xpRules.map((r) => (
              <RuleRow key={r.code} rule={r} onSave={(x) => saveRule.mutate(x)} />
            ))}
          </Table>
        </div>
      )}

      <h2 className="mt-8 text-lg font-bold">Mastery settings (v{rules.data?.mastery.version})</h2>
      <p className="mt-1 text-sm text-ink-muted">Weights must add up to 1. Saving creates a new version; old versions are kept.</p>
      {rules.data && (
        <div className="mt-2 max-w-2xl space-y-2">
          <TextArea
            label="Settings (JSON)"
            rows={12}
            value={mastery ?? JSON.stringify(rules.data.mastery.settings, null, 2)}
            onChange={(e) => setMastery(e.target.value)}
          />
          {saveMastery.error && (
            <Alert tone="danger">
              {saveMastery.error instanceof ApiError
                ? Object.entries(saveMastery.error.fields).map(([k, v]) => `${k}: ${v}`).join(' ') || saveMastery.error.message
                : 'Not valid JSON.'}
            </Alert>
          )}
          <Button onClick={() => saveMastery.mutate()} disabled={mastery === null} loading={saveMastery.isPending}>
            Save as new version
          </Button>
        </div>
      )}
    </AdminPage>
  )
}

function RuleRow({ rule, onSave }: { rule: XPRule; onSave: (r: XPRule) => void }) {
  const [r, setR] = useState(rule)
  const changed = JSON.stringify(r) !== JSON.stringify(rule)
  return (
    <tr>
      <td className="px-3 py-1">
        <span className="font-mono text-xs">{r.code}</span>
        <span className="block text-xs text-ink-muted">{r.description}</span>
      </td>
      <td className="px-3 py-1">
        <input aria-label={`${r.code} XP`} type="number" min={0} max={500} className="w-20 rounded ring-1 ring-line-strong" value={r.baseXp} onChange={(e) => setR({ ...r, baseXp: Number(e.target.value) })} />
      </td>
      <td className="px-3 py-1">
        <input
          aria-label={`${r.code} daily cap`}
          type="number"
          min={1}
          className="w-20 rounded ring-1 ring-line-strong"
          value={r.dailyCap ?? ''}
          placeholder="none"
          onChange={(e) => setR({ ...r, dailyCap: e.target.value ? Number(e.target.value) : null })}
        />
      </td>
      <td className="px-3 py-1">
        <input aria-label={`${r.code} on`} type="checkbox" checked={r.active} onChange={(e) => setR({ ...r, active: e.target.checked })} />
      </td>
      <td className="px-3 py-1">
        {changed && (
          <Button size="sm" onClick={() => onSave(r)}>
            Save
          </Button>
        )}
      </td>
    </tr>
  )
}

// ---------- Syllabus (Days 47, 79, 80) ----------

type Syllabus = { id: string; versionLabel: string; sourceUrl: string; verifiedAt: string | null; isCurrent: boolean; subjects: number }

export function CatalogPage() {
  const qc = useQueryClient()
  const map = useSubjectMap(DEFAULT_SUBJECT)
  const exams = useExams()
  const exam = exams.data?.items.find((e) => e.code === 'GATE_CE')
  const syllabi = useApi<{ items: Syllabus[] }>(exam ? `/admin/syllabi?examId=${exam.id}` : null)
  const done = () => {
    void qc.invalidateQueries()
  }
  const addChapter = useMutation({
    mutationFn: (v: { slug: string; name: string }) => apiSend('POST', `/admin/subjects/${map.data!.id}/chapters`, { ...v, sortOrder: (map.data?.chapters.length ?? 0) + 1 }),
    onSuccess: done,
  })
  const addTopic = useMutation({
    mutationFn: (v: { chapter: string; slug: string; name: string }) => apiSend('POST', `/admin/chapters/${v.chapter}/topics`, { slug: v.slug, name: v.name }),
    onSuccess: done,
  })
  const verify = useMutation({
    mutationFn: (v: { id: string; url: string }) => apiSend('POST', `/admin/syllabi/${v.id}/verify`, { sourceUrl: v.url }),
    onSuccess: done,
  })
  const clone = useMutation({
    mutationFn: (v: { slug: string; name: string }) => apiSend<{ chaptersCopied: number }>('POST', '/admin/subjects', { ...v, cloneFrom: map.data!.id }),
  })
  const [ch, setCh] = useState({ slug: '', name: '' })
  const [tp, setTp] = useState({ chapter: '', slug: '', name: '' })
  const [url, setUrl] = useState('')
  const [tpl, setTpl] = useState({ slug: '', name: '' })
  return (
    <AdminPage
      title="Exams & syllabus"
      description="Add chapters and topics, record the official syllabus check (D-07), and start a new subject from this structure."
    >
      <Card>
        <CardHeader title="Syllabus versions" description="A version becomes current only after someone checks it against the official document." />
        <CardBody className="space-y-3">
          {syllabi.data?.items.map((s) => (
            <div key={s.id} className="flex flex-wrap items-center gap-2">
              <span className="font-semibold">{s.versionLabel}</span>
              {s.isCurrent && <Badge tone="brand">Current</Badge>}
              {s.verifiedAt ? <Badge tone="success">Checked {new Date(s.verifiedAt).toLocaleDateString()}</Badge> : <Badge tone="warning">Not checked</Badge>}
              {!s.verifiedAt && (
                <form
                  className="flex flex-wrap items-end gap-2"
                  onSubmit={(e) => {
                    e.preventDefault()
                    verify.mutate({ id: s.id, url })
                  }}
                >
                  <TextField label="Official syllabus link (https)" value={url} onChange={(e) => setUrl(e.target.value)} />
                  <Button type="submit" size="sm" loading={verify.isPending}>
                    Mark as checked
                  </Button>
                </form>
              )}
            </div>
          ))}
          {verify.error && <Alert tone="danger">{errorText(verify.error)}</Alert>}
        </CardBody>
      </Card>

      <div className="mt-6 grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader title={map.data?.name ?? 'Subject'} />
          <CardBody>
            <ol className="space-y-3 text-sm">
              {map.data?.chapters.map((c) => (
                <li key={c.id}>
                  <span className="font-semibold">{c.name}</span>
                  <ul className="mt-1 list-disc pl-5 text-ink-muted">
                    {c.topics.map((t) => (
                      <li key={t.id}>{t.name}</li>
                    ))}
                  </ul>
                </li>
              ))}
            </ol>
          </CardBody>
        </Card>
        <div className="space-y-4">
          <Card>
            <CardHeader title="Add a chapter" />
            <CardBody>
              <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); addChapter.mutate(ch) }}>
                <TextField label="Name" value={ch.name} onChange={(e) => setCh({ ...ch, name: e.target.value })} />
                <TextField label="Slug" hint="lowercase-with-dashes" value={ch.slug} onChange={(e) => setCh({ ...ch, slug: e.target.value })} />
                {addChapter.error && <Alert tone="danger">{errorText(addChapter.error)}</Alert>}
                <Button type="submit" size="sm" loading={addChapter.isPending}>
                  Add chapter
                </Button>
              </form>
            </CardBody>
          </Card>
          <Card>
            <CardHeader title="Add a topic" />
            <CardBody>
              <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); addTopic.mutate(tp) }}>
                <Select label="Chapter" value={tp.chapter} onChange={(e) => setTp({ ...tp, chapter: e.target.value })}>
                  <option value="">Choose…</option>
                  {map.data?.chapters.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </Select>
                <TextField label="Name" value={tp.name} onChange={(e) => setTp({ ...tp, name: e.target.value })} />
                <TextField label="Slug" value={tp.slug} onChange={(e) => setTp({ ...tp, slug: e.target.value })} />
                {addTopic.error && <Alert tone="danger">{errorText(addTopic.error)}</Alert>}
                <Button type="submit" size="sm" loading={addTopic.isPending}>
                  Add topic
                </Button>
              </form>
            </CardBody>
          </Card>
          <Card>
            <CardHeader title="New subject from this template" description="Copies chapters and topics only, never content (Day 80)." />
            <CardBody>
              <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); clone.mutate(tpl) }}>
                <TextField label="Name" value={tpl.name} onChange={(e) => setTpl({ ...tpl, name: e.target.value })} />
                <TextField label="Slug" value={tpl.slug} onChange={(e) => setTpl({ ...tpl, slug: e.target.value })} />
                {clone.error && <Alert tone="danger">{errorText(clone.error)}</Alert>}
                {clone.data && <Alert tone="success">Created with {clone.data.chaptersCopied} chapters. Rename them to match the new subject.</Alert>}
                <Button type="submit" size="sm" variant="secondary" loading={clone.isPending}>
                  Create subject
                </Button>
              </form>
            </CardBody>
          </Card>
        </div>
      </div>
    </AdminPage>
  )
}

// ---------- CSV import (Day 49) ----------

type ImportResult = { rows: number; valid: number; created: number; saved: boolean; dryRun: boolean; errors: { row: number; field: string; message: string }[] }

export function ImportPage() {
  const [csv, setCsv] = useState('')
  const run = useMutation({
    mutationFn: (dry: boolean) =>
      request<ImportResult>(`/admin/import/questions?dryRun=${dry}`, { method: 'POST', body: csv, headers: { 'Content-Type': 'text/csv' } }),
  })
  const template =
    'topic,type,difficulty,learning_level,stem_md,option_a,option_b,option_c,option_d,correct,numeric_min,numeric_max,units,explanation_md\n'
  return (
    <AdminPage title="Import questions (CSV)" description="Imported questions are drafts. They still need expert review before students see them. Nothing is saved unless every row is valid.">
      <div className="space-y-3">
        <p className="text-sm">
          Columns: <code className="text-xs">{template.trim()}</code>. <em>topic</em> is a topic id or slug; <em>correct</em> is a letter like A or A;C; numeric questions use numeric_min and numeric_max.
        </p>
        <label className="inline-flex min-h-11 items-center gap-2">
          <span className="text-sm font-medium">Choose a .csv file</span>
          <input
            type="file"
            accept=".csv,text/csv"
            onChange={async (e) => {
              const file = e.target.files?.[0]
              if (file) setCsv(await file.text())
            }}
          />
        </label>
        <TextArea label="…or paste CSV here" rows={10} value={csv} onChange={(e) => setCsv(e.target.value)} placeholder={template} />
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => run.mutate(true)} loading={run.isPending && run.variables === true} disabled={!csv.trim()}>
            Check file
          </Button>
          <Button onClick={() => run.mutate(false)} loading={run.isPending && run.variables === false} disabled={!csv.trim() || !run.data || run.data.errors.length > 0}>
            Import as drafts
          </Button>
        </div>
        {run.error && <Alert tone="danger">{errorText(run.error)}</Alert>}
        {run.data && (
          <Alert tone={run.data.errors.length ? 'warning' : 'success'} title={run.data.saved ? `Imported ${run.data.created} drafts` : `${run.data.valid} of ${run.data.rows} rows are valid`}>
            {run.data.errors.length > 0 && (
              <ul className="mt-2 list-disc pl-5">
                {run.data.errors.map((e, i) => (
                  <li key={i}>
                    Row {e.row}, {e.field}: {e.message}
                  </li>
                ))}
              </ul>
            )}
          </Alert>
        )}
      </div>
    </AdminPage>
  )
}
