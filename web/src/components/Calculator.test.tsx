import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { describe, expect, it } from 'vitest'
import App from '../App'

// StrictMode as in main.tsx: it exposes double-registered listeners.
const setup = () => {
  render(
    <StrictMode>
      <App />
    </StrictMode>,
  )
  return {
    user: userEvent.setup(),
    display: () => screen.getByRole('status', { name: 'Display' }).textContent,
  }
}
const button = (name: string) => screen.getByRole('button', { name })

describe('Calculator', () => {
  it('starts at 0', () => {
    expect(setup().display()).toBe('0')
  })

  it('enters a number with the buttons', async () => {
    const { user, display } = setup()
    for (const name of ['1', '2', 'Decimal point', 'Decimal point', '0', '3']) {
      await user.click(button(name))
    }
    expect(display()).toBe('12.03')
  })

  it('enters the same number with the keyboard', async () => {
    const { user, display } = setup()
    await user.keyboard('12.,03')
    expect(display()).toBe('12.03')
  })

  it('offers a button for every digit', async () => {
    const { user, display } = setup()
    for (const digit of '1234567890') await user.click(button(digit))
    expect(display()).toBe('1234567890')
  })

  it('drops a leading zero typed before a number: 05 shows 5', async () => {
    const { user, display } = setup()
    await user.keyboard('05')
    expect(display()).toBe('5')
  })

  it('drops a leading zero clicked before a number: 05 shows 5', async () => {
    const { user, display } = setup()
    await user.click(button('0'))
    await user.click(button('5'))
    expect(display()).toBe('5')
  })

  it('mixes buttons and keyboard, with a button focused', async () => {
    const { user, display } = setup()
    await user.click(button('4'))
    await user.keyboard('2')
    expect(display()).toBe('42')
  })

  it('ignores letters, other keys and paste', async () => {
    const { user, display } = setup()
    await user.keyboard('abc xyz{Tab}{Escape}')
    await user.paste('999')
    expect(display()).toBe('0')
  })

  it.each(['ctrlKey', 'metaKey', 'altKey'])('leaves %s shortcuts to the browser', (modifier) => {
    const { display } = setup()
    const handled = !fireEvent.keyDown(window, { key: '1', [modifier]: true })
    expect(handled).toBe(false)
    expect(display()).toBe('0')
  })

  it('prevents the browser default only for calculator keys', () => {
    setup()
    expect(fireEvent.keyDown(window, { key: ',' })).toBe(false)
    expect(fireEvent.keyDown(window, { key: 'a' })).toBe(true)
  })
})
