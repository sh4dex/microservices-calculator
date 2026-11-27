import type { CalcKey } from './keys'

export const MAX_DIGITS = 16

export interface CalcState {
  /** The number being typed, as shown. */
  entry: string
}

export const initialState: CalcState = { entry: '0' }

export function reducer(state: CalcState, key: CalcKey): CalcState {
  const { entry } = state
  if (key === '.') {
    return entry.includes('.') ? state : { entry: `${entry}.` }
  }
  if (entry === '0') return { entry: key }
  if (entry.replace('.', '').length >= MAX_DIGITS) return state
  return { entry: entry + key }
}
