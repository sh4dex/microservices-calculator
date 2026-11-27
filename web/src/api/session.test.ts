import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const stubFetch = (fetch = vi.fn().mockResolvedValue(new Response(null, { status: 201 }))) => {
  vi.stubGlobal('fetch', fetch)
  return fetch
}

/** A fresh copy of the module, as after a page load. */
const load = () => import('./session')

describe('openSession', () => {
  beforeEach(() => vi.resetModules())
  afterEach(() => vi.unstubAllGlobals())

  it('posts to the session service', async () => {
    const fetch = stubFetch()
    const { openSession } = await load()

    await openSession()

    const [url, options] = fetch.mock.calls[0]
    expect(url).toBe('/api/sessions')
    expect(options).toMatchObject({ method: 'POST' })
  })

  it('asks once however often it is called', async () => {
    const fetch = stubFetch()
    const { openSession } = await load()

    await Promise.all([openSession(), openSession()])
    await openSession()

    expect(fetch).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['the request fails', vi.fn().mockRejectedValue(new TypeError('offline'))],
    ['the service is down', vi.fn().mockResolvedValue(new Response('', { status: 503 }))],
  ])('resolves when %s', async (_, fetch) => {
    stubFetch(fetch)
    const { openSession } = await load()

    await expect(openSession()).resolves.toBeUndefined()
  })
})

describe('renewSession', () => {
  beforeEach(() => vi.resetModules())
  afterEach(() => vi.unstubAllGlobals())

  it('asks for another session, which openSession then shares', async () => {
    const fetch = stubFetch()
    const { openSession, renewSession } = await load()
    await openSession()

    await renewSession()
    await openSession()

    expect(fetch).toHaveBeenCalledTimes(2)
  })

  it('asks once for requests that expire together', async () => {
    const fetch = stubFetch()
    const { renewSession } = await load()

    await Promise.all([renewSession(), renewSession()])

    expect(fetch).toHaveBeenCalledTimes(1)
  })
})
