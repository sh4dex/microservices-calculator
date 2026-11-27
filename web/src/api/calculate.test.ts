import { afterEach, describe, expect, it, vi } from 'vitest'
import { calculate } from './calculate'

const respondWith = (status: number, body: string) => {
  const fetch = vi.fn().mockResolvedValue(new Response(body, { status }))
  vi.stubGlobal('fetch', fetch)
  return fetch
}

describe('calculate', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('posts the expression as JSON', async () => {
    const fetch = respondWith(200, '{"result":"3"}')

    await calculate('1+2')

    const [url, options] = fetch.mock.calls[0]
    expect(url).toBe('/api/calculations')
    expect(options).toMatchObject({
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{"expression":"1+2"}',
    })
  })

  it('returns the result', async () => {
    respondWith(200, '{"result":"3"}')

    const outcome = await calculate('1+2')

    expect(outcome).toEqual({ result: '3' })
  })

  it('returns the message of an error answer', async () => {
    respondWith(422, '{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"}}')

    const outcome = await calculate('5/0')

    expect(outcome).toEqual({ error: 'Cannot divide by zero' })
  })

  it.each([
    ['a gateway page', 502, '<html>Bad gateway</html>'],
    ['a success without a result', 200, '{}'],
    ['an error without a message', 500, '{}'],
    ['a null body', 200, 'null'],
  ])('reports the service as unavailable on %s', async (_, status, body) => {
    respondWith(status, body)

    const outcome = await calculate('1+2')

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })

  it.each([502, 503, 504])('reports the service as unavailable on status %i', async (status) => {
    respondWith(status, '{"error":{"code":"DEPENDENCY_UNAVAILABLE","message":"A dependency is unavailable"}}')

    const outcome = await calculate('1+2')

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })

  describe('with an expired session', () => {
    const expired = () =>
      new Response('{"error":{"code":"SESSION_EXPIRED","message":"Your session has expired"}}', { status: 401 })

    /** Answers calculations in turn and sessions apart; returns the URLs asked. */
    const answerInTurn = (...answers: Response[]) => {
      const asked: string[] = []
      vi.stubGlobal('fetch', async (url: string) => {
        asked.push(url)
        return url === '/api/sessions' ? new Response(null, { status: 201 }) : answers.shift()!
      })
      return asked
    }

    it('opens a new session and sends the expression again', async () => {
      const asked = answerInTurn(expired(), new Response('{"result":"3"}'))

      const outcome = await calculate('1+2')

      expect(outcome).toEqual({ result: '3' })
      expect(asked).toEqual(['/api/calculations', '/api/sessions', '/api/calculations'])
    })

    it('retries only once', async () => {
      const asked = answerInTurn(expired(), expired())

      const outcome = await calculate('1+2')

      expect(outcome).toEqual({ error: 'Your session has expired' })
      expect(asked).toHaveLength(3)
    })
  })

  it('reports the service as unavailable when the request fails', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('offline')))

    const outcome = await calculate('1+2')

    expect(outcome).toEqual({ error: 'Service unavailable' })
  })
})
