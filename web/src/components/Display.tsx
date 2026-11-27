export function Display({ value }: { value: string }) {
  // <output> is a live region, so screen readers announce changes.
  return (
    <output className="display" aria-label="Display">
      {value}
    </output>
  )
}
