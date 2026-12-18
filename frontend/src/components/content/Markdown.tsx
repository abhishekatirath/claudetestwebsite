import 'katex/dist/katex.min.css'
import ReactMarkdown from 'react-markdown'
import rehypeKatex from 'rehype-katex'
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import { cn } from '@/lib/cn'

/**
 * Renders lesson, question and explanation text: Markdown with tables and
 * formulas ($inline$ and $$block$$ via KaTeX). Raw HTML is never rendered,
 * so content cannot inject scripts.
 */
export function Markdown({ children, className }: { children: string; className?: string }) {
  return (
    <div className={cn('prose-eq', className)}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm, remarkMath]}
        rehypePlugins={[[rehypeKatex, { throwOnError: false, strict: 'ignore', trust: false }]]}
        components={{
          a: ({ href, children: c }) => (
            <a href={href} target="_blank" rel="noopener noreferrer" className="font-medium text-brand-700 underline">
              {c}
            </a>
          ),
          table: ({ children: c }) => (
            <div className="my-3 overflow-x-auto">
              <table className="min-w-full text-left text-sm">{c}</table>
            </div>
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  )
}
