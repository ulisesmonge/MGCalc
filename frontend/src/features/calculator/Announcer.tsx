import type { Outcome } from './useCalculator'

/**
 * Shows the outcome and announces it to screen readers. Both live regions stay
 * mounted because readers only announce changes inside a region they know.
 */
export function Announcer({ outcome }: { outcome: Outcome | null }) {
  return (
    <section className="outcome" aria-labelledby="result-heading">
      <h2 id="result-heading">Result</h2>
      <div role="status">
        {outcome?.kind === 'result' && (
          <p className="result">
            <span aria-hidden="true">{outcome.visual}</span>
            <span className="visually-hidden">{outcome.spoken}</span>
          </p>
        )}
      </div>
      <div role="alert">
        {outcome?.kind === 'error' && <p className="general-error">{outcome.message}</p>}
      </div>
    </section>
  )
}
