interface Props {
  value: string
  /** Closing parentheses still missing, shown faded after the value. */
  pending: string
}

export function Display({ value, pending }: Props) {
  // <output> is a live region, so screen readers announce changes.
  return (
    <output className="display" aria-label="Display">
      {value}
      {pending && (
        <span className="pending" aria-hidden="true">
          {pending}
        </span>
      )}
    </output>
  )
}
