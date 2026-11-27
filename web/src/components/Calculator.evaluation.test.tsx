import { act, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { button, setup, type User } from './Calculator.test-helpers'

const message = () => screen.getByRole('alert').textContent
const expressionLine = () => document.querySelector('.expression')?.textContent

const ok = (result: string) => new Response(JSON.stringify({ result }))
const divisionByZero = () =>
  new Response('{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"}}', {
    status: 422,
  })

/**
 * Replaces fetch until the end of the test. The returned mock sees only calculation
 * requests; the session the app opens on load is answered apart.
 */
const stubFetch = (calculations = vi.fn()) => {
  vi.stubGlobal('fetch', (url: string, options: RequestInit) =>
    url === '/api/sessions'
      ? Promise.resolve(new Response(null, { status: 201 }))
      : calculations(url, options),
  )
  return calculations
}

describe('Calculator evaluation', () => {
  afterEach(() => vi.unstubAllGlobals())

  describe('invalid input', () => {
    it.each([
      ['the Equals button', async (user: User) => user.click(button('Equals'))],
      ['the Enter key', async (user: User) => user.keyboard('{Enter}')],
      ['the = key', async (user: User) => user.keyboard('=')],
    ])('shows an alert and sends no request on %s', async (_, press) => {
      const fetch = stubFetch()
      const { user, display } = setup()
      await user.keyboard('5x')

      await press(user)

      expect(message()).toBe('Invalid format')
      expect(display()).toBe('5×')
      expect(fetch).not.toHaveBeenCalled()
    })

    it('removes the alert on the next key', async () => {
      const { user, display } = setup()
      await user.keyboard('7+=')

      await user.keyboard('3')

      expect(message()).toBe('')
      expect(display()).toBe('7+3')
    })
  })

  describe('result', () => {
    it('is shown below the expression', async () => {
      stubFetch(vi.fn().mockResolvedValue(ok('-30')))
      const { user, display } = setup()

      await user.keyboard('(5-8)*10=')

      await waitFor(() => expect(display()).toBe('−30'))
      expect(expressionLine()).toBe('(5−8)×10')
    })

    it('is formatted, while the full value is kept for the next calculation', async () => {
      stubFetch(vi.fn().mockResolvedValue(ok('0.33333333333333333333')))
      const { user, display } = setup()
      await user.keyboard('1/3=')
      await waitFor(() => expect(display()).toBe('0.3333333333333333'))

      await user.keyboard('*')

      expect(display()).toBe('0.33333333333333333333×')
    })

    it('has its missing parentheses closed in the expression line', async () => {
      stubFetch(vi.fn().mockResolvedValue(ok('7')))
      const { user } = setup()

      await user.keyboard('((5+2{Enter}')

      await waitFor(() => expect(expressionLine()).toBe('((5+2))'))
    })

    it('gives way to the continued expression', async () => {
      stubFetch(vi.fn().mockResolvedValue(ok('-30')))
      const { user, display } = setup()
      await user.keyboard('(5-8)*10=')
      await waitFor(() => expect(display()).toBe('−30'))

      await user.keyboard('+5')

      expect(display()).toBe('(−30)+5')
      expect(expressionLine()).toBe('')
    })
  })

  describe('failure', () => {
    it('shows the error of the service and keeps the expression', async () => {
      stubFetch(vi.fn().mockResolvedValue(divisionByZero()))
      const { user, display } = setup()

      await user.keyboard('5/0=')

      await waitFor(() => expect(message()).toBe('Cannot divide by zero'))
      expect(display()).toBe('5÷0')
    })

    it('keeps the expression while offline and sends it again on equals', async () => {
      const fetch = stubFetch(
        vi.fn().mockRejectedValueOnce(new TypeError('offline')).mockResolvedValue(ok('7')),
      )
      const { user, display } = setup()
      await user.keyboard('5+2=')
      await waitFor(() => expect(message()).toBe('Service unavailable'))
      expect(display()).toBe('5+2')

      await user.keyboard('=')

      await waitFor(() => expect(display()).toBe('7'))
      expect(fetch).toHaveBeenCalledTimes(2)
    })
  })

  describe('request in flight', () => {
    it('is sent once for a double equals', async () => {
      const fetch = stubFetch(vi.fn().mockReturnValue(new Promise(() => {})))
      const { user } = setup()

      await user.keyboard('5+2==')

      expect(fetch).toHaveBeenCalledTimes(1)
    })

    it('ignores a reply that arrives after clear', async () => {
      let reply: (response: Response) => void = () => {}
      stubFetch(vi.fn().mockReturnValue(new Promise((resolve) => (reply = resolve))))
      const { user, display } = setup()
      await user.keyboard('5+2={Escape}')

      await act(async () => reply(ok('7')))

      expect(display()).toBe('0')
      expect(expressionLine()).toBe('')
    })
  })
})
