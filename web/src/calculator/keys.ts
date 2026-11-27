export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9'
export type Operator = '+' | '−' | '×' | '÷' | '^'
export type CalcKey = Digit | Operator | '.' | '(' | ')' | '√' | '%' | '=' | 'delete' | 'clear'

/** The calculator key a KeyboardEvent.key stands for, or null if it is not one. */
export function fromKeyboard(key: string): CalcKey | null {
  if (/^[0-9]$/.test(key)) return key as Digit
  // Some locales' numeric keypads send a comma.
  if (key === '.' || key === ',') return '.'
  if (key === '+') return '+'
  if (key === '-') return '−'
  if (key === '*' || key === 'x') return '×'
  if (key === '/') return '÷'
  if (key === '(' || key === ')' || key === '^' || key === '%') return key
  // No keyboard has a root key.
  if (key === 'r') return '√'
  if (key === '=' || key === 'Enter') return '='
  if (key === 'Backspace') return 'delete'
  if (key === 'Escape') return 'clear'
  return null
}
