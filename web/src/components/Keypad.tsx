import type { CalcKey } from '../calculator/keys'

// Phone layout: three per row, "0" and "." on the last one.
const keys: CalcKey[] = ['7', '8', '9', '4', '5', '6', '1', '2', '3', '0', '.']

export function Keypad({ onKey }: { onKey: (key: CalcKey) => void }) {
  return (
    <div className="keypad">
      {keys.map((key) => (
        <button
          key={key}
          type="button"
          className={key === '0' ? 'key key-wide' : 'key'}
          aria-label={key === '.' ? 'Decimal point' : undefined}
          onClick={() => onKey(key)}
        >
          {key}
        </button>
      ))}
    </div>
  )
}
