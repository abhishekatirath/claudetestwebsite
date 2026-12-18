import { useMutation } from '@tanstack/react-query'
import { Flag } from 'lucide-react'
import { useId, useState } from 'react'
import { Alert, Button } from '@/components/ui'
import { apiSend } from '@/lib/api/client'
import { errorText } from '@/lib/api/errors'

const reasons = [
  ['wrong_answer', 'The answer looks wrong'],
  ['typo', 'Typo or spelling'],
  ['unclear', 'Question is unclear'],
  ['diagram', 'Problem with a figure or formula'],
  ['other', 'Something else'],
] as const

/** Day 65: students report a problem in a question; admins see it in Reported errors. */
export function ReportQuestion({ questionId }: { questionId: string }) {
  const id = useId()
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState<string>('wrong_answer')
  const [details, setDetails] = useState('')
  const send = useMutation({ mutationFn: () => apiSend('POST', `/questions/${questionId}/reports`, { reason, details }) })
  if (send.isSuccess) return <p className="text-sm text-success-700">Thanks. Our team will check this question.</p>
  if (!open) {
    return (
      <button onClick={() => setOpen(true)} className="inline-flex min-h-11 items-center gap-1 text-sm text-ink-muted underline">
        <Flag className="h-4 w-4" aria-hidden="true" /> Report a problem with this question
      </button>
    )
  }
  return (
    <div className="space-y-2 rounded-lg p-3 ring-1 ring-line ring-inset">
      <label htmlFor={`${id}-r`} className="block text-sm font-medium">
        What is wrong?
      </label>
      <select id={`${id}-r`} value={reason} onChange={(e) => setReason(e.target.value)} className="min-h-11 w-full rounded-lg bg-surface px-3 ring-1 ring-line-strong ring-inset">
        {reasons.map(([k, v]) => (
          <option key={k} value={k}>
            {v}
          </option>
        ))}
      </select>
      <label htmlFor={`${id}-d`} className="block text-sm font-medium">
        Details (optional)
      </label>
      <textarea id={`${id}-d`} rows={2} maxLength={2000} value={details} onChange={(e) => setDetails(e.target.value)} className="w-full rounded-lg bg-surface p-2 ring-1 ring-line-strong ring-inset" />
      {send.error && <Alert tone="danger">{errorText(send.error)}</Alert>}
      <div className="flex gap-2">
        <Button size="sm" onClick={() => send.mutate()} loading={send.isPending}>
          Send report
        </Button>
        <Button size="sm" variant="ghost" onClick={() => setOpen(false)}>
          Cancel
        </Button>
      </div>
    </div>
  )
}
