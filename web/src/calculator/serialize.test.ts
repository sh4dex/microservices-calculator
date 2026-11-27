import { describe, expect, it } from 'vitest'
import { toExpression } from './serialize'

describe('toExpression', () => {
  it.each([
    ['1+2', '1+2'],
    ['6×7÷2', '6*7/2'],
    ['−5−2', '-5-2'],
    ['5×(−3×(−2', '5*(-3*(-2'],
    ['', ''],
  ])('sends %j as %j', (shown, sent) => {
    const result = toExpression(shown)

    expect(result).toBe(sent)
  })
})
