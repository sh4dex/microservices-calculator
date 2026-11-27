import type { CalcKey, Digit, Operator } from './keys'

export const MAX_DIGITS = 16

export interface CalcState {
  /** The expression being typed, as shown. Empty until the first key. */
  entry: string
}

export const initialState: CalcState = { entry: '' }

// A sign belongs to the number that follows: it opens the expression or a parenthesis.
const SIGN = /(?<=^|\()[+−]$/
const OPERATOR = /[+−×÷]$/

export function reducer({ entry }: CalcState, key: CalcKey): CalcState {
  switch (key) {
    case 'clear':
      return initialState
    case 'delete':
      // "(−" came from one key press, so it goes as one.
      return { entry: entry.replace(/(\([+−]|.)$/, '') }
    case '−':
      return { entry: minus(entry) }
    case '+':
    case '×':
    case '÷':
      return { entry: operator(entry, key) }
    default:
      return { entry: numberKey(entry, key) }
  }
}

function minus(entry: string) {
  if (SIGN.test(entry)) return entry.replace(SIGN, '−')
  if (entry === '' || entry.endsWith('(')) return `${entry}−`
  // A negative number after an operator gets its own parenthesis.
  if (OPERATOR.test(entry)) return `${entry}(−`
  return `${withoutTrailingPoint(entry)}−`
}

function operator(entry: string, key: Exclude<Operator, '−'>) {
  // Only "+" can stand as a sign; "×" and "÷" just remove the one being typed.
  if (SIGN.test(entry)) return entry.replace(SIGN, key === '+' ? '+' : '')
  if (entry === '') return entry
  if (entry.endsWith('(')) return key === '+' ? `${entry}+` : entry
  if (OPERATOR.test(entry)) return entry.replace(OPERATOR, key)
  return withoutTrailingPoint(entry) + key
}

function numberKey(entry: string, key: Digit | '.') {
  const number = /[0-9.]*$/.exec(entry)![0]
  if (key === '.') {
    if (number.includes('.')) return entry
    return entry + (number === '' ? '0.' : '.')
  }
  if (number === '0') return entry.slice(0, -1) + key
  if (number.replace('.', '').length >= MAX_DIGITS) return entry
  return entry + key
}

const withoutTrailingPoint = (entry: string) => entry.replace(/\.$/, '')
