import type { CalcKey, Digit, Operator } from './keys'

export const MAX_DIGITS = 16
export const MAX_DEPTH = 32

export interface CalcState {
  /** The expression being typed, as shown. Empty until the first key. */
  entry: string
  /** Where a "(" and its sign came from one key press, so one delete removes both. */
  pairs: number[]
  /** "=" was pressed on an unfinished expression. */
  invalid: boolean
}

export const initialState: CalcState = { entry: '', pairs: [], invalid: false }

// A sign belongs to the number that follows: it opens the expression or a parenthesis.
const SIGN = /(?<=^|\()[+−]$/
const OPERATOR = /[+−×÷]$/
// What a ")" may follow, and what a "(" may not.
const OPERAND_END = /[0-9.)]$/
// Still waiting for a number. Missing ")" do not count: they are closed on "=".
const UNFINISHED = /[+−×÷(]$/

export const openCount = (entry: string) =>
  entry.split('(').length - entry.split(')').length

export function reducer(state: CalcState, key: CalcKey): CalcState {
  if (key === 'clear') return initialState
  if (key === '=') return { ...state, invalid: UNFINISHED.test(state.entry) }
  const entry = next(state, key)
  // A pair lasts as long as its "(" still carries a sign.
  const pairs = state.pairs.filter((at) => /^\([+−]/.test(entry.slice(at)))
  // "(−" appended to an operator is the only way one key adds two characters like this.
  if (key === '−' && entry === `${state.entry}(−`) pairs.push(state.entry.length)
  return { entry, pairs, invalid: false }
}

function next({ entry, pairs }: CalcState, key: Exclude<CalcKey, 'clear' | '='>) {
  switch (key) {
    case 'delete':
      return entry.slice(0, pairs.includes(entry.length - 2) ? -2 : -1)
    case '(':
      return canOpen(entry) ? `${entry}(` : entry
    case ')':
      if (openCount(entry) === 0 || !OPERAND_END.test(entry)) return entry
      return `${withoutTrailingPoint(entry)})`
    case '−':
      return minus(entry)
    case '+':
    case '×':
    case '÷':
      return operator(entry, key)
    default:
      return numberKey(entry, key)
  }
}

const canOpen = (entry: string) =>
  !OPERAND_END.test(entry) && openCount(entry) < MAX_DEPTH

function minus(entry: string) {
  if (SIGN.test(entry)) return entry.replace(SIGN, '−')
  if (entry === '' || entry.endsWith('(')) return `${entry}−`
  // A negative number after an operator gets its own parenthesis.
  if (OPERATOR.test(entry)) return openCount(entry) < MAX_DEPTH ? `${entry}(−` : entry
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
  // No implicit multiplication.
  if (entry.endsWith(')')) return entry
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
