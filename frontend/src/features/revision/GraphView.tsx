import type { Graph } from '@/lib/api/types'

const W = 320
const H = 220
const PAD = { l: 44, r: 12, t: 12, b: 40 }
const colours = ['#2563eb', '#dc2626', '#16a34a', '#9333ea']

/**
 * Draws a revision-card graph from data points written by the author (no
 * curve is invented by the app). Log scale on x when asked, as used for
 * e-log p or particle-size curves.
 */
export function GraphView({ graph, title }: { graph: Graph; title: string }) {
  const tx = (x: number) => (graph.logX ? Math.log10(Math.max(x, 1e-9)) : x)
  const pts = graph.series.flatMap((s) => s.points)
  if (pts.length === 0) return null
  const xs = pts.map((p) => tx(p[0]))
  const ys = pts.map((p) => p[1])
  const [x0, x1] = [Math.min(...xs), Math.max(...xs)]
  const [y0, y1] = [Math.min(...ys), Math.max(...ys)]
  const sx = (x: number) => PAD.l + ((tx(x) - x0) / (x1 - x0 || 1)) * (W - PAD.l - PAD.r)
  const sy = (y: number) => H - PAD.b - ((y - y0) / (y1 - y0 || 1)) * (H - PAD.t - PAD.b)
  const fmt = (v: number) => (Math.abs(v) >= 1000 || (Math.abs(v) < 0.01 && v !== 0) ? v.toExponential(1) : String(Math.round(v * 100) / 100))
  const xTicks = graph.logX ? [x0, (x0 + x1) / 2, x1].map((v) => 10 ** v) : [x0, (x0 + x1) / 2, x1]
  const yTicks = [y0, (y0 + y1) / 2, y1]

  return (
    <figure className="w-full max-w-md">
      <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={`Graph: ${title}. ${graph.yLabel} against ${graph.xLabel}.`} className="w-full">
        <line x1={PAD.l} y1={H - PAD.b} x2={W - PAD.r} y2={H - PAD.b} stroke="currentColor" strokeOpacity={0.5} />
        <line x1={PAD.l} y1={PAD.t} x2={PAD.l} y2={H - PAD.b} stroke="currentColor" strokeOpacity={0.5} />
        {xTicks.map((v, i) => (
          <text key={`x${i}`} x={sx(v)} y={H - PAD.b + 14} fontSize="10" textAnchor="middle" fill="currentColor">
            {fmt(v)}
          </text>
        ))}
        {yTicks.map((v, i) => (
          <text key={`y${i}`} x={PAD.l - 4} y={sy(v) + 3} fontSize="10" textAnchor="end" fill="currentColor">
            {fmt(v)}
          </text>
        ))}
        <text x={(W + PAD.l) / 2} y={H - 6} fontSize="11" textAnchor="middle" fill="currentColor">
          {graph.xLabel}
          {graph.logX ? ' (log scale)' : ''}
        </text>
        <text x={12} y={(H - PAD.b) / 2} fontSize="11" textAnchor="middle" fill="currentColor" transform={`rotate(-90 12 ${(H - PAD.b) / 2})`}>
          {graph.yLabel}
        </text>
        {graph.series.map((s, i) => (
          <polyline
            key={s.name}
            fill="none"
            stroke={colours[i % colours.length]}
            strokeWidth={2.5}
            strokeDasharray={i % 2 ? '6 4' : undefined}
            points={s.points.map((p) => `${sx(p[0])},${sy(p[1])}`).join(' ')}
          />
        ))}
      </svg>
      {graph.series.length > 1 && (
        <figcaption className="mt-1 flex flex-wrap gap-3 text-xs">
          {graph.series.map((s, i) => (
            <span key={s.name} className="inline-flex items-center gap-1">
              <span aria-hidden="true" className="inline-block h-0.5 w-5" style={{ background: colours[i % colours.length] }} />
              {s.name}
              {i % 2 ? ' (dashed)' : ''}
            </span>
          ))}
        </figcaption>
      )}
    </figure>
  )
}
