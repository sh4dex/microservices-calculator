import { afterEach, describe, expect, it, vi } from 'vitest'
import { clearHistory, fetchHistory } from './history'

const entry = { id: 'a', expression: '5+5', result: '10', at: '2026-11-27T10:00:00Z' }
const ok = () => new Response(JSON.stringify({ entries: [entry] }))

/** Answers history requests in turn and sessions apart; returns the URLs asked. */
const answerInTurn = (...answers: Response[]) => {
  const asked: string[] = []
  vi.stubGlobal('fetch', async (url: string) => {
    asked.push(url)
    return url === '/api/sessions' ? new Response(null, { status: 201 }) : answers.shift()!
  })
  return asked
}

describe('fetchHistory', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('returns the entries of the session', async () => {
    const asked = answerInTurn(ok())

    const outcome = await fetchHistory()

    expect(outcome).toEqual({ entries: [entry] })
    expect(asked).toEqual(['/api/history'])
  })

  it('opens a new session and asks again once when it has expired', async () => {
    const asked = answerInTurn(new Response('{}', { status: 401 }), ok())

    const outcome = await fetchHistory()

    expect(outcome).toEqual({ entries: [entry] })
    expect(asked).toEqual(['/api/history', '/api/sessions', '/api/history'])
  })

  it.each([
    ['a gateway page', new Response('<html>', { status: 502 })],
    ['an error', new Response('{"error":{"code":"INTERNAL"}}', { status: 500 })],
    ['a body without entries', new Response('{}')],
    ['a null body', new Response('null')],
  ])('reports the service as unavailable on %s', async (_, response) => {
    answerInTurn(response)

    const outcome = await fetchHistory()

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })

  it('reports the service as unavailable when the request fails', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('offline')))

    const outcome = await fetchHistory()

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })
})

describe('clearHistory', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('deletes the history of the session', async () => {
    const fetch = vi.fn().mockResolvedValue(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetch)

    const outcome = await clearHistory()

    expect(outcome).toEqual({ entries: [] })
    expect(fetch.mock.calls[0]).toMatchObject(['/api/history', { method: 'DELETE' }])
  })

  it('opens a new session and tries once more when it has expired', async () => {
    const asked = answerInTurn(new Response('{}', { status: 401 }), new Response(null, { status: 204 }))

    const outcome = await clearHistory()

    expect(outcome).toEqual({ entries: [] })
    expect(asked).toEqual(['/api/history', '/api/sessions', '/api/history'])
  })

  it.each([
    ['an error status', () => Promise.resolve(new Response('', { status: 503 }))],
    ['a failed request', () => Promise.reject(new TypeError('offline'))],
  ])('reports the service as unavailable on %s', async (_, answer) => {
    vi.stubGlobal('fetch', vi.fn().mockImplementation(answer))

    const outcome = await clearHistory()

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })
})
