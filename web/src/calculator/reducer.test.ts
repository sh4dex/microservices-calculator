import { describe, expect, it } from 'vitest'
import { fromKeyboard, type CalcKey } from './keys'
import { initialState, reducer } from './reducer'

// Each character is a keyboard key.
const type = (typed: string) =>
  [...typed].reduce((state, char) => {
    const key = fromKeyboard(char)
    return key === null ? state : reducer(state, key)
  }, initialState).entry

describe('entering a number', () => {
  it.each([
    ['', '0'],
    ['7', '7'],
    ['1234567890', '1234567890'],
    ['0', '0'],
    ['00', '0'],
    ['05', '5'],
    ['100', '100'],
    ['.', '0.'],
    ['.5', '0.5'],
    ['0.05', '0.05'],
    ['5.', '5.'],
    ['1..2', '1.2'],
    ['1.2.3', '1.23'],
    [',', '0.'],
    ['1,5', '1.5'],
    ['1,.2', '1.2'],
    ['12345678901234567', '1234567890123456'],
    ['.1234567890123456', '0.123456789012345'],
    ['1234567890123456.', '1234567890123456.'],
    ['a1b e2-+=', '12'],
  ])('%j shows %j', (typed, shown) => {
    expect(type(typed)).toBe(shown)
  })
})

describe('fromKeyboard', () => {
  it.each<[string, CalcKey | null]>([
    ['0', '0'],
    ['9', '9'],
    ['.', '.'],
    [',', '.'],
    ['a', null],
    ['e', null],
    [' ', null],
    ['Enter', null],
    ['Shift', null],
    ['F5', null],
    ['10', null],
    ['', null],
    ['١', null],
  ])('maps %j to %j', (key, expected) => {
    expect(fromKeyboard(key)).toBe(expected)
  })
})
