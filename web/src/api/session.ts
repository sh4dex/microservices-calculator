const TIMEOUT_MS = 5000

let opened: Promise<void> | undefined

/**
 * Asks for an anonymous session, once per page load: the answer is only its cookie.
 * Never rejects.
 */
export function openSession(): Promise<void> {
  opened ??= fetch('/api/sessions', { method: 'POST', signal: AbortSignal.timeout(TIMEOUT_MS) }).then(
    () => {},
    // A failure is not shown: calculating works without a session.
    () => {},
  )
  return opened
}

let renewal: Promise<void> | undefined

/** Replaces an expired session. Callers that expire together share one request. */
export function renewSession(): Promise<void> {
  renewal ??= (async () => {
    opened = undefined
    await openSession()
    renewal = undefined
  })()
  return renewal
}

/** Sends a request that needs a session; an expired one is replaced and it is sent once more. */
export async function withSession(send: () => Promise<Response>): Promise<Response> {
  const response = await send()
  if (response.status !== 401) return response
  await renewSession()
  return send()
}
