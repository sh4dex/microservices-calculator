import { useEffect } from 'react'
import { fromKeyboard, type CalcKey } from '../calculator/keys'

/** Sends calculator keys typed anywhere on the page to onKey. */
export function useKeyboard(onKey: (key: CalcKey) => void) {
  useEffect(() => {
    const listener = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return
      const key = fromKeyboard(event.key)
      if (key === null) return
      event.preventDefault()
      onKey(key)
    }
    window.addEventListener('keydown', listener)
    return () => window.removeEventListener('keydown', listener)
  }, [onKey])
}
