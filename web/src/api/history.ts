import { withSession } from './session'

export interface HistoryEntry {
  id: string
  expression: string
  result: string
  at: string
}

export type HistoryOutcome = { entries: HistoryEntry[] } | { error: string }

const unavailable: HistoryOutcome = { error: 'Service unavailable' }

/** The calculations of this session, newest first. Never rejects. */
export async function fetchHistory(): Promise<HistoryOutcome> {
  try {
    const response = await withSession(() =>
      fetch('/api/history', { signal: AbortSignal.timeout(5000) }),
    )
    const body = await response.json()
    return response.ok && Array.isArray(body?.entries) ? { entries: body.entries } : unavailable
  } catch {
    return unavailable
  }
}

/** Removes this session's calculations. Never rejects. */
export async function clearHistory(): Promise<HistoryOutcome> {
  try {
    const response = await withSession(() =>
      fetch('/api/history', { method: 'DELETE', signal: AbortSignal.timeout(5000) }),
    )
    return response.ok ? { entries: [] } : unavailable
  } catch {
    return unavailable
  }
}
