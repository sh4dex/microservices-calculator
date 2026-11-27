import { describe, expect, it } from 'vitest'
import { formatResult } from './format'

describe('formatResult', () => {
  const check = (value: string, shown: string) => expect(formatResult(value)).toBe(shown)

  describe('short numbers', () => {
    it.each([
      ['0', '0'],
      ['7', '7'],
      ['-30', '−30'],
      ['0.3', '0.3'],
      ['1234567890123456', '1234567890123456'],
      ['0.0000001', '0.0000001'],
    ])('shows %j as %j', check)
  })

  describe('negative zero', () => {
    it.each([
      ['-0', '0'],
      ['-0.000', '0'],
    ])('shows %j as %j', check)
  })

  describe('more than 16 significant digits', () => {
    it.each([
      ['0.33333333333333333333', '0.3333333333333333'],
      ['0.66666666666666666667', '0.6666666666666667'],
      ['-2.82842712474619031', '−2.82842712474619'],
      ['123456789012345.678', '123456789012345.7'],
      ['0.99999999999999999999', '1'],
    ])('rounds %j to %j', check)
  })

  describe('large numbers', () => {
    it.each([
      ['10000000000000000', '1e+16'],
      ['12345678901234567', '1.234567890123457e+16'],
      ['-150000000000000000000', '−1.5e+20'],
      ['9999999999999999.9', '1e+16'],
      ['1' + '0'.repeat(999), '1e+999'],
    ])('shows %j as %j', check)
  })

  describe('tiny numbers', () => {
    it.each([
      ['0.00000001', '1e−8'],
      ['-0.000000000123', '−1.23e−10'],
      ['0.000000099999999999999999', '0.0000001'],
    ])('shows %j as %j', check)
  })
})
