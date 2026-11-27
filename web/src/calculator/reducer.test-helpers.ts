import { fromKeyboard } from './keys'
import { initialState, reducer } from './reducer'

/** The state after pressing each character as a keyboard key. */
export const stateAfter = (typed: string) =>
  [...typed].reduce((state, char) => {
    const key = fromKeyboard(char)
    return key === null ? state : reducer(state, key)
  }, initialState)

/** The expression shown after typing. */
export const enter = (typed: string) => stateAfter(typed).entry
