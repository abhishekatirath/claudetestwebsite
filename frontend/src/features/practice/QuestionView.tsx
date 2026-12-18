import { Check, X } from 'lucide-react'
import { useId } from 'react'
import { Markdown } from '@/components/content/Markdown'
import { Badge } from '@/components/ui'
import type { AnswerInput, Reveal, StudentQuestion } from '@/lib/api/types'
import { cn } from '@/lib/cn'

type Props = {
  question: StudentQuestion
  value: AnswerInput | null
  onChange: (v: AnswerInput | null) => void
  /** After answering: show the correct answer and lock the inputs. */
  reveal?: Reveal | null
  disabled?: boolean
  /** Shown above the stem, e.g. "Question 3 of 10". */
  heading?: string
}

const typeHint: Record<StudentQuestion['type'], string> = {
  mcq_single: 'Choose one answer',
  mcq_multi: 'Select all that apply (no partial marks)',
  numeric: 'Type a number',
}

/** Days 24-26: single-answer MCQ, multiple-answer MCQ and numerical questions. */
export function QuestionView({ question, value, onChange, reveal, disabled, heading }: Props) {
  const name = useId()
  const locked = disabled || Boolean(reveal)
  const chosen = new Set(value?.optionIds ?? [])
  const correct = new Set(reveal?.correctOptionIds ?? [])
  const multi = question.type === 'mcq_multi'

  const toggle = (id: string) => {
    if (multi) {
      const next = new Set(chosen)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      onChange(next.size ? { optionIds: question.options.filter((o) => next.has(o.id)).map((o) => o.id) } : null)
    } else {
      onChange({ optionIds: [id] })
    }
  }

  return (
    <fieldset className="min-w-0" disabled={locked}>
      <legend className="sr-only">{heading ?? 'Question'}</legend>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        {heading && <span className="font-semibold text-ink-muted">{heading}</span>}
        <Badge tone="neutral">{typeHint[question.type]}</Badge>
        {question.marksHint != null && <Badge tone="neutral">{question.marksHint} mark{question.marksHint === 1 ? '' : 's'}</Badge>}
        {!question.isOfficialPyq && <Badge tone="warning">Practice question, not an official GATE question</Badge>}
      </div>
      <Markdown className="mt-4 text-lg">{question.stemMd}</Markdown>

      {question.type === 'numeric' ? (
        <NumericInput
          name={name}
          units={question.units}
          value={value?.value}
          onChange={(v) => onChange(v === undefined ? null : { value: v })}
          reveal={reveal}
        />
      ) : (
        <ul className="mt-5 space-y-2">
          {question.options.map((o) => {
            const isChosen = chosen.has(o.id)
            const isRight = correct.has(o.id)
            const state = reveal ? (isRight ? 'right' : isChosen ? 'wrong' : 'idle') : isChosen ? 'chosen' : 'idle'
            return (
              <li key={o.id}>
                <label
                  className={cn(
                    'flex min-h-12 cursor-pointer items-start gap-3 rounded-lg p-3 ring-1 ring-inset transition-colors',
                    state === 'idle' && 'ring-line hover:bg-surface-sunken',
                    state === 'chosen' && 'bg-brand-50 ring-2 ring-brand-500',
                    state === 'right' && 'bg-success-50 ring-2 ring-success-600',
                    state === 'wrong' && 'bg-danger-50 ring-2 ring-danger-600',
                    locked && 'cursor-default',
                  )}
                >
                  <input
                    type={multi ? 'checkbox' : 'radio'}
                    name={name}
                    className="mt-1 h-5 w-5 shrink-0 accent-brand-600"
                    checked={isChosen}
                    onChange={() => toggle(o.id)}
                  />
                  <span className="w-6 shrink-0 font-semibold">{o.label}.</span>
                  <Markdown className="min-w-0 flex-1">{o.bodyMd}</Markdown>
                  {state === 'right' && (
                    <span className="inline-flex items-center gap-1 text-sm font-semibold text-success-700">
                      <Check className="h-4 w-4" aria-hidden="true" /> Correct answer
                    </span>
                  )}
                  {state === 'wrong' && (
                    <span className="inline-flex items-center gap-1 text-sm font-semibold text-danger-700">
                      <X className="h-4 w-4" aria-hidden="true" /> Your choice
                    </span>
                  )}
                </label>
              </li>
            )
          })}
        </ul>
      )}
    </fieldset>
  )
}

function NumericInput({
  name,
  units,
  value,
  onChange,
  reveal,
}: {
  name: string
  units: string | null
  value: number | undefined
  onChange: (v: number | undefined) => void
  reveal?: Reveal | null
}) {
  const id = `${name}-value`
  return (
    <div className="mt-5">
      <label htmlFor={id} className="block text-sm font-medium">
        Your answer{units ? ` (in ${units})` : ''}
      </label>
      <div className="mt-1 flex items-center gap-2">
        <input
          id={id}
          type="number"
          inputMode="decimal"
          step="any"
          className="h-12 w-full max-w-xs rounded-lg border-0 bg-surface px-3 text-lg ring-1 ring-inset ring-line-strong focus:ring-2 focus:ring-brand-600"
          value={value ?? ''}
          onChange={(e) => {
            const v = e.target.value
            onChange(v === '' || Number.isNaN(Number(v)) ? undefined : Number(v))
          }}
        />
        {units && <span className="text-ink-muted">{units}</span>}
      </div>
      {reveal?.numericMin != null && (
        <p className="mt-2 text-sm font-medium text-success-700">
          Accepted answer:{' '}
          {reveal.numericMin === reveal.numericMax ? reveal.numericMin : `${reveal.numericMin} to ${reveal.numericMax}`}
          {reveal.units ? ` ${reveal.units}` : ''}
        </p>
      )}
    </div>
  )
}
