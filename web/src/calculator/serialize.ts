/** The shown expression in the ASCII form the API accepts. */
export function toExpression(shown: string): string {
  return shown.replaceAll('×', '*').replaceAll('÷', '/').replaceAll('−', '-')
}

/** An expression from the API as the display writes it. */
export function fromExpression(sent: string): string {
  return sent.replaceAll('*', '×').replaceAll('/', '÷').replaceAll('-', '−')
}
