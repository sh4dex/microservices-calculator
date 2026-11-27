import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createElement, StrictMode } from 'react'
import App from '../App'

export type User = ReturnType<typeof userEvent.setup>

/** Renders the app in StrictMode, as main.tsx does: it exposes double-registered listeners. */
export const setup = () => {
  render(createElement(StrictMode, null, createElement(App)))
  return {
    user: userEvent.setup(),
    display: () => screen.getByRole('status', { name: 'Display' }).textContent,
  }
}

export const button = (name: string) => screen.getByRole('button', { name })
