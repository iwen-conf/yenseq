import * as React from 'react'
import {
  CameraIcon,
  CameraOffIcon,
  KeyboardIcon,
  LoaderCircleIcon,
  RefreshCcwIcon,
  ScanLineIcon,
  Volume2Icon,
  VolumeXIcon,
} from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'

const DEFAULT_FORMATS = ['qr_code', 'ean_13', 'code_128']
const NATIVE_SCAN_INTERVAL_MS = 250

type ScanState = 'idle' | 'requesting-permission' | 'scanning' | 'permission-denied' | 'error'

interface BarcodeScanButtonProps {
  onScan: (value: string) => void
  onError?: (error: Error) => void
  className?: string
  buttonLabel?: string
  dialogTitle?: string
  dialogDescription?: string
  formats?: string[]
  manualEntryPlaceholder?: string
  cancelLabel?: string
  defaultMuted?: boolean
  disabled?: boolean
}

export function BarcodeScanButton({
  onScan,
  onError,
  className,
  buttonLabel = 'Scan barcode',
  dialogTitle = 'Scan barcode',
  dialogDescription = 'Point the rear camera at a barcode or QR code, or enter it manually.',
  formats = DEFAULT_FORMATS,
  manualEntryPlaceholder = 'Enter a barcode manually',
  cancelLabel = 'Cancel',
  defaultMuted = false,
  disabled = false,
}: BarcodeScanButtonProps) {
  const [isOpen, setIsOpen] = React.useState(false)
  const [isMuted, setIsMuted] = React.useState(defaultMuted)
  const [isManualEntryOpen, setIsManualEntryOpen] = React.useState(false)
  const [manualValue, setManualValue] = React.useState('')
  const [scanState, setScanState] = React.useState<ScanState>('idle')
  const [scanMessage, setScanMessage] = React.useState<string | null>(null)

  const videoRef = React.useRef<HTMLVideoElement>(null)
  const audioContextRef = React.useRef<AudioContext | null>(null)
  const timeoutRef = React.useRef<number | null>(null)
  const scanSessionRef = React.useRef(0)
  const controlsRef = React.useRef<{ stop: () => void } | null>(null)
  const streamRef = React.useRef<MediaStream | null>(null)

  const clearScheduledScan = React.useCallback(() => {
    if (timeoutRef.current !== null) {
      window.clearTimeout(timeoutRef.current)
      timeoutRef.current = null
    }
  }, [])

  const stopScanner = React.useCallback(() => {
    clearScheduledScan()
    controlsRef.current?.stop()
    controlsRef.current = null

    if (streamRef.current) {
      streamRef.current.getTracks().forEach((track) => track.stop())
      streamRef.current = null
    }

    if (videoRef.current) {
      videoRef.current.pause()
      videoRef.current.srcObject = null
    }
  }, [clearScheduledScan])

  const closeAudioContext = React.useCallback(() => {
    if (!audioContextRef.current) return
    void audioContextRef.current.close().catch(() => undefined)
    audioContextRef.current = null
  }, [])

  const reportError = React.useCallback(
    (error: unknown) => {
      if (error instanceof Error) {
        onError?.(error)
        return
      }
      onError?.(new Error(typeof error === 'string' ? error : 'Unknown scanner error'))
    },
    [onError],
  )

  const playBeep = React.useCallback(async () => {
    if (isMuted) return

    try {
      const AudioContextConstructor = window.AudioContext ?? window.webkitAudioContext
      if (!AudioContextConstructor) return

      const audioContext = audioContextRef.current ?? new AudioContextConstructor()
      audioContextRef.current = audioContext

      if (audioContext.state === 'suspended') {
        await audioContext.resume().catch(() => undefined)
      }

      const oscillator = audioContext.createOscillator()
      const gainNode = audioContext.createGain()
      oscillator.connect(gainNode)
      gainNode.connect(audioContext.destination)
      oscillator.type = 'sine'
      oscillator.frequency.value = 987
      gainNode.gain.setValueAtTime(0.0001, audioContext.currentTime)
      gainNode.gain.exponentialRampToValueAtTime(0.08, audioContext.currentTime + 0.01)
      gainNode.gain.exponentialRampToValueAtTime(0.0001, audioContext.currentTime + 0.12)
      oscillator.start(audioContext.currentTime)
      oscillator.stop(audioContext.currentTime + 0.13)
      oscillator.onended = () => {
        oscillator.disconnect()
        gainNode.disconnect()
      }
    } catch {
      // Ignore audio failures on browsers that restrict Web Audio.
    }
  }, [isMuted])

  const resolveValue = React.useCallback(
    async (value: string, shouldBeep = true) => {
      const trimmed = value.trim()
      if (!trimmed) return

      scanSessionRef.current += 1
      stopScanner()
      if (shouldBeep) {
        await playBeep()
      }
      setIsOpen(false)
      setIsManualEntryOpen(false)
      setManualValue('')
      setScanMessage(null)
      setScanState('idle')
      onScan(trimmed)
    },
    [onScan, playBeep, stopScanner],
  )

  const createDetector = React.useCallback(async () => {
    if (typeof BarcodeDetector === 'undefined') return null

    if (typeof BarcodeDetector.getSupportedFormats !== 'function') {
      return new BarcodeDetector({ formats })
    }

    try {
      const supportedFormats = await BarcodeDetector.getSupportedFormats()
      const detectedFormats = formats.filter((format) => supportedFormats.includes(format))
      if (detectedFormats.length > 0) {
        return new BarcodeDetector({ formats: detectedFormats })
      }
      return new BarcodeDetector()
    } catch {
      return new BarcodeDetector({ formats })
    }
  }, [formats])

  const startNativeScan = React.useCallback(
    async (sessionId: number) => {
      const detector = await createDetector()
      if (!detector || sessionId !== scanSessionRef.current) return

      const tick = async () => {
        if (sessionId !== scanSessionRef.current) return

        const video = videoRef.current
        if (!video) return

        if (video.readyState < HTMLMediaElement.HAVE_CURRENT_DATA) {
          timeoutRef.current = window.setTimeout(() => {
            void tick()
          }, NATIVE_SCAN_INTERVAL_MS)
          return
        }

        try {
          const detections = await detector.detect(video)
          const match = detections.find(
            (detectedBarcode) =>
              typeof detectedBarcode.rawValue === 'string' && detectedBarcode.rawValue.trim().length > 0,
          )

          if (match?.rawValue) {
            await resolveValue(match.rawValue)
            return
          }
        } catch (error) {
          reportError(error)
          setScanState('error')
          setScanMessage('Native barcode detection failed. Retry the camera or enter the code manually.')
          return
        }

        timeoutRef.current = window.setTimeout(() => {
          void tick()
        }, NATIVE_SCAN_INTERVAL_MS)
      }

      await tick()
    },
    [createDetector, reportError, resolveValue],
  )

  const startFallbackScan = React.useCallback(
    async (sessionId: number) => {
      const video = videoRef.current
      if (!video) return

      const { BrowserMultiFormatReader } = await import('@zxing/browser')
      if (sessionId !== scanSessionRef.current) return

      const reader = new BrowserMultiFormatReader()
      const controls = await reader.decodeFromVideoElement(video, (result, error, activeControls) => {
        if (sessionId !== scanSessionRef.current) {
          activeControls.stop()
          return
        }

        if (result) {
          activeControls.stop()
          void resolveValue(result.getText())
          return
        }

        if (error && error.name !== 'NotFoundException') {
          reportError(error)
        }
      })

      if (sessionId !== scanSessionRef.current) {
        controls.stop()
        return
      }

      controlsRef.current = controls
    },
    [reportError, resolveValue],
  )

  const startScan = React.useCallback(async () => {
    const sessionId = scanSessionRef.current + 1
    scanSessionRef.current = sessionId
    stopScanner()
    setIsManualEntryOpen(false)
    setManualValue('')
    setScanMessage(null)
    setScanState('requesting-permission')

    if (!navigator.mediaDevices?.getUserMedia) {
      setScanState('error')
      setScanMessage('This browser does not expose camera access APIs. Enter the code manually instead.')
      return
    }

    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        audio: false,
        video: {
          facingMode: {
            ideal: 'environment',
          },
        },
      })

      if (sessionId !== scanSessionRef.current) {
        stream.getTracks().forEach((track) => track.stop())
        return
      }

      streamRef.current = stream

      const video = videoRef.current
      if (!video) {
        stream.getTracks().forEach((track) => track.stop())
        return
      }

      video.srcObject = stream
      video.playsInline = true
      video.muted = true
      await video.play()

      if (sessionId !== scanSessionRef.current) {
        stream.getTracks().forEach((track) => track.stop())
        return
      }

      setScanState('scanning')
      if (typeof BarcodeDetector !== 'undefined') {
        await startNativeScan(sessionId)
        return
      }

      await startFallbackScan(sessionId)
    } catch (error) {
      reportError(error)
      setIsManualEntryOpen(true)

      if (
        error instanceof DOMException &&
        ['NotAllowedError', 'PermissionDeniedError', 'SecurityError'].includes(error.name)
      ) {
        setScanState('permission-denied')
        setScanMessage('Camera permission was denied. Retry after granting access, or enter the code manually.')
        return
      }

      setScanState('error')
      setScanMessage('We could not start the camera. Close any other app using it, then retry or type the code.')
    }
  }, [reportError, startFallbackScan, startNativeScan, stopScanner])

  const handleManualSubmit = React.useCallback(
    async (event: React.FormEvent<HTMLFormElement>) => {
      event.preventDefault()
      await resolveValue(manualValue, false)
    },
    [manualValue, resolveValue],
  )

  React.useEffect(() => {
    if (isOpen) {
      void startScan()
      return () => {
        scanSessionRef.current += 1
        stopScanner()
      }
    }

    scanSessionRef.current += 1
    stopScanner()
    setScanState('idle')
    setIsManualEntryOpen(false)
    setManualValue('')
    setScanMessage(null)
    return undefined
  }, [isOpen, startScan, stopScanner])

  React.useEffect(() => {
    return () => {
      scanSessionRef.current += 1
      stopScanner()
      closeAudioContext()
    }
  }, [closeAudioContext, stopScanner])

  const showCameraError = scanState === 'permission-denied' || scanState === 'error'
  const showSpinner = scanState === 'requesting-permission'

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" className={className} disabled={disabled}>
          <ScanLineIcon className="size-4" />
          {buttonLabel}
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{dialogTitle}</DialogTitle>
          <DialogDescription>{dialogDescription}</DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="relative overflow-hidden rounded-xl border border-border bg-muted/40">
            <div className="aspect-square w-full">
              {showCameraError ? (
                <div className="flex h-full flex-col items-center justify-center gap-3 px-6 text-center">
                  <CameraOffIcon className="size-10 text-muted-foreground" aria-hidden="true" />
                  <p className="max-w-sm text-sm text-muted-foreground">{scanMessage}</p>
                </div>
              ) : (
                <video
                  ref={videoRef}
                  className="h-full w-full object-cover"
                  muted
                  playsInline
                />
              )}
            </div>

            {scanState === 'scanning' ? (
              <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
                <div className="relative h-1/2 w-2/3 rounded-2xl border-2 border-primary/70 shadow-[0_0_0_9999px_rgba(0,0,0,0.18)]">
                  <span className="absolute inset-x-4 top-1/2 h-px -translate-y-1/2 bg-primary/80" />
                </div>
              </div>
            ) : null}

            {showSpinner ? (
              <div className="absolute inset-0 flex items-center justify-center bg-background/80">
                <div className="inline-flex items-center gap-2 rounded-full border bg-background px-4 py-2 text-sm text-muted-foreground shadow-sm">
                  <LoaderCircleIcon className="size-4 animate-spin" aria-hidden="true" />
                  Requesting camera access...
                </div>
              </div>
            ) : null}
          </div>

          {scanState === 'scanning' ? (
            <p className="text-sm text-muted-foreground">
              Keep the code centered and hold steady for automatic detection.
            </p>
          ) : null}

          {scanMessage && !showCameraError ? (
            <p
              role="alert"
              className="rounded-md border border-border bg-muted/50 px-3 py-2 text-sm text-muted-foreground"
            >
              {scanMessage}
            </p>
          ) : null}

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="outline" onClick={() => void startScan()}>
              <RefreshCcwIcon className="size-4" />
              Retry camera
            </Button>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setIsManualEntryOpen((open) => !open)}
            >
              <KeyboardIcon className="size-4" />
              {isManualEntryOpen ? 'Hide manual entry' : 'Enter code manually'}
            </Button>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setIsMuted((muted) => !muted)}
              aria-pressed={isMuted}
            >
              {isMuted ? <VolumeXIcon className="size-4" /> : <Volume2Icon className="size-4" />}
              {isMuted ? 'Sound off' : 'Sound on'}
            </Button>
          </div>

          {isManualEntryOpen ? (
            <form className="space-y-2 rounded-xl border bg-background p-4" onSubmit={handleManualSubmit}>
              <label className="space-y-2 text-sm font-medium text-foreground">
                Manual entry
                <Input
                  autoFocus
                  value={manualValue}
                  onChange={(event) => setManualValue(event.target.value)}
                  placeholder={manualEntryPlaceholder}
                />
              </label>
              <div className="flex justify-end">
                <Button type="submit" disabled={manualValue.trim().length === 0}>
                  <CameraIcon className="size-4" />
                  Use this code
                </Button>
              </div>
            </form>
          ) : null}
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => setIsOpen(false)}>
            {cancelLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
