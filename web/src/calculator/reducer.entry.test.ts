import { describe, expect, it } from 'vitest'
import { initialState, reducer } from './reducer'
import { enter, stateAfter } from './reducer.test-helpers'

describe('reducer', () => {
  describe('initial state', () => {
    it('is empty', () => {
      expect(initialState.entry).toBe('')
    })
  })

  describe('digits', () => {
    it.each([
      ['7', '7'],
      ['100', '100'],
      ['1234567890', '1234567890'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('leading zeros', () => {
    it.each([
      ['0', '0'],
      ['00', '0'],
      ['05', '5'],
      ['0.05', '0.05'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('decimal point', () => {
    it.each([
      ['.', '0.'],
      ['.5', '0.5'],
      ['5.', '5.'],
      ['1..2', '1.2'],
      ['1.2.3', '1.23'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('comma as decimal point', () => {
    it.each([
      [',', '0.'],
      ['1,5', '1.5'],
      ['1,.2', '1.2'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('16-digit limit', () => {
    it.each([
      ['12345678901234567', '1234567890123456'],
      ['.1234567890123456', '0.123456789012345'],
      ['1234567890123456.', '1234567890123456.'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('numbers after an operator', () => {
    it.each([
      ['5+07', '5+7'],
      ['5+00', '5+0'],
      ['50+5', '50+5'],
      ['1.5+2.5', '1.5+2.5'],
      ['5+.', '5+0.'],
      ['5-.', '5−0.'],
      ['-.', '−0.'],
      ['5*-.', '5×(−0.'],
      ['5*-*.', '5×(0.'],
      ['5+1..2', '5+1.2'],
      ['1234567890123456+1234567890123456', '1234567890123456+1234567890123456'],
      ['1+12345678901234567', '1+1234567890123456'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('delete', () => {
    it.each([
      ['123', '12'],
      ['5+', '5'],
      ['5.', '5'],
      ['.', '0'],
      ['5-.', '5−0'],
      ['5', ''],
      ['-5', '−'],
      ['-', ''],
      ['', ''],
      ['5*-3', '5×(−'],
      ['5*-', '5×'],
      ['5*-+', '5×'],
      ['5*-*', '5×'],
      // Typed on its own, so deleted on its own.
      ['5*-*-', '5×('],
      ['(-', '('],
      ['(+', '('],
      ['5*(-', '5×('],
      ['(5)', '(5'],
      ['5*-3*-', '5×(−3×'],
    ])('after %j leaves %j', (typed, shown) => {
      const result = reducer(stateAfter(typed), 'delete')

      expect(result.entry).toBe(shown)
    })

    it.each([
      ['5*-3', ['5×(−', '5×', '5']],
      ['5*-(', ['5×(−', '5×', '5']],
      ['5*-*-', ['5×(', '5×', '5']],
    ])('undoes one key press at a time after %j', (typed, steps) => {
      let state = stateAfter(typed)

      const shown = steps.map(() => (state = reducer(state, 'delete')).entry)

      expect(shown).toEqual(steps)
    })

    it('lets typing continue', () => {
      const deleted = reducer(stateAfter('5+'), 'delete')

      const result = reducer(deleted, '7')

      expect(result.entry).toBe('57')
    })
  })

  describe('clear', () => {
    it.each(['', '123', '0.', '5+', '5*-', '5*-3+2'])('empties the expression after %j', (typed) => {
      const result = reducer(stateAfter(typed), 'clear')

      expect(result).toEqual(initialState)
    })
  })

  describe('other characters', () => {
    it('ignores them', () => {
      const result = enter('a1b e2')

      expect(result).toBe('12')
    })
  })
})
