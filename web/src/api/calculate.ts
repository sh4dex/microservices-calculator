import { renewSession } from './session'

export type Outcome = { result: string } | { error: string }

const unavailable: Outcome = { error: 'Service unavailable' }
// The gateway or a dependency is down: its message would mean nothing to the user.
const DOWN = [502, 503, 504]
// "=" is ignored while a request is in flight, so one must never hang.
const TIMEOUT_MS = 5000

const send = (expression: string) =>
  fetch('/api/calculations', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ expression }),
    signal: AbortSignal.timeout(TIMEOUT_MS),
  })

/** Asks the Calculation Service to evaluate an expression. Never rejects. */
export async function calculate(expression: string): Promise<Outcome> {
  try {
    let response = await send(expression)
    // An expired session is replaced and the expression sent once more.
    if (response.status === 401) {
      await renewSession()
      response = await send(expression)
    }
    if (DOWN.includes(response.status)) return unavailable
    const body = await response.json()
    if (response.ok) {
      return typeof body?.result === 'string' ? { result: body.result } : unavailable
    }
    const message = body?.error?.message
    return typeof message === 'string' ? { error: message } : unavailable
  } catch {
    return unavailable
  }
}
