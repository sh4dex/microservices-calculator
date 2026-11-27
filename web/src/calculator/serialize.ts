/** The shown expression in the ASCII form the API accepts. */
export function toExpression(shown: string): string {
  return shown.replaceAll('×', '*').replaceAll('÷', '/').replaceAll('−', '-')
}
