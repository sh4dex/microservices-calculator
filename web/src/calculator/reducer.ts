import type { Outcome } from '../api/calculate'
import type { CalcKey, Digit, Operator } from './keys'
import { toExpression } from './serialize'

export const MAX_DIGITS = 16
export const MAX_DEPTH = 32

export interface CalcState {
  /** The expression being typed, as shown. Empty until the first key. */
  entry: string
  /** Where a "(" and its sign came from one key press, so one delete removes both. */
  pairs: number[]
  /** What went wrong on "=", or empty. */
  error: string
  /** The calculation waiting for its reply. Compared by identity. */
  request: { expression: string } | null
  result: string | null
}

export const initialState: CalcState = {
  entry: '',
  pairs: [],
  error: '',
  request: null,
  result: null,
}

/** The reply to a request. */
export type Answer = Outcome & { request: NonNullable<CalcState['request']> }

// A sign belongs to the number that follows: it opens the expression or a parenthesis.
const SIGN = /(?<=^|\()[+−]$/
const OPERATOR = /[+−×÷^]$/
// What a ")" or an operator may follow, and what a "(" or "√" may not.
const OPERAND_END = /[0-9.)%]$/
// Still waiting for a number. Missing ")" do not count: they are closed on "=".
const UNFINISHED = /[+−×÷^√(]$/
// Nothing to compute: at most one number with signs and parentheses.
const LONE_NUMBER = /^[(+−]*[0-9.]*\)*$/

export const openCount = (entry: string) =>
  entry.split('(').length - entry.split(')').length

/** An earlier result chosen from the history, as the service wrote it. */
export type Insert = { insert: string }

export function reducer(state: CalcState, action: CalcKey | Answer | Insert): CalcState {
  if (typeof action !== 'string') {
    return 'insert' in action ? insert(state, action.insert) : answered(state, action)
  }
  if (action === 'clear') return initialState
  if (action === '=') return equals(state)
  if (state.result !== null) return afterResult(state, state.result, action)
  const entry = next(state, action)
  // A key that changes nothing must not cancel the calculation in flight.
  if (entry === state.entry && state.request) return state
  // A pair lasts as long as its "(" still carries a sign.
  const pairs = state.pairs.filter((at) => /^\([+−]/.test(entry.slice(at)))
  // "(−" appended to an operator is the only way one key adds two characters like this.
  if (action === '−' && entry === `${state.entry}(−`) pairs.push(state.entry.length)
  return { ...initialState, entry, pairs }
}

function equals(state: CalcState): CalcState {
  const { entry, request, result } = state
  if (request || result !== null) return state
  if (UNFINISHED.test(entry)) return { ...state, error: 'Invalid format' }
  if (LONE_NUMBER.test(entry)) return state
  const closed = entry + ')'.repeat(openCount(entry))
  return { ...state, error: '', request: { expression: toExpression(closed) } }
}

// An operator or "%" carries on from the result; anything else leaves it behind.
function afterResult(state: CalcState, result: string, key: Exclude<CalcKey, 'clear' | '='>) {
  if (key === ')') return state
  if (key === 'delete') return initialState
  if (!['+', '−', '×', '÷', '^', '%'].includes(key)) return reducer(initialState, key)
  return reducer({ ...initialState, entry: asOperand(result) }, key)
}

/** A result as part of an expression: a negative one in parentheses. */
function asOperand(result: string) {
  const value = result.replace('-', '−')
  return value.startsWith('−') ? `(${value})` : value
}

// Added where a number is expected; otherwise it replaces what is there.
function insert(state: CalcState, result: string): CalcState {
  if (state.result === null && UNFINISHED.test(state.entry)) {
    return { ...initialState, entry: state.entry + asOperand(result), pairs: state.pairs }
  }
  return { ...initialState, entry: asOperand(result) }
}

function answered(state: CalcState, answer: Answer): CalcState {
  // The user has moved on since this request.
  if (answer.request !== state.request) return state
  return 'result' in answer
    ? { ...state, request: null, result: answer.result }
    : { ...state, request: null, error: answer.error }
}

function next({ entry, pairs }: CalcState, key: Exclude<CalcKey, 'clear' | '='>) {
  switch (key) {
    case 'delete':
      return entry.slice(0, pairs.includes(entry.length - 2) ? -2 : -1)
    case '(':
      return canOpen(entry) ? `${entry}(` : entry
    case '√':
      return OPERAND_END.test(entry) ? entry : `${entry}√`
    case '%':
      // Only a number or a closed parenthesis has a percentage.
      return /[0-9.)]$/.test(entry) ? `${withoutTrailingPoint(entry)}%` : entry
    case ')':
      if (openCount(entry) === 0 || !OPERAND_END.test(entry)) return entry
      return `${withoutTrailingPoint(entry)})`
    case '−':
      return minus(entry)
    case '+':
    case '×':
    case '÷':
    case '^':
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
  // A negative number after an operator or a root gets its own parenthesis.
  if (OPERATOR.test(entry) || entry.endsWith('√')) return openCount(entry) < MAX_DEPTH ? `${entry}(−` : entry
  return `${withoutTrailingPoint(entry)}−`
}

function operator(entry: string, key: Exclude<Operator, '−'>) {
  // Only "+" can stand as a sign; the others just remove the one being typed.
  if (SIGN.test(entry)) return entry.replace(SIGN, key === '+' ? '+' : '')
  if (entry === '' || entry.endsWith('√')) return entry
  if (entry.endsWith('(')) return key === '+' ? `${entry}+` : entry
  if (OPERATOR.test(entry)) return entry.replace(OPERATOR, key)
  return withoutTrailingPoint(entry) + key
}

function numberKey(entry: string, key: Digit | '.') {
  // No implicit multiplication.
  if (/[)%]$/.test(entry)) return entry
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
