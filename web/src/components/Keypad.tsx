import type { CalcKey } from '../calculator/keys'

// Phone layout, row by row, with the operators in the right-hand column.
const keys: CalcKey[] = [
  'clear', '(', ')', 'delete',
  '√', '^', '%',
  '7', '8', '9', '÷',
  '4', '5', '6', '×',
  '1', '2', '3', '−',
  '0', '.', '+',
  '=',
]

// Keys whose face is not their value.
const faces: Partial<Record<CalcKey, string>> = { clear: 'AC', delete: '⌫', '^': 'xʸ' }

const labels: Partial<Record<CalcKey, string>> = {
  clear: 'Clear all',
  delete: 'Delete',
  '=': 'Equals',
  '√': 'Square root',
  '^': 'Power',
  '%': 'Percent',
  '(': 'Open parenthesis',
  ')': 'Close parenthesis',
  '.': 'Decimal point',
  '+': 'Add',
  '−': 'Subtract',
  '×': 'Multiply',
  '÷': 'Divide',
}

const className = (key: CalcKey) => {
  if (key === '0') return 'key key-wide'
  if (key === '=') return 'key key-operator key-full'
  if (key === '%') return 'key key-wide key-edit'
  if (['clear', '(', ')', 'delete', '√', '^'].includes(key)) return 'key key-edit'
  return '+−×÷'.includes(key) ? 'key key-operator' : 'key'
}

interface Props {
  onKey: (key: CalcKey) => void
  /** Parentheses still open. */
  open: number
}

export function Keypad({ onKey, open }: Props) {
  return (
    <div className="keypad">
      {keys.map((key) => (
        <button
          key={key}
          type="button"
          className={className(key)}
          aria-label={labels[key]}
          // The faded parentheses in the display are visual only.
          aria-description={key === ')' && open > 0 ? `${open} open` : undefined}
          onClick={() => onKey(key)}
        >
          {faces[key] ?? key}
        </button>
      ))}
    </div>
  )
}
