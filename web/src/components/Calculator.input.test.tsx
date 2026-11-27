import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { button, setup } from './Calculator.test-helpers'

const pending = () => document.querySelector('.pending')
const openDescription = () => button('Close parenthesis').getAttribute('aria-description')

describe('Calculator input', () => {
  describe('display', () => {
    it('shows 0 at start', () => {
      const { display } = setup()

      expect(display()).toBe('0')
    })
  })

  describe('buttons', () => {
    it('shows every digit clicked', async () => {
      const { user, display } = setup()

      for (const digit of '1234567890') await user.click(button(digit))

      expect(display()).toBe('1234567890')
    })

    it('adds a decimal point', async () => {
      const { user, display } = setup()

      for (const name of ['1', 'Decimal point', '2']) await user.click(button(name))

      expect(display()).toBe('1.2')
    })

    it.each([
      ['Add', '5+'],
      ['Subtract', '5−'],
      ['Multiply', '5×'],
      ['Divide', '5÷'],
    ])('shows the operator of the %s button', async (name, shown) => {
      const { user, display } = setup()
      await user.click(button('5'))

      await user.click(button(name))

      expect(display()).toBe(shown)
    })

    it('enters a root, a power and a percent', async () => {
      const { user, display } = setup()

      for (const name of ['Square root', '9', 'Power', '2', 'Percent']) {
        await user.click(button(name))
      }

      expect(display()).toBe('√9^2%')
    })

    it.each([
      ['Delete', '12'],
      ['Clear all', '0'],
    ])('applies the %s button', async (name, shown) => {
      const { user, display } = setup()
      await user.keyboard('123')

      await user.click(button(name))

      expect(display()).toBe(shown)
    })
  })

  describe('keyboard', () => {
    it('shows typed keys with their calculator symbols', async () => {
      const { user, display } = setup()

      await user.keyboard('5x-3')

      expect(display()).toBe('5×(−3)')
    })

    it.each([
      ['{Backspace}', '12'],
      ['{Escape}', '0'],
    ])('applies the %s key', async (key, shown) => {
      const { user, display } = setup()
      await user.keyboard('123')

      await user.keyboard(key)

      expect(display()).toBe(shown)
    })

    it('ignores letters and other keys', async () => {
      const { user, display } = setup()

      await user.keyboard('abc yz{Tab}')

      expect(display()).toBe('0')
    })

    it('ignores pasted text', async () => {
      const { user, display } = setup()

      await user.paste('999')

      expect(display()).toBe('0')
    })
  })

  describe('focused button', () => {
    it('continues a number with the keyboard', async () => {
      const { user, display } = setup()
      await user.click(button('4'))

      await user.keyboard('2')

      expect(display()).toBe('42')
    })

    // Otherwise Enter would also click the button that still has focus.
    it('is not clicked again by Enter', async () => {
      const { user, display } = setup()
      await user.click(button('5'))

      await user.keyboard('{Enter}')

      expect(display()).toBe('5')
    })
  })

  // fireEvent returns false when the listener called preventDefault.
  describe('browser defaults', () => {
    it('prevents the default of a calculator key', () => {
      setup()

      const notPrevented = fireEvent.keyDown(window, { key: ',' })

      expect(notPrevented).toBe(false)
    })

    it('keeps the default of any other key', () => {
      setup()

      const notPrevented = fireEvent.keyDown(window, { key: 'a' })

      expect(notPrevented).toBe(true)
    })

    it.each(['ctrlKey', 'metaKey', 'altKey'])('leaves a %s shortcut to the browser', (modifier) => {
      const { display } = setup()

      const notPrevented = fireEvent.keyDown(window, { key: '1', [modifier]: true })

      expect(notPrevented).toBe(true)
      expect(display()).toBe('0')
    })
  })

  describe('font size', () => {
    it.each([
      [12, 'large'],
      [13, 'medium'],
      [20, 'medium'],
      [21, 'small'],
    ])('shows %i characters in %s type', async (length, size) => {
      const { user } = setup()

      await user.keyboard('1+'.repeat(length).slice(0, length))

      expect(screen.getByRole('status', { name: 'Display' }).dataset.size).toBe(size)
    })
  })

  describe('pending parentheses', () => {
    it('shows the missing closing ones faded', async () => {
      const { user, display } = setup()

      await user.keyboard('((5')

      expect(display()).toBe('((5))')
      expect(pending()?.textContent).toBe('))')
    })

    it('tells assistive technology how many are open', async () => {
      const { user } = setup()

      await user.keyboard('((5')

      expect(openDescription()).toBe('2 open')
    })

    // The display text is the same before and after, so the preview and description are checked.
    it('drops the preview and the description once closed with the button', async () => {
      const { user } = setup()
      await user.click(button('Open parenthesis'))
      await user.click(button('5'))
      expect(pending()?.textContent).toBe(')')
      expect(openDescription()).toBe('1 open')

      await user.click(button('Close parenthesis'))

      expect(pending()).toBeNull()
      expect(openDescription()).toBeNull()
    })
  })
})
