import { describe, expect, it } from 'vitest'
import { initialState, reducer } from './reducer'
import { stateAfter } from './reducer.test-helpers'

describe('reducer', () => {
  describe('inserting an earlier result', () => {
    it.each([
      ['7+', '10', '7+10'],
      ['7*', '10', '7×10'],
      ['2^', '10', '2^10'],
      ['r', '10', '√10'],
      ['(', '10', '(10'],
      ['7*-', '10', '7×(−10'],
      ['-', '10', '−10'],
      ['7+', '-30', '7+(−30)'],
    ])('adds it after %j: %j gives %j', (typed, value, shown) => {
      const result = reducer(stateAfter(typed), { insert: value })

      expect(result.entry).toBe(shown)
    })

    it.each([
      ['', '10', '10'],
      ['5', '10', '10'],
      ['5.', '10', '10'],
      ['(5)', '10', '10'],
      ['7+5', '10', '10'],
      ['10%', '2', '2'],
      ['5', '-30', '(−30)'],
    ])('replaces %j with %j: %j', (typed, value, shown) => {
      const result = reducer(stateAfter(typed), { insert: value })

      expect(result.entry).toBe(shown)
    })

    it('replaces a shown result and its expression', () => {
      const sent = stateAfter('5+2=')
      const answered = reducer(sent, { request: sent.request!, result: '7' })

      const result = reducer(answered, { insert: '10' })

      expect(result).toEqual({ ...initialState, entry: '10' })
    })

    it('drops the error and the request in flight', () => {
      const result = reducer(stateAfter('5+2='), { insert: '10' })

      expect(result).toMatchObject({ error: '', request: null })
    })

    it('keeps the automatic parenthesis deletable in one press', () => {
      const inserted = reducer(stateAfter('7*-'), { insert: '1' })

      const result = reducer(reducer(inserted, 'delete'), 'delete')

      expect(result.entry).toBe('7×')
    })
  })
})
