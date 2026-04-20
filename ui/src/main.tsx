import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@/styles/globals.css'

const root = document.getElementById('root')
if (!root) throw new Error('#root not found')

createRoot(root).render(
  <StrictMode>
    <main className="flex min-h-screen items-center justify-center text-lg">
      cloudpsi ui · M0 scaffold
    </main>
  </StrictMode>,
)
