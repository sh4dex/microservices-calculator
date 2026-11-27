import { describe, expect, it } from 'vitest'
import { fromKeyboard, type CalcKey } from './keys'
import { initialState, MAX_DEPTH, openCount, reducer } from './reducer'

/** The state after pressing each character as a keyboard key. */
const stateAfter = (typed: string) =>
  [...typed].reduce((state, char) => {
    const key = fromKeyboard(char)
    return key === null ? state : reducer(state, key)
  }, initialState)

const enter = (typed: string) => stateAfter(typed).entry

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

  describe('equals', () => {
    it.each(['5+', '5*', '5-', '5/', '5*-', '-', '(', '5+(', '(5+'])(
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

  describe('other characters', () => {
    it('ignores them', () => {
      const result = enter('a1b e2')

      expect(result).toBe('12')
    })
  })
})

describe('fromKeyboard', () => {
  describe('calculator keys', () => {
    it.each<[string, CalcKey]>([
      ['0', '0'],
      ['9', '9'],
      ['.', '.'],
      [',', '.'],
      ['+', '+'],
      ['-', '−'],
      ['*', '×'],
      ['x', '×'],
      ['/', '÷'],
      ['(', '('],
      [')', ')'],
      ['=', '='],
      ['Enter', '='],
      ['Backspace', 'delete'],
      ['Escape', 'clear'],
    ])('maps %j to %j', (key, expected) => {
      const result = fromKeyboard(key)

      expect(result).toBe(expected)
    })
  })

  describe('other keys', () => {
    it.each(['a', 'e', ' ', 'Shift', 'Delete', 'F5', '10', '', '١'])('returns null for %j', (key) => {
      const result = fromKeyboard(key)

      expect(result).toBeNull()
    })
  })
})
