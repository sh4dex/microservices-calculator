import { useEffect } from 'react'
import { openSession } from './api/session'
import { Calculator } from './components/Calculator'

function App() {
  useEffect(() => {
    void openSession()
  }, [])

  return (
    <main>
      <Calculator />
    </main>
  )
}

export default App
