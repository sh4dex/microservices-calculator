import { useEffect, useState } from 'react'
import { clearHistory, fetchHistory, type HistoryOutcome } from '../api/history'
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

  const [failure, setFailure] = useState('')
  const entries = outcome && 'entries' in outcome ? outcome.entries : []

  const clear = async () => {
    const answer = await clearHistory()
    // On failure the list stays: nothing was removed.
    if ('error' in answer) setFailure(answer.error)
    else {
      setFailure('')
      setOutcome(answer)
    }
  }

  const message = () => {
    if (failure) return failure
    if (!outcome) return 'Loading…'
    if ('error' in outcome) return outcome.error
    return outcome.entries.length === 0 ? 'No history yet' : ''
  }

  return (
    <section className="history" aria-label="History" data-native-keys>
      <p role="status">{message()}</p>
      {entries.length > 0 && (
        <button type="button" className="history-clear" onClick={() => void clear()}>
          Clear history
        </button>
      )}
      {entries.length > 0 && (
        <ul>
          {entries.map((entry) => (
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
