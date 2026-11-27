import type { CalcKey } from '../calculator/keys'

// Phone layout, row by row, with the operators in the right-hand column.
const keys: CalcKey[] = [
  '7', '8', '9', '÷',
  '4', '5', '6', '×',
  '1', '2', '3', '−',
  '0', '.', '+',
]

const labels: Partial<Record<CalcKey, string>> = {
  '.': 'Decimal point',
  '+': 'Add',
  '−': 'Subtract',
  '×': 'Multiply',
  '÷': 'Divide',
}

const className = (key: CalcKey) => {
  if (key === '0') return 'key key-wide'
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
          {key}
        </button>
      ))}
    </div>
  )
}
