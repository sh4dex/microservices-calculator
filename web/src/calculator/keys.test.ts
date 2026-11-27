import { describe, expect, it } from 'vitest'
import { fromKeyboard, type CalcKey } from './keys'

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
      ['^', '^'],
      ['r', '√'],
      ['%', '%'],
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
