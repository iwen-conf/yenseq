import { StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from '@tanstack/react-router'
import '@/styles/globals.css'
import { AppProviders } from '@/app/providers'
import { RootErrorBoundary } from '@/app/error-boundary'
import { BootSplash } from '@/app/suspense-fallback'
import { router } from '@/app/router'

const root = document.getElementById('root')
if (!root) throw new Error('#root not found')

createRoot(root).render(
  <StrictMode>
    <RootErrorBoundary>
      <AppProviders>
        <Suspense fallback={<BootSplash />}>
          <RouterProvider router={router} />
        </Suspense>
      </AppProviders>
    </RootErrorBoundary>
  </StrictMode>,
)
