interface Props {
  value: string
  /** Closing parentheses still missing, shown faded after the value. */
  pending: string
  /** Empty when there is nothing to report. */
  error: string
}

export function Display({ value, pending, error }: Props) {
  // <output> is a live region, so screen readers announce changes.
  return (
    <>
      <output className="display" aria-label="Display">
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
