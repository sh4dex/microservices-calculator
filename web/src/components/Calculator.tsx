import { useReducer } from 'react'
import { initialState, openCount, reducer } from '../calculator/reducer'
import { useKeyboard } from '../hooks/useKeyboard'
import { Display } from './Display'
import { Keypad } from './Keypad'
import './Calculator.css'

export function Calculator() {
  const [state, press] = useReducer(reducer, initialState)
  useKeyboard(press)
  const open = openCount(state.entry)

  return (
    <section className="calculator" aria-label="Calculator">
      <Display
        value={state.entry || '0'}
        pending={')'.repeat(open)}
        error={state.invalid ? 'Invalid format' : ''}
      />
      <Keypad onKey={press} open={open} />
    </section>
  )
}
