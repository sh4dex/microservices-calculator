import { describe, expect, it } from 'vitest'
import type { CalcKey } from './keys'
import { initialState, reducer } from './reducer'
import { stateAfter } from './reducer.test-helpers'

describe('reducer', () => {
  describe('equals', () => {
    it.each(['5+', '5*', '5-', '5/', '5^', 'r', '5*r', '5*-', '-', '(', '5+(', '(5+'])(
      'marks %j as invalid and keeps it',
      (typed) => {
        const before = stateAfter(typed)

        const result = reducer(before, '=')

        expect(result.error).toBe('Invalid format')
        expect(result.entry).toBe(before.entry)
      },
    )

    it.each(['', '5', '5.', '-5', '(5)', '((5', '(-5)', '((-5', '-(5'])(
      'does nothing for the lone number %j',
      (typed) => {
        const before = stateAfter(typed)

        const result = reducer(before, '=')

        expect(result).toEqual(before)
      },
    )
  })

  describe('after an invalid format', () => {
    it.each<[CalcKey, string]>([
      ['3', '7+3'],
      ['delete', '7'],
      ['×', '7×'],
      [')', '7+'],
    ])('applies %j to the expression and drops the error', (key, shown) => {
      const invalid = stateAfter('7+=')

      const result = reducer(invalid, key)

      expect(result.entry).toBe(shown)
      expect(result.error).toBe('')
    })

    it('clears everything on clear', () => {
      const result = reducer(stateAfter('7+='), 'clear')

      expect(result).toEqual(initialState)
    })

    it('keeps the error when equals is pressed again', () => {
      const result = reducer(stateAfter('7+='), '=')

      expect(result.error).toBe('Invalid format')
    })

    it('still deletes an automatic parenthesis in one press', () => {
      const result = reducer(stateAfter('5*-='), 'delete')

      expect(result.entry).toBe('5×')
    })
  })

  describe('evaluation', () => {
    /** The state after "=" on an expression, and the request it made. */
    const sent = (typed: string) => {
      const state = stateAfter(`${typed}=`)
      return { state, request: state.request! }
    }

    it.each([
      ['5+2', '5+2'],
      ['6x7/2', '6*7/2'],
      ['5*-3', '5*(-3)'],
      ['((5-8)*10', '((5-8)*10)'],
      ['5.+1.', '5+1.'],
    ])('requests %j as %j', (typed, expression) => {
      const result = sent(typed).request

      expect(result).toEqual({ expression })
    })

    it('ignores equals while a request is in flight', () => {
      const { state } = sent('5+2')

      const result = reducer(state, '=')

      expect(result).toBe(state)
    })

    it('keeps the request when a key changes nothing', () => {
      const { state, request } = sent('5+2')

      const result = reducer(state, ')')

      expect(result.request).toBe(request)
    })

    it('shows the result and keeps the expression', () => {
      const { state, request } = sent('5+2')

      const result = reducer(state, { request, result: '7' })

      expect(result).toMatchObject({ entry: '5+2', result: '7', request: null, error: '' })
    })

    it('shows the error and keeps the expression', () => {
      const { state, request } = sent('5/0')

      const result = reducer(state, { request, error: 'Cannot divide by zero' })

      expect(result).toMatchObject({ entry: '5÷0', result: null, request: null, error: 'Cannot divide by zero' })
    })

    it('tries again on equals after an error', () => {
      const { state, request } = sent('5+2')
      const failed = reducer(state, { request, error: 'Service unavailable' })

      const result = reducer(failed, '=')

      expect(result).toMatchObject({ request: { expression: '5+2' }, error: '' })
    })

    it.each<CalcKey>(['3', 'delete', 'clear'])('discards the reply after %j', (key) => {
      const { state, request } = sent('5+2')
      const changed = reducer(state, key)

      const result = reducer(changed, { request, result: '7' })

      expect(result).toBe(changed)
    })

    it('discards the reply of an earlier identical request', () => {
      const first = sent('5+2')
      const second = reducer(reducer(reducer(first.state, 'delete'), '2'), '=')

      const result = reducer(second, { request: first.request, result: '7' })

      expect(result).toBe(second)
    })

    it('does not repeat equals on a result', () => {
      const { state, request } = sent('5+2')
      const answered = reducer(state, { request, result: '7' })

      const result = reducer(answered, '=')

      expect(result).toBe(answered)
    })
  })

  describe('equals with a root or a percent', () => {
    it.each([
      ['r9', '√9'],
      ['10%', '10%'],
      ['(50+10%', '(50+10%)'],
      ['2^-1', '2^(-1)'],
    ])('requests %j as %j', (typed, expression) => {
      const result = stateAfter(`${typed}=`).request

      expect(result).toEqual({ expression })
    })
  })

  describe('after a result', () => {
    const answered = (typed: string, result: string) => {
      const state = stateAfter(`${typed}=`)
      return reducer(state, { request: state.request!, result })
    }

    it.each<[string, CalcKey, string]>([
      ['10', '+', '10+'],
      ['10', '−', '10−'],
      ['10', '×', '10×'],
      ['10', '÷', '10÷'],
      ['0', '+', '0+'],
      ['10', '^', '10^'],
      ['10', '%', '10%'],
      ['-30', '^', '(−30)^'],
      ['-30', '%', '(−30)%'],
      ['-30', '×', '(−30)×'],
      ['-30', '+', '(−30)+'],
      ['-30', '−', '(−30)−'],
    ])('continues from %j on %j', (value, key, shown) => {
      const result = reducer(answered('5+2', value), key)

      expect(result).toMatchObject({ entry: shown, result: null, request: null })
    })

    it('opens a parenthesis for a negative number after continuing', () => {
      const continued = reducer(answered('5+2', '7'), '×')

      const result = reducer(continued, '−')

      expect(result.entry).toBe('7×(−')
    })

    it.each<[CalcKey, string]>([
      ['3', '3'],
      ['0', '0'],
      ['.', '0.'],
      ['(', '('],
      ['√', '√'],
    ])('starts a new expression on %j', (key, shown) => {
      const result = reducer(answered('5+2', '7'), key)

      expect(result).toMatchObject({ entry: shown, result: null })
    })

    it.each<CalcKey>(['delete', 'clear'])('clears everything on %j', (key) => {
      const result = reducer(answered('5+2', '7'), key)

      expect(result).toEqual(initialState)
    })

    it.each<CalcKey>([')', '='])('keeps the result on %j', (key) => {
      const state = answered('5+2', '7')

      const result = reducer(state, key)

      expect(result).toBe(state)
    })

    it('calculates the continued expression', () => {
      const continued = reducer(reducer(answered('5+2', '-7'), '×'), '2')

      const result = reducer(continued, '=')

      expect(result.request).toEqual({ expression: '(-7)*2' })
    })
  })
})
