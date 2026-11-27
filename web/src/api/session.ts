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
