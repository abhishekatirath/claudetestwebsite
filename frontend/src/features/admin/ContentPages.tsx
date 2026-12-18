import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, Upload } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { Markdown } from '@/components/content/Markdown'
import { Alert, Button, buttonClasses, Card, CardBody, EmptyState, Skeleton, TextField } from '@/components/ui'
import { useAuth } from '@/features/auth/authContext'
import { ApiError, apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'
import { AdminPage, Select, StatusBadge, Table, TextArea, TopicPicker } from './shared'
import { plain, useApi } from './useApi'

type Kind = 'questions' | 'lessons' | 'cards' | 'interview'
const kinds: { kind: Kind; label: string; api: string }[] = [
  { kind: 'questions', label: 'Questions', api: '/author/questions' },
  { kind: 'lessons', label: 'Lessons', api: '/author/lessons' },
  { kind: 'cards', label: 'Revision cards', api: '/author/cards' },
  { kind: 'interview', label: 'Interview', api: '/author/interview' },
]
const apiOf = (k: string) => kinds.find((x) => x.kind === k)?.api ?? '/author/questions'

type Row = { id: string; reviewStatus: string; version: number; stemMd?: string; title?: string; questionMd?: string; type?: string; kind?: string }

/** Days 48-49: every piece of content, by type and status. */
export function ContentListPage() {
  const { kind = 'questions' } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const [status, setStatus] = useState('')
  const list = useApi<{ items: Row[] }>(`${apiOf(kind)}${status ? `?status=${status}` : ''}`)
  const canWrite = user?.roles.some((r) => r === 'author' || r === 'admin')
  return (
    <AdminPage
      title="Content"
      description="Write drafts, send them for review, and fix what the reviewer sends back. Only published items reach students."
      actions={
        canWrite && (
          <div className="flex flex-wrap gap-2">
            {kind === 'questions' && user?.roles.includes('admin') && (
              <Link to="/admin/import" className={buttonClasses('secondary', 'sm')}>
                <Upload className="h-4 w-4" aria-hidden="true" /> Import CSV
              </Link>
            )}
            <Link to={`/admin/content/${kind}/new`} className={buttonClasses('primary', 'sm')}>
              <Plus className="h-4 w-4" aria-hidden="true" /> New
            </Link>
          </div>
        )
      }
    >
      <div className="flex flex-wrap items-end gap-3">
        <div role="tablist" aria-label="Content type" className="flex flex-wrap gap-2">
          {kinds.map((k) => (
            <Button key={k.kind} role="tab" aria-selected={kind === k.kind} size="sm" variant={kind === k.kind ? 'primary' : 'secondary'} onClick={() => navigate(`/admin/content/${k.kind}`)}>
              {k.label}
            </Button>
          ))}
        </div>
        <Select label="Status" value={status} onChange={(e) => setStatus(e.target.value)} className="w-52">
          <option value="">All</option>
          <option value="draft">Draft</option>
          <option value="in_review">Waiting for review</option>
          <option value="changes_requested">Changes requested</option>
          <option value="approved">Approved</option>
          <option value="published">Published</option>
        </Select>
      </div>
      <div className="mt-4">
        {list.isPending ? (
          <Skeleton className="h-40" />
        ) : list.error ? (
          <Alert tone="danger">{errorText(list.error)}</Alert>
        ) : list.data.items.length === 0 ? (
          <EmptyState title="Nothing yet">Create the first one with New.</EmptyState>
        ) : (
          <Table head={['Item', 'Status', 'Version']}>
            {list.data.items.map((r) => (
              <tr key={r.id}>
                <td className="px-3 py-2">
                  <Link to={`/admin/content/${kind}/${r.id}`} className="font-medium text-brand-700 underline">
                    {plain(r.title ?? r.stemMd ?? r.questionMd ?? '', 90) || '(untitled)'}
                  </Link>
                  {(r.type || r.kind) && <span className="ml-2 text-xs text-ink-muted">{r.type ?? r.kind}</span>}
                </td>
                <td className="px-3 py-2">
                  <StatusBadge status={r.reviewStatus} />
                </td>
                <td className="px-3 py-2">v{r.version}</td>
              </tr>
            ))}
          </Table>
        )}
      </div>
    </AdminPage>
  )
}

/** Days 48-50: one editor for each kind of content, with a live preview. */
export function ContentEditPage() {
  const { kind = 'questions', id } = useParams()
  const isNew = !id || id === 'new'
  const item = useApi<Record<string, unknown>>(isNew ? null : `${apiOf(kind)}/${id}`)
  if (!isNew && item.isPending) {
    return (
      <AdminPage title="Loading…">
        <Skeleton className="h-64" />
      </AdminPage>
    )
  }
  if (!isNew && item.error) {
    return (
      <AdminPage title="Not found">
        <Alert tone="danger">{errorText(item.error)}</Alert>
      </AdminPage>
    )
  }
  return <Editor key={`${kind}-${id}`} kind={kind as Kind} id={isNew ? null : id!} initial={item.data ?? null} />
}

type Form = Record<string, string>

function toForm(kind: Kind, d: Record<string, unknown> | null): Form {
  const s = (k: string, def = '') => (d && d[k] != null ? String(d[k]) : def)
  if (kind === 'questions') {
    const opts = (d?.options as { bodyMd: string; isCorrect: boolean }[]) ?? []
    const num = d?.numericAnswer as { min: number; max: number } | null
    return {
      type: s('type', 'mcq_single'), stemMd: s('stemMd'), explanationMd: s('explanationMd'),
      topicId: ((d?.topicIds as string[]) ?? [])[0] ?? '', difficulty: s('difficulty', '2'), learningLevel: s('learningLevel', 'gate'),
      units: s('units'), min: num ? String(num.min) : '', max: num ? String(num.max) : '',
      ...Object.fromEntries([0, 1, 2, 3].flatMap((i) => [[`o${i}`, opts[i]?.bodyMd ?? ''], [`c${i}`, opts[i]?.isCorrect ? '1' : '']])),
    }
  }
  if (kind === 'lessons') {
    return { topicId: s('topicId'), slug: s('slug'), title: s('title'), bodyMd: s('bodyMd'), learningLevel: s('learningLevel', 'gate'),
      difficulty: s('difficulty', '2'), estMinutes: s('estMinutes', '10'), minReadSeconds: s('minReadSeconds', '60'), learningObjective: s('learningObjective') }
  }
  if (kind === 'cards') {
    return { topicId: s('topicId'), kind: s('kind', 'formula'), title: s('title'), frontMd: s('frontMd'), backMd: s('backMd'),
      graph: d?.graph ? JSON.stringify(d.graph, null, 2) : '' }
  }
  return { topicId: s('topicId'), role: s('role', 'general'), difficulty: s('difficulty', '2'), questionMd: s('questionMd'),
    modelAnswerMd: s('modelAnswerMd'), keyPoints: ((d?.keyPoints as string[]) ?? []).join('\n') }
}

function toBody(kind: Kind, f: Form): unknown {
  if (kind === 'questions') {
    const body: Record<string, unknown> = {
      type: f.type, stemMd: f.stemMd, explanationMd: f.explanationMd, topicIds: f.topicId ? [f.topicId] : [],
      difficulty: Number(f.difficulty), learningLevel: f.learningLevel, units: f.units || null,
    }
    if (f.type === 'numeric') body.numericAnswer = { min: Number(f.min), max: Number(f.max), units: f.units || null }
    else body.options = [0, 1, 2, 3].filter((i) => f[`o${i}`]?.trim()).map((i) => ({ bodyMd: f[`o${i}`], isCorrect: f[`c${i}`] === '1' }))
    return body
  }
  if (kind === 'lessons') {
    return { topicId: f.topicId, slug: f.slug, title: f.title, bodyMd: f.bodyMd, learningLevel: f.learningLevel, difficulty: Number(f.difficulty),
      estMinutes: Number(f.estMinutes), minReadSeconds: Number(f.minReadSeconds), learningObjective: f.learningObjective }
  }
  if (kind === 'cards') {
    let graph: unknown = null
    if ((f.graph ?? '').trim()) {
      try {
        graph = JSON.parse(f.graph ?? '')
      } catch {
        graph = '__invalid__'
      }
    }
    return { topicId: f.topicId, kind: f.kind, title: f.title, frontMd: f.frontMd, backMd: f.backMd, graph }
  }
  return { topicId: f.topicId || null, role: f.role, difficulty: Number(f.difficulty), questionMd: f.questionMd, modelAnswerMd: f.modelAnswerMd,
    keyPoints: (f.keyPoints ?? '').split('\n').map((x) => x.trim()).filter(Boolean) }
}

function Editor({ kind, id, initial }: { kind: Kind; id: string | null; initial: Record<string, unknown> | null }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const [f, setF] = useState<Form>(() => toForm(kind, initial))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const status = (initial?.reviewStatus as string) ?? 'draft'
  const editable = status === 'draft' || status === 'changes_requested'
  const set = (k: string) => (e: { target: { value: string } }) => setF((x) => ({ ...x, [k]: e.target.value }))
  const save = useMutation({
    mutationFn: () => {
      const body = toBody(kind, f)
      if (kind === 'cards' && (body as { graph: unknown }).graph === '__invalid__') {
        throw new ApiError(422, 'validation_failed', 'Check the graph.', { error: { fields: { graph: 'This is not valid JSON.' } } })
      }
      return id ? apiSend<{ id: string }>('PUT', `${apiOf(kind)}/${id}`, body) : apiSend<{ id: string }>('POST', apiOf(kind), body)
    },
    onSuccess: (r) => {
      setErrors({})
      void qc.invalidateQueries({ queryKey: ['admin'] })
      if (!id) navigate(`/admin/content/${kind}/${r.id}`, { replace: true })
    },
    onError: (e) => setErrors(e instanceof ApiError ? e.fields : {}),
  })
  const submit = useMutation({
    mutationFn: () => apiSend('POST', `${apiOf(kind)}/${id}/submit`),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['admin'] })
      navigate(`/admin/content/${kind}`)
    },
    onError: (e) => setErrors(e instanceof ApiError ? e.fields : {}),
  })
  const onSave = (e: FormEvent) => {
    e.preventDefault()
    save.mutate()
  }
  const label = kinds.find((k) => k.kind === kind)?.label ?? 'Content'
  const preview = kind === 'questions' ? f.stemMd : kind === 'lessons' ? f.bodyMd : kind === 'cards' ? `${f.frontMd}\n\n---\n\n${f.backMd}` : `${f.questionMd}\n\n---\n\n${f.modelAnswerMd}`

  return (
    <AdminPage
      title={`${id ? 'Edit' : 'New'} ${label.toLowerCase().replace(/s$/, '')}`}
      description={<>Status: <StatusBadge status={status} />. Write formulas between $ signs, e.g. $\sigma' = \sigma - u$.</>}
      actions={<Link to={`/admin/content/${kind}`} className="text-sm text-brand-700 underline">Back to the list</Link>}
    >
      {!editable && <Alert tone="info">This item is {status.replace('_', ' ')} and cannot be edited now.</Alert>}
      <form onSubmit={onSave} className="mt-4 grid gap-4 lg:grid-cols-2">
        <fieldset disabled={!editable} className="space-y-4">
          {kind !== 'interview' ? (
            <TopicPicker value={f.topicId} onChange={(v) => setF((x) => ({ ...x, topicId: v }))} error={errors.topicIds ?? errors.topicId} />
          ) : (
            <TopicPicker allowNone value={f.topicId} onChange={(v) => setF((x) => ({ ...x, topicId: v }))} error={errors.topicId} />
          )}
          {kind === 'questions' && <QuestionFields f={f} set={set} setF={setF} errors={errors} />}
          {kind === 'lessons' && (
            <>
              <TextField label="Title" value={f.title} onChange={set('title')} error={errors.title} />
              <TextField label="Web address name (slug)" value={f.slug} onChange={set('slug')} error={errors.slug} hint="lowercase-with-dashes" />
              <TextArea label="Lesson text (Markdown)" rows={14} value={f.bodyMd} onChange={set('bodyMd')} error={errors.bodyMd} />
              <TextField label="Learning objective" value={f.learningObjective} onChange={set('learningObjective')} error={errors.learningObjective} />
              <div className="grid grid-cols-3 gap-3">
                <TextField label="Difficulty 1-5" type="number" min={1} max={5} value={f.difficulty} onChange={set('difficulty')} error={errors.difficulty} />
                <TextField label="Minutes" type="number" min={1} value={f.estMinutes} onChange={set('estMinutes')} error={errors.estMinutes} />
                <TextField label="Min. reading (s)" type="number" min={0} value={f.minReadSeconds} onChange={set('minReadSeconds')} error={errors.minReadSeconds} />
              </div>
              <Level f={f} set={set} />
            </>
          )}
          {kind === 'cards' && (
            <>
              <Select label="Card type" value={f.kind} onChange={set('kind')} error={errors.kind}>
                <option value="formula">Formula</option>
                <option value="graph">Graph</option>
                <option value="concept">Concept</option>
                <option value="definition">Definition</option>
              </Select>
              <TextField label="Title" value={f.title} onChange={set('title')} error={errors.title} />
              <TextArea label="Front (the prompt)" rows={4} value={f.frontMd} onChange={set('frontMd')} error={errors.frontMd} />
              <TextArea label="Back (the answer)" rows={6} value={f.backMd} onChange={set('backMd')} error={errors.backMd} />
              <TextArea
                label="Graph data (JSON, graph cards only)"
                rows={6}
                value={f.graph}
                onChange={set('graph')}
                error={errors.graph}
                hint='{"xLabel":"x","yLabel":"y","logX":false,"series":[{"name":"curve","points":[[0,0],[1,2]]}]} using values from a checked source.'
              />
            </>
          )}
          {kind === 'interview' && (
            <>
              <Select label="Interview type" value={f.role} onChange={set('role')} error={errors.role}>
                <option value="general">General</option>
                <option value="psu">PSU interview</option>
                <option value="site_engineer">Site engineer</option>
                <option value="design_engineer">Design engineer</option>
                <option value="higher_studies">M.Tech / higher studies</option>
              </Select>
              <TextArea label="Question" rows={3} value={f.questionMd} onChange={set('questionMd')} error={errors.questionMd} />
              <TextArea label="Model answer" rows={8} value={f.modelAnswerMd} onChange={set('modelAnswerMd')} error={errors.modelAnswerMd} />
              <TextArea label="Key points (one per line)" rows={4} value={f.keyPoints} onChange={set('keyPoints')} error={errors.keyPoints} />
              <TextField label="Difficulty 1-5" type="number" min={1} max={5} value={f.difficulty} onChange={set('difficulty')} error={errors.difficulty} />
            </>
          )}
          {(save.error || submit.error) && Object.keys(errors).length === 0 && <Alert tone="danger">{errorText(save.error ?? submit.error)}</Alert>}
          {save.isSuccess && <Alert tone="success">Saved.</Alert>}
          <div className="flex flex-wrap gap-2">
            <Button type="submit" loading={save.isPending}>
              Save draft
            </Button>
            {id && (
              <Button variant="reward" onClick={() => submit.mutate()} loading={submit.isPending}>
                Send for review
              </Button>
            )}
          </div>
        </fieldset>
        <Card className="self-start">
          <CardBody>
            <h2 className="text-sm font-semibold text-ink-muted">Preview</h2>
            <Markdown className="mt-2">{preview || '_Nothing written yet._'}</Markdown>
          </CardBody>
        </Card>
      </form>
    </AdminPage>
  )
}

