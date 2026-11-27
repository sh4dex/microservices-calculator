interface Props {
  value: string
  /** The calculated expression, shown above its result. */
  expression?: string
  /** Closing parentheses still missing, shown faded after the value. */
  pending?: string
  /** Empty when there is nothing to report. */
  error?: string
}

// The type shrinks so that long numbers stay on few lines.
const sizeFor = (length: number) => {
  if (length > 20) return 'small'
  return length > 12 ? 'medium' : 'large'
}

export function Display({ value, expression, pending, error }: Props) {
  // <output> is a live region, so screen readers announce changes.
  return (
    <>
      <p className="expression">{expression}</p>
      <output
        className="display"
        aria-label="Display"
        data-size={sizeFor(value.length + (pending?.length ?? 0))}
      >
        {value}
        {pending && (
          <span className="pending" aria-hidden="true">
            {pending}
          </span>
        )}
      </output>
      <p className="error" role="alert">
        {error}
      </p>
    </>
  )
}
