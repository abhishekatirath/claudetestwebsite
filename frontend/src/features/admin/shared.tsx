import { useId, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes } from 'react'
import { DEFAULT_SUBJECT } from '@/app/navigation'
import { Badge, type BadgeTone } from '@/components/ui'
import { useSubjectMap } from '@/lib/api/hooks'

const statusTone: Record<string, BadgeTone> = {
  draft: 'neutral',
  in_review: 'warning',
  changes_requested: 'danger',
  approved: 'brand',
  published: 'success',
  unpublished: 'neutral',
}
const statusText: Record<string, string> = {
  draft: 'Draft',
  in_review: 'Waiting for review',
  changes_requested: 'Changes requested',
  approved: 'Approved',
  published: 'Published',
  unpublished: 'Withdrawn',
}

export function StatusBadge({ status }: { status: string }) {
  return <Badge tone={statusTone[status] ?? 'neutral'}>{statusText[status] ?? status}</Badge>
}

export function TextArea({ label, hint, error, className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement> & { label: string; hint?: string; error?: string }) {
  const id = useId()
  return (
    <div className={className}>
      <label htmlFor={id} className="block text-sm font-medium">
        {label}
      </label>
      <textarea
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={hint || error ? `${id}-h` : undefined}
        className={`mt-1 block w-full rounded-lg bg-surface p-3 font-mono text-sm ring-1 ring-inset ${error ? 'ring-danger-600' : 'ring-line-strong'}`}
        {...rest}
      />
      {(hint || error) && (
        <p id={`${id}-h`} className={`mt-1 text-sm ${error ? 'font-medium text-danger-700' : 'text-ink-muted'}`}>
          {error ?? hint}
        </p>
      )}
    </div>
  )
}

export function Select({ label, error, children, className, ...rest }: SelectHTMLAttributes<HTMLSelectElement> & { label: string; error?: string; children: ReactNode }) {
  const id = useId()
  return (
    <div className={className}>
      <label htmlFor={id} className="block text-sm font-medium">
        {label}
      </label>
      <select id={id} className="mt-1 block min-h-11 w-full rounded-lg bg-surface px-3 ring-1 ring-line-strong ring-inset" {...rest}>
        {children}
      </select>
      {error && <p className="mt-1 text-sm font-medium text-danger-700">{error}</p>}
    </div>
  )
}

/** Picks a topic from the subject's chapters. */
export function TopicPicker({ value = "", onChange, error, allowNone = false }: { value?: string; onChange: (id: string) => void; error?: string; allowNone?: boolean }) {
  const map = useSubjectMap(DEFAULT_SUBJECT)
  return (
    <Select label="Topic" value={value} onChange={(e) => onChange(e.target.value)} error={error}>
      <option value="">{allowNone ? 'No topic (general)' : 'Choose a topic…'}</option>
      {map.data?.chapters.map((c) => (
        <optgroup key={c.id} label={c.name}>
          {c.topics.map((t) => (
            <option key={t.id} value={t.id}>
              {t.name}
            </option>
          ))}
        </optgroup>
      ))}
    </Select>
  )
}

export function AdminPage({ title, description, actions, children }: { title: string; description?: ReactNode; actions?: ReactNode; children: ReactNode }) {
  return (
    <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold sm:text-3xl">{title}</h1>
          {description && <p className="mt-2 max-w-prose text-ink-muted">{description}</p>}
        </div>
        {actions}
      </div>
      <div className="mt-6">{children}</div>
    </div>
  )
}

export function Table({ head, children }: { head: string[]; children: ReactNode }) {
  return (
    <div className="overflow-x-auto rounded-xl ring-1 ring-line">
      <table className="w-full min-w-[36rem] text-left text-sm">
        <thead className="bg-surface-sunken">
          <tr>
            {head.map((h) => (
              <th key={h} scope="col" className="px-3 py-2 font-semibold">
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-line">{children}</tbody>
      </table>
    </div>
  )
}

