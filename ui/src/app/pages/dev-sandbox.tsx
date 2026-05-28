import { useState } from 'react'
import { Navigate } from 'react-router'

import { BarcodeScanButton, PhotoUploader } from '@/components/shared'

export default function DevSandbox() {
  if (!import.meta.env.DEV) {
    return <Navigate to="/login" replace />
  }

  const [scanResult, setScanResult] = useState('')
  const [selectedFiles, setSelectedFiles] = useState<File[]>([])

  return (
    <main className="min-h-dvh bg-background px-6 py-10 text-foreground">
      <div className="mx-auto flex w-full max-w-5xl flex-col gap-8">
        <header className="space-y-3">
          <p className="text-sm font-semibold uppercase tracking-[0.2em] text-primary">
            Dev-only harness
          </p>
          <div className="space-y-2">
            <h1 className="text-4xl font-semibold tracking-tight">Scanner and camera widgets</h1>
            <p className="max-w-3xl text-base text-muted-foreground">
              This page exists only in development builds so shared form widgets can be exercised
              without wiring a feature flow first.
            </p>
          </div>
        </header>

        <section className="grid gap-6 lg:grid-cols-[1.05fr_0.95fr]">
          <article className="rounded-3xl border bg-card p-6 shadow-sm">
            <div className="space-y-2">
              <h2 className="text-2xl font-semibold">BarcodeScanButton</h2>
              <p className="text-sm text-muted-foreground">
                Native <code>BarcodeDetector</code> is used when present. If it is unavailable, the
                dialog will load the ZXing fallback only after you open the scanner.
              </p>
            </div>

            <div className="mt-6 flex flex-col gap-4">
              <BarcodeScanButton
                onScan={setScanResult}
                buttonLabel="Open scanner"
                dialogTitle="Scan a product code"
                dialogDescription="Use the rear camera when possible, or type the code manually."
              />
              <div
                className="rounded-2xl border border-dashed border-border bg-muted/20 px-4 py-3"
                data-testid="scan-result"
              >
                <p className="text-xs font-medium uppercase tracking-[0.16em] text-muted-foreground">
                  Last resolved code
                </p>
                <p className="mt-1 text-lg font-semibold">
                  {scanResult || 'No code scanned yet'}
                </p>
              </div>
            </div>
          </article>

          <article className="rounded-3xl border bg-card p-6 shadow-sm">
            <div className="space-y-2">
              <h2 className="text-2xl font-semibold">PhotoUploader</h2>
              <p className="text-sm text-muted-foreground">
                Preview ordering is part of the component contract, so the first file is always the
                primary photo that downstream forms should submit first.
              </p>
            </div>

            <div className="mt-6 space-y-4">
              <PhotoUploader value={selectedFiles} onChange={setSelectedFiles} maxFiles={5} />
              <div
                className="rounded-2xl border border-dashed border-border bg-muted/20 px-4 py-3"
                data-testid="selected-order"
              >
                <p className="text-xs font-medium uppercase tracking-[0.16em] text-muted-foreground">
                  Current file order
                </p>
                <ol className="mt-2 space-y-1 text-sm text-foreground">
                  {selectedFiles.length > 0 ? (
                    selectedFiles.map((file, index) => (
                      <li key={`${file.name}-${file.lastModified}`}>
                        {index + 1}. {file.name}
                      </li>
                    ))
                  ) : (
                    <li className="text-muted-foreground">No photos selected yet</li>
                  )}
                </ol>
              </div>
            </div>
          </article>
        </section>
      </div>
    </main>
  )
}
