import { useEffect, useReducer } from 'react'
import { calculate } from '../api/calculate'
import { formatResult } from '../calculator/format'
import { initialState, openCount, reducer } from '../calculator/reducer'
import { useKeyboard } from '../hooks/useKeyboard'
import { Display } from './Display'
import { Keypad } from './Keypad'
import './Calculator.css'

export function Calculator() {
  const [state, press] = useReducer(reducer, initialState)
  useKeyboard(press)
  const { entry, request, result, error } = state
  const open = openCount(entry)
  const missing = ')'.repeat(open)

  useEffect(() => {
    if (!request) return
    calculate(request.expression).then((outcome) => press({ request, ...outcome }))
  }, [request])

  return (
    <section className="calculator" aria-label="Calculator">
      {result === null ? (
        <Display value={entry || '0'} pending={missing} error={error} />
      ) : (
        <Display expression={entry + missing} value={formatResult(result)} />
      )}
      <Keypad onKey={press} open={result === null ? open : 0} />
    </section>
  )
}
