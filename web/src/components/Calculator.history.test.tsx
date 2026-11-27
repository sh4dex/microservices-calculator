import { screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { button, setup } from './Calculator.test-helpers'

const entries = [
  { id: 'b', expression: '-5*6', result: '-30', at: '2026-11-27T10:01:00Z' },
  { id: 'a', expression: '1/3', result: '0.33333333333333333333', at: '2026-11-27T10:00:00Z' },
]

const stubHistory = (body: unknown = { entries }, status = 200) =>
  vi.stubGlobal('fetch', async (url: string) =>
    url === '/api/history'
      ? new Response(JSON.stringify(body), { status })
      : new Response(null, { status: 201 }),
  )

const panel = () => screen.queryByRole('region', { name: 'History' })

/** Opens the panel and waits for the buttons of its entries. */
const open = async (user: ReturnType<typeof setup>['user']) => {
  await user.click(button('History'))
  const items = await within(panel()!).findAllByRole('listitem')
  return items.map((item) => within(item).getByRole('button'))
}

describe('Calculator history', () => {
  afterEach(() => vi.unstubAllGlobals())

  describe('panel', () => {
    it('is closed at start', () => {
      setup()

      expect(panel()).toBeNull()
      expect(button('History').getAttribute('aria-expanded')).toBe('false')
    })

    it('opens over the keypad and closes again', async () => {
      stubHistory()
      const { user } = setup()

      await open(user)

      expect(screen.queryByRole('button', { name: 'Equals' })).toBeNull()
      await user.click(button('History'))
      expect(panel()).toBeNull()
      expect(button('Equals')).toBeDefined()
    })

    it('shows each expression and result as the display would, newest first', async () => {
      stubHistory()
      const { user } = setup()

      const shown = await open(user)

      expect(shown.map((item) => [...item.children].map((part) => part.textContent))).toEqual([
        ['−5×6', '−30'],
        ['1÷3', '0.3333333333333333'],
      ])
    })

    it.each([
      ['says when there is none', { entries: [] }, 200, 'No history yet'],
      ['says when it cannot be read', {}, 503, 'Service unavailable'],
    ])('%s', async (_, body, status, text) => {
      stubHistory(body, status)
      const { user } = setup()

      await user.click(button('History'))

      expect(await within(panel()!).findByText(text)).toBeDefined()
    })
  })

  describe('clearing', () => {
    /** Serves the entries and answers DELETE with the given status. */
    const stubClear = (status: number) => {
      const fetch = vi.fn(async (url: string, options?: RequestInit) => {
        if (url !== '/api/history') return new Response(null, { status: 201 })
        if (options?.method === 'DELETE') return new Response(null, { status })
        return new Response(JSON.stringify({ entries }))
      })
      vi.stubGlobal('fetch', fetch)
    }
    const clear = () => screen.queryByRole('button', { name: 'Clear history' })

    it('empties the panel', async () => {
      stubClear(204)
      const { user } = setup()
      await open(user)

      await user.click(clear()!)

      expect(await within(panel()!).findByText('No history yet')).toBeDefined()
      expect(within(panel()!).queryAllByRole('button')).toHaveLength(0)
    })

    it('keeps the list and says why when it fails', async () => {
      stubClear(503)
      const { user } = setup()
      await open(user)

      await user.click(clear()!)

      expect(await within(panel()!).findByText('Service unavailable')).toBeDefined()
      expect(within(panel()!).getByText('−30')).toBeDefined()
    })

    it('is not offered without entries', async () => {
      stubHistory({ entries: [] })
      const { user } = setup()

      await user.click(button('History'))
      await within(panel()!).findByText('No history yet')

      expect(clear()).toBeNull()
    })

    it('does not change the calculator', async () => {
      stubClear(204)
      const { user, display } = setup()
      await user.keyboard('7+')
      await open(user)

      await user.click(clear()!)
      await within(panel()!).findByText('No history yet')

      expect(display()).toBe('7+')
    })
  })

  describe('choosing an entry', () => {
    it('adds its full result to the expression and closes the panel', async () => {
      stubHistory()
      const { user, display } = setup()
      await user.keyboard('7+')
      const shown = await open(user)

      await user.click(shown[1])

      expect(display()).toBe('7+0.33333333333333333333')
      expect(panel()).toBeNull()
    })

    // Enter means "=" on the calculator, but must still activate these buttons.
    it('works with the Enter key', async () => {
      stubHistory()
      const { user, display } = setup()
      const shown = await open(user)
      shown[0].focus()

      await user.keyboard('{Enter}')

      expect(display()).toBe('(−30)')
    })

    it('can be opened with the Enter key', async () => {
      stubHistory()
      const { user } = setup()
      button('History').focus()

      await user.keyboard('{Enter}')

      expect(panel()).not.toBeNull()
    })
  })
})
