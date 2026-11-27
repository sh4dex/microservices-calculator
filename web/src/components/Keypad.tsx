import type { CalcKey } from '../calculator/keys'

// Phone layout, row by row, with the operators in the right-hand column.
const keys: CalcKey[] = [
  'clear', 'delete',
  '7', '8', '9', '÷',
  '4', '5', '6', '×',
  '1', '2', '3', '−',
  '0', '.', '+',
]

// Keys whose face is not their value.
const faces: Partial<Record<CalcKey, string>> = { clear: 'AC', delete: '⌫' }

const labels: Partial<Record<CalcKey, string>> = {
  clear: 'Clear all',
  delete: 'Delete',
  '.': 'Decimal point',
  '+': 'Add',
  '−': 'Subtract',
  '×': 'Multiply',
  '÷': 'Divide',
}

const className = (key: CalcKey) => {
  if (key === '0') return 'key key-wide'
  if (key === 'clear' || key === 'delete') return 'key key-wide key-edit'
  return '+−×÷'.includes(key) ? 'key key-operator' : 'key'
}

export function Keypad({ onKey }: { onKey: (key: CalcKey) => void }) {
  return (
    <div className="keypad">
      {keys.map((key) => (
        <button
          key={key}
          type="button"
          className={className(key)}
          aria-label={labels[key]}
          onClick={() => onKey(key)}
        >
          {faces[key] ?? key}
        </button>
      ))}
    </div>
  )
}
