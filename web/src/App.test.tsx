import { act, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

/** Renders a freshly loaded app, as one page load does. */
const loadPage = async () => {
  const { setup } = await import('./components/Calculator.test-helpers')
  const page = setup()
  await act(async () => {})
  return page
}

describe('App session', () => {
  // The app remembers that it asked, so every test needs its own copy of the modules.
  beforeEach(() => vi.resetModules())
  afterEach(() => vi.unstubAllGlobals())

  it('opens exactly one session per page load under StrictMode', async () => {
    const fetch = vi.fn().mockResolvedValue(new Response(null, { status: 201 }))
    vi.stubGlobal('fetch', fetch)

    await loadPage()

    expect(fetch.mock.calls).toEqual([['/api/sessions', expect.objectContaining({ method: 'POST' })]])
  })

  it('shows nothing and stays usable when no session can be opened', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('offline')))
    const { user, display } = await loadPage()

    await user.keyboard('5+2')

    expect(screen.getByRole('alert').textContent).toBe('')
    expect(display()).toBe('5+2')
  })
})
