import { describe, expect, it } from 'vitest'
import { enter } from './reducer.test-helpers'

describe('reducer', () => {
  describe('operators', () => {
    it('shows an operator typed after a number', () => {
      const result = enter('5+')

      expect(result).toBe('5+')
    })

    it.each([
      ['5*', '5×'],
      ['5x', '5×'],
      ['5/', '5÷'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })

    it('drops a trailing decimal point', () => {
      const result = enter('5.+')

      expect(result).toBe('5+')
    })
  })

  describe('replacing an operator', () => {
    it.each([
      ['78+++++', '78+'],
      ['78+*', '78×'],
      ['78*/', '78÷'],
      ['78/+', '78+'],
      ['5-+', '5+'],
      ['5-*', '5×'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('minus', () => {
    it.each([
      ['5-', '5−'],
      ['5.-', '5−'],
      ['5-3', '5−3'],
      ['-', '−'],
      ['-5', '−5'],
      ['--5', '−5'],
      ['-5-2', '−5−2'],
      ['0-', '0−'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('negative number after an operator', () => {
    it.each([
      ['5*-', '5×(−'],
      ['5*-3', '5×(−3'],
      ['5x-3', '5×(−3'],
      ['5/-3', '5÷(−3'],
      ['5+-', '5+(−'],
      ['5--', '5−(−'],
      ['5*--', '5×(−'],
      ['5*-3+', '5×(−3+'],
      ['5*-3-2', '5×(−3−2'],
      ['5*-3*-2', '5×(−3×(−2'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('operator before the number of a sign', () => {
    it.each([
      ['5*-+', '5×(+'],
      ['5*-+4', '5×(+4'],
      ['5*-+-', '5×(−'],
      ['5*-*', '5×('],
      ['5*-/', '5×('],
      ['5*-**', '5×('],
      ['5*-*+', '5×(+'],
      ['5*-*-', '5×(−'],
      ['5*-*3', '5×(3'],
      ['-+', '+'],
      ['-*', ''],
      ['-/5', '5'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('operator at the start', () => {
    it.each([
      ['+', ''],
      ['*', ''],
      ['/', ''],
      ['+5', '5'],
      ['0+', '0+'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('power', () => {
    it.each([
      ['2^3', '2^3'],
      ['2.^', '2^'],
      ['2^+', '2+'],
      ['2+^', '2^'],
      ['2^-3', '2^(−3'],
      ['^', ''],
      ['(^', '('],
      ['-^', ''],
      ['-2^2', '−2^2'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('square root', () => {
    it.each([
      ['r9', '√9'],
      ['5+r', '5+√'],
      ['(r', '(√'],
      ['-r', '−√'],
      ['rr', '√√'],
      ['r(', '√('],
      ['r.', '√0.'],
      ['5r', '5'],
      ['5.r', '5.'],
      ['(5)r', '(5)'],
      ['5%r', '5%'],
      ['r-', '√(−'],
      ['r-4', '√(−4'],
      ['r+', '√'],
      ['r*', '√'],
      ['r^', '√'],
      ['r)', '√'],
      ['(r)', '(√'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('percent', () => {
    it.each([
      ['50%', '50%'],
      ['50.%', '50%'],
      ['(5)%', '(5)%'],
      ['%', ''],
      ['5+%', '5+'],
      ['(%', '('],
      ['r%', '√'],
      ['10%%', '10%'],
      ['10%5', '10%'],
      ['10%.', '10%'],
      ['10%(', '10%'],
      ['10%r', '10%'],
      ['10%+', '10%+'],
      ['10%-', '10%−'],
      ['10%^2', '10%^2'],
      ['(10%)', '(10%)'],
      ['50+10%*2', '50+10%×2'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })
})
