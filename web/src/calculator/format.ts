const PRECISION = 16
// Below this power of ten a plain decimal is mostly zeros.
const SMALLEST_PLAIN = -7

/**
 * A result as the display shows it: at most 16 significant digits, in exponent
 * form when very large or very small. Works on the text, so nothing passes
 * through a float.
 */
export function formatResult(value: string): string {
  const [, sign, whole, fraction = ''] = /^(-?)(\d+)(?:\.(\d+))?$/.exec(value)!
  const all = whole + fraction
  const first = all.search(/[1-9]/)
  if (first === -1) return '0'

  // The power of ten of the first significant digit.
  let exponent = whole.length - 1 - first
  let digits = all.slice(first, first + PRECISION)
  if (all.charAt(first + PRECISION) >= '5') {
    const rounded = (BigInt(digits) + 1n).toString()
    if (rounded.length > digits.length) exponent += 1
    digits = rounded
  }
  digits = digits.replace(/0+$/, '')

  const prefix = sign && '−'
  if (exponent >= PRECISION || exponent < SMALLEST_PLAIN) {
    const mantissa = digits.length > 1 ? `${digits[0]}.${digits.slice(1)}` : digits
    return `${prefix}${mantissa}e${exponent < 0 ? '−' : '+'}${Math.abs(exponent)}`
  }
  if (exponent < 0) return `${prefix}0.${'0'.repeat(-exponent - 1)}${digits}`
  const integer = digits.slice(0, exponent + 1).padEnd(exponent + 1, '0')
  const decimals = digits.slice(exponent + 1)
  return prefix + integer + (decimals && `.${decimals}`)
}
