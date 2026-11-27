import { useEffect, useReducer, useState } from 'react'
import { calculate } from '../api/calculate'
import { formatResult } from '../calculator/format'
import { initialState, openCount, reducer } from '../calculator/reducer'
import { useKeyboard } from '../hooks/useKeyboard'
import { Display } from './Display'
import { HistoryPanel } from './HistoryPanel'
import { Keypad } from './Keypad'
import './Calculator.css'

export function Calculator() {
  const [state, press] = useReducer(reducer, initialState)
  useKeyboard(press)
  const [history, setHistory] = useState(false)
  const { entry, request, result, error } = state
  const open = openCount(entry)
  const missing = ')'.repeat(open)

  useEffect(() => {
    if (!request) return
    calculate(request.expression).then((outcome) => press({ request, ...outcome }))
  }, [request])

  return (
    <section className="calculator" aria-label="Calculator">
      <button
        type="button"
        className="history-toggle"
        aria-expanded={history}
        data-native-keys
        onClick={() => setHistory(!history)}
      >
        History
      </button>
      {result === null ? (
        <Display value={entry || '0'} pending={missing} error={error} />
      ) : (
        <Display expression={entry + missing} value={formatResult(result)} />
      )}
      {history ? (
        <HistoryPanel
          onChoose={(chosen) => {
            press({ insert: chosen })
            setHistory(false)
          }}
        />
      ) : (
        <Keypad onKey={press} open={result === null ? open : 0} />
      )}
    </section>
  )
}
