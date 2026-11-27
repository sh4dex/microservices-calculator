import { useReducer } from 'react'
import { initialState, reducer } from '../calculator/reducer'
import { useKeyboard } from '../hooks/useKeyboard'
import { Display } from './Display'
import { Keypad } from './Keypad'
import './Calculator.css'

export function Calculator() {
  const [state, press] = useReducer(reducer, initialState)
  useKeyboard(press)

  return (
    <section className="calculator" aria-label="Calculator">
      <Display value={state.entry || '0'} />
      <Keypad onKey={press} />
    </section>
  )
}
