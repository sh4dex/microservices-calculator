import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // globals lets React Testing Library clean up the DOM between tests
  test: { environment: 'jsdom', globals: true },
})
