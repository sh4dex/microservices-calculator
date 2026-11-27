import { describe, expect, it } from 'vitest'
import { MAX_DEPTH, openCount, reducer } from './reducer'
import { enter, stateAfter } from './reducer.test-helpers'

describe('reducer', () => {
  describe('opening a parenthesis', () => {
    it.each([
      ['(', '('],
      ['((', '(('],
      ['5+(', '5+('],
      ['5*(', '5×('],
      ['-(', '−('],
      ['5*-(', '5×(−('],
      ['(5', '(5'],
      ['5(', '5'],
      ['0(', '0'],
      ['5.(', '5.'],
      ['(5)(', '(5)'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('closing a parenthesis', () => {
    it.each([
      [')', ''],
      ['5)', '5'],
      ['()', '('],
      ['(5+)', '(5+'],
      ['(-)', '(−'],
      ['(5)', '(5)'],
      ['(5.)', '(5)'],
      ['(5))', '(5)'],
      ['((5))', '((5))'],
      ['5*-3)', '5×(−3)'],
      ['(5-8)*10', '(5−8)×10'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('after a closed parenthesis', () => {
    it.each([
      ['(5)7', '(5)'],
      ['(5).', '(5)'],
      ['(5)+', '(5)+'],
      ['(5)-', '(5)−'],
      ['(5)*-', '(5)×(−'],
      ['(5)+7', '(5)+7'],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('operators after an opening parenthesis', () => {
    it.each([
      ['(+', '(+'],
      ['(-', '(−'],
      ['(*', '('],
      ['(/', '('],
      ['(-*', '('],
    ])('shows %j as %j', (typed, shown) => {
      const result = enter(typed)

      expect(result).toBe(shown)
    })
  })

  describe('nesting limit', () => {
    const full = '('.repeat(MAX_DEPTH)

    it('allows 32 open parentheses', () => {
      const result = enter(`${full}(`)

      expect(result).toBe(full)
    })

    it('opens no parenthesis for a negative number beyond it', () => {
      const result = enter(`${full}5*-`)

      expect(result).toBe(`${full}5×`)
    })

    it('allows another one after closing', () => {
      const result = enter(`${full}5)+(`)

      expect(result).toBe(`${full}5)+(`)
    })
  })

  describe('open count', () => {
    it.each([
      ['', 0],
      ['((5', 2],
      ['((5)', 1],
      ['5*-3', 1],
      ['5*-3)', 0],
    ])('counts after %j: %i', (typed, count) => {
      const result = openCount(stateAfter(typed).entry)

      expect(result).toBe(count)
    })

    it('goes back after deleting a closing parenthesis', () => {
      const deleted = reducer(stateAfter('(5)'), 'delete')

      const result = openCount(deleted.entry)

      expect(result).toBe(1)
    })
  })
})
