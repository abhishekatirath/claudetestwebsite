import { Markdown } from '@/components/content/Markdown'
import privacy from './legal/privacy-policy-draft.md?raw'
import terms from './legal/terms-draft.md?raw'

function LegalPage({ text }: { text: string }) {
  // The first line of each file is its "# Title"; show it as the page heading.
  const [first = '', ...rest] = text.split('\n')
  return (
    <article className="mx-auto max-w-3xl px-4 py-10">
      <h1 className="mb-4 text-3xl font-bold">{first.replace(/^#\s*/, '')}</h1>
      <Markdown>{rest.join('\n')}</Markdown>
    </article>
  )
}

/** Day 86: privacy policy (draft until a lawyer has reviewed it). */
export function PrivacyPage() {
  return <LegalPage text={privacy} />
}

/** Day 86: terms of use (draft until a lawyer has reviewed it). */
export function TermsPage() {
  return <LegalPage text={terms} />
}
