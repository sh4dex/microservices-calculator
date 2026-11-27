import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchHistory } from './history'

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