function Level({ f, set }: { f: Form; set: (k: string) => (e: { target: { value: string } }) => void }) {
  return (
    <Select label="Level" value={f.learningLevel} onChange={set('learningLevel')}>
      <option value="gate">GATE</option>
      <option value="btech">B.Tech</option>
      <option value="mtech">M.Tech</option>
      <option value="diploma">Diploma</option>
    </Select>
  )
}

function QuestionFields({ f, set, setF, errors }: { f: Form; set: (k: string) => (e: { target: { value: string } }) => void; setF: (fn: (x: Form) => Form) => void; errors: Record<string, string> }) {
  return (
    <>
      <Select label="Question type" value={f.type} onChange={set('type')} error={errors.type}>
        <option value="mcq_single">Single correct (MCQ)</option>
        <option value="mcq_multi">Multiple correct (MSQ)</option>
        <option value="numeric">Numerical answer (NAT)</option>
      </Select>
      <TextArea label="Question" rows={5} value={f.stemMd} onChange={set('stemMd')} error={errors.stemMd} />
      {f.type === 'numeric' ? (
        <div className="grid grid-cols-3 gap-3">
          <TextField label="Lowest accepted" type="number" step="any" value={f.min} onChange={set('min')} error={errors.numericAnswer ?? errors['numericAnswer.min']} />
          <TextField label="Highest accepted" type="number" step="any" value={f.max} onChange={set('max')} />
          <TextField label="Units" value={f.units} onChange={set('units')} />
        </div>
      ) : (
        <fieldset className="space-y-2">
          <legend className="text-sm font-medium">Options (tick the correct ones)</legend>
          {[0, 1, 2, 3].map((i) => (
            <div key={i} className="flex items-center gap-2">
              <input
                type="checkbox"
                className="h-5 w-5"
                aria-label={`Option ${'ABCD'[i]} is correct`}
                checked={f[`c${i}`] === '1'}
                onChange={(e) => setF((x) => ({ ...x, [`c${i}`]: e.target.checked ? '1' : '' }))}
              />
              <input
                aria-label={`Option ${'ABCD'[i]}`}
                className="min-h-11 flex-1 rounded-lg bg-surface px-3 ring-1 ring-line-strong ring-inset"
                value={f[`o${i}`]}
                onChange={set(`o${i}`)}
                placeholder={`Option ${'ABCD'[i]}`}
              />
            </div>
          ))}
          {errors.options && <p className="text-sm font-medium text-danger-700">{errors.options}</p>}
        </fieldset>
      )}
      <TextArea label="Explanation (shown after answering)" rows={5} value={f.explanationMd} onChange={set('explanationMd')} error={errors.explanationMd} />
      <div className="grid grid-cols-2 gap-3">
        <TextField label="Difficulty 1-5" type="number" min={1} max={5} value={f.difficulty} onChange={set('difficulty')} error={errors.difficulty} />
        <Level f={f} set={set} />
      </div>
    </>
  )
}
