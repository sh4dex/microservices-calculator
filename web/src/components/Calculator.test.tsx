import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from '../App'

// StrictMode as in main.tsx: it exposes double-registered listeners.
const setup = () => {
  render(
    <StrictMode>
      <App />
    </StrictMode>,
  )
  return {
    user: userEvent.setup(),
    display: () => screen.getByRole('status', { name: 'Display' }).textContent,
  }
}
type User = ReturnType<typeof userEvent.setup>
const button = (name: string) => screen.getByRole('button', { name })

describe('Calculator', () => {
  describe('display', () => {
    it('shows 0 at start', () => {
      const { display } = setup()

      expect(display()).toBe('0')
    })
  })

  describe('button input', () => {
    it('shows every digit clicked', async () => {
      const { user, display } = setup()

      for (const digit of '1234567890') await user.click(button(digit))

      expect(display()).toBe('1234567890')
    })

    it('adds only one decimal point', async () => {
      const { user, display } = setup()

      for (const name of ['1', '2', 'Decimal point', 'Decimal point', '0', '3']) {
        await user.click(button(name))
      }

      expect(display()).toBe('12.03')
    })

    it('drops a leading zero: 0 then 5 shows 5', async () => {
      const { user, display } = setup()

      await user.click(button('0'))
      await user.click(button('5'))

      expect(display()).toBe('5')
    })
  })

  describe('operator buttons', () => {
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

    it('opens a parenthesis for a negative number', async () => {
      const { user, display } = setup()

      for (const name of ['5', 'Multiply', 'Subtract', '3']) await user.click(button(name))

      expect(display()).toBe('5×(−3)')
    })
  })

  describe('parentheses', () => {
    it('enters them with the buttons', async () => {
      const { user, display } = setup()

      for (const name of ['Open parenthesis', '5', 'Close parenthesis']) {
        await user.click(button(name))
      }

      expect(display()).toBe('(5)')
    })

    it('shows the missing closing ones faded', async () => {
      const { user, display } = setup()

      await user.keyboard('((5')

      expect(display()).toBe('((5))')
      expect(document.querySelector('.pending')?.textContent).toBe('))')
    })

    it('tells assistive technology how many are open', async () => {
      const { user } = setup()

      await user.keyboard('((5')

      expect(button('Close parenthesis').getAttribute('aria-description')).toBe('2 open')
    })

    it('shows nothing faded when all are closed', async () => {
      const { user } = setup()

      await user.keyboard('(5)')

      expect(document.querySelector('.pending')).toBeNull()
    })
  })

  describe('equals', () => {
    const message = () => screen.getByRole('alert').textContent

    it.each([
      ['the Equals button', async (user: User) => user.click(button('Equals'))],
      ['the Enter key', async (user: User) => user.keyboard('{Enter}')],
      ['the = key', async (user: User) => user.keyboard('=')],
    ])('shows an error for an unfinished expression on %s', async (_, press) => {
      const { user, display } = setup()
      await user.keyboard('5x')

      await press(user)

      expect(message()).toBe('Invalid format')
      expect(display()).toBe('5×')
    })

    it('removes the error on the next key', async () => {
      const { user, display } = setup()
      await user.keyboard('7+=')

      await user.keyboard('3')

      expect(message()).toBe('')
      expect(display()).toBe('7+3')
    })

    it.each(['5', '-5'])('does nothing for the lone number %j', async (typed) => {
      const { user, display } = setup()
      await user.keyboard(typed)
      const shown = display()

      await user.keyboard('=')

      expect(message()).toBe('')
      expect(display()).toBe(shown)
    })

    it('sends no request for an unfinished expression', async () => {
      const fetch = vi.spyOn(globalThis, 'fetch')
      const { user } = setup()

      await user.keyboard('5x=')

      expect(fetch).not.toHaveBeenCalled()
      fetch.mockRestore()
    })

    // Otherwise Enter would also click the button that still has focus.
    it('acts only as equals when a button has focus', async () => {
      const { user, display } = setup()
      await user.click(button('5'))

      await user.keyboard('{Enter}')

      expect(display()).toBe('5')
    })
  })

  describe('evaluation', () => {
    afterEach(() => vi.unstubAllGlobals())

    const expressionLine = () => document.querySelector('.expression')?.textContent
    const ok = (result: string) => new Response(JSON.stringify({ result }))

    it('shows the result below the expression', async () => {
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(ok('-30')))
      const { user, display } = setup()

      await user.keyboard('(5-8)*10=')

      await waitFor(() => expect(display()).toBe('−30'))
      expect(expressionLine()).toBe('(5−8)×10')
    })

    it('closes missing parentheses in the expression line', async () => {
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(ok('7')))
      const { user } = setup()

      await user.keyboard('((5+2{Enter}')

      await waitFor(() => expect(expressionLine()).toBe('((5+2))'))
    })

    it('shows the error of the service', async () => {
      const body = '{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"}}'
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body, { status: 422 })))
      const { user, display } = setup()

      await user.keyboard('5/0=')

      await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Cannot divide by zero'))
      expect(display()).toBe('5÷0')
    })

    it.each([
      ['{Backspace}2', '5÷2'],
      ['{Escape}', '0'],
    ])('drops the error on %j', async (keys, shown) => {
      const body = '{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"}}'
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body, { status: 422 })))
      const { user, display } = setup()
      await user.keyboard('5/0=')
      await waitFor(() => expect(screen.getByRole('alert').textContent).not.toBe(''))

      await user.keyboard(keys)

      expect(screen.getByRole('alert').textContent).toBe('')
      expect(display()).toBe(shown)
    })

    it('continues from the result', async () => {
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(ok('-30')))
      const { user, display } = setup()
      await user.keyboard('(5-8)*10=')
      await waitFor(() => expect(display()).toBe('−30'))

      await user.keyboard('+5')

      expect(display()).toBe('(−30)+5')
      expect(expressionLine()).toBe('')
    })

    it('keeps the expression while offline and sends it again on equals', async () => {
      const fetch = vi.fn().mockRejectedValueOnce(new TypeError('offline')).mockResolvedValue(ok('7'))
      vi.stubGlobal('fetch', fetch)
      const { user, display } = setup()
      await user.keyboard('5+2=')
      await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Service unavailable'))
      expect(display()).toBe('5+2')

      await user.keyboard('=')

      await waitFor(() => expect(display()).toBe('7'))
      expect(fetch).toHaveBeenCalledTimes(2)
    })

    it('sends one request for a double equals', async () => {
      const fetch = vi.fn().mockReturnValue(new Promise(() => {}))
      vi.stubGlobal('fetch', fetch)
      const { user } = setup()

      await user.keyboard('5+2==')

      expect(fetch).toHaveBeenCalledTimes(1)
    })

    it('ignores a reply that arrives after clear', async () => {
      let reply: (response: Response) => void = () => {}
      vi.stubGlobal('fetch', vi.fn().mockReturnValue(new Promise((resolve) => (reply = resolve))))
      const { user, display } = setup()
      await user.keyboard('5+2={Escape}')

      await act(async () => reply(ok('7')))

      expect(display()).toBe('0')
      expect(expressionLine()).toBe('')
    })
  })

  describe('editing', () => {
    it.each([
      ['the Delete button', 'Delete', '12'],
      ['the Clear all button', 'Clear all', '0'],
    ])('applies %s', async (_, name, shown) => {
      const { user, display } = setup()
      await user.keyboard('123')

      await user.click(button(name))

      expect(display()).toBe(shown)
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
  })

  describe('keyboard input', () => {
    it.each([
      ['12.,03', '12.03'],
      ['05', '5'],
      ['5x-3', '5×(−3)'],
    ])('shows %j as %j', async (typed, shown) => {
      const { user, display } = setup()

      await user.keyboard(typed)

      expect(display()).toBe(shown)
    })

    it('continues a number started with a button that still has focus', async () => {
      const { user, display } = setup()
      await user.click(button('4'))

      await user.keyboard('2')

      expect(display()).toBe('42')
    })
  })

  describe('ignored input', () => {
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
})
