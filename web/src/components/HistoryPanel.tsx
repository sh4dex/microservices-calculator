import { useEffect, useState } from 'react'
import { fetchHistory, type HistoryOutcome } from '../api/history'
import { formatResult } from '../calculator/format'
import { fromExpression } from '../calculator/serialize'

/** The session's earlier calculations, read when the panel opens. */
export function HistoryPanel({ onChoose }: { onChoose: (result: string) => void }) {
  const [outcome, setOutcome] = useState<HistoryOutcome>()

  useEffect(() => {
    let open = true
    void fetchHistory().then((answer) => {
      if (open) setOutcome(answer)
    })
    return () => {
      open = false
    }
  }, [])

  const message = () => {
    if (!outcome) return 'Loading…'
    if ('error' in outcome) return outcome.error
    return outcome.entries.length === 0 ? 'No history yet' : ''
  }

  return (
    <section className="history" aria-label="History" data-native-keys>
      <p role="status">{message()}</p>
      {outcome && 'entries' in outcome && (
        <ul>
          {outcome.entries.map((entry) => (
            <li key={entry.id}>
              <button type="button" className="history-entry" onClick={() => onChoose(entry.result)}>
                <span className="history-expression">{fromExpression(entry.expression)}</span>
                <span>{formatResult(entry.result)}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
