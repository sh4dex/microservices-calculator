import { describe, expect, it } from 'vitest'
import { fromExpression, toExpression } from './serialize'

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

describe('fromExpression', () => {
  it.each([
    ['1+2', '1+2'],
    ['6*7/2', '6×7÷2'],
    ['-5-2', '−5−2'],
    ['√9^2+10%', '√9^2+10%'],
  ])('shows %j as %j', (sent, shown) => {
    const result = fromExpression(sent)

    expect(result).toBe(shown)
  })
})
