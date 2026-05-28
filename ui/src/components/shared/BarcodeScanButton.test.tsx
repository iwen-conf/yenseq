import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { BarcodeScanButton } from './BarcodeScanButton'

const decodeFromVideoElement = vi.fn()

vi.mock('@zxing/browser', () => ({
  BrowserMultiFormatReader: class {
    decodeFromVideoElement = decodeFromVideoElement
  },
}))

function createMockStream() {
  const stop = vi.fn()
  const track = {
    stop,
  } as unknown as MediaStreamTrack

  const stream = {
    getTracks: () => [track],
  } as unknown as MediaStream

  return { stop, stream }
}

describe('BarcodeScanButton', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    decodeFromVideoElement.mockReset()
    Object.defineProperty(HTMLMediaElement.prototype, 'play', {
      configurable: true,
      value: vi.fn().mockResolvedValue(undefined),
    })
    Object.defineProperty(HTMLMediaElement.prototype, 'pause', {
      configurable: true,
      value: vi.fn(),
    })
    Object.defineProperty(HTMLMediaElement.prototype, 'readyState', {
      configurable: true,
      get: () => HTMLMediaElement.HAVE_ENOUGH_DATA,
    })
  })

  it('shows a recoverable permission-denied state and supports manual entry', async () => {
    const getUserMedia = vi.fn().mockRejectedValue(new DOMException('denied', 'NotAllowedError'))
    Object.defineProperty(navigator, 'mediaDevices', {
      configurable: true,
      value: { getUserMedia },
    })

    const onScan = vi.fn()
    render(<BarcodeScanButton onScan={onScan} />)

    await userEvent.click(screen.getByRole('button', { name: 'Scan barcode' }))

    await screen.findByText(/Camera permission was denied/i)
    await userEvent.type(screen.getByPlaceholderText('Enter a barcode manually'), 'MANUAL-42')
    await userEvent.click(screen.getByRole('button', { name: 'Use this code' }))

    await waitFor(() => expect(onScan).toHaveBeenCalledWith('MANUAL-42'))
  })

  it('resolves a native BarcodeDetector scan and stops tracks when the dialog closes', async () => {
    const { stop, stream } = createMockStream()
    const getUserMedia = vi.fn().mockResolvedValue(stream)
    Object.defineProperty(navigator, 'mediaDevices', {
      configurable: true,
      value: { getUserMedia },
    })

    const detect = vi.fn().mockResolvedValue([{ rawValue: 'NATIVE-001' }])
    Object.defineProperty(globalThis, 'BarcodeDetector', {
      configurable: true,
      value: class {
        static async getSupportedFormats() {
          return ['qr_code', 'ean_13', 'code_128']
        }

        detect = detect
      },
    })

    const onScan = vi.fn()
    render(<BarcodeScanButton onScan={onScan} />)

    await userEvent.click(screen.getByRole('button', { name: 'Scan barcode' }))

    await waitFor(() => expect(onScan).toHaveBeenCalledWith('NATIVE-001'))
    expect(stop).toHaveBeenCalled()
  })

  it('loads the ZXing fallback only when BarcodeDetector is unavailable', async () => {
    const { stop, stream } = createMockStream()
    const getUserMedia = vi.fn().mockResolvedValue(stream)
    Object.defineProperty(navigator, 'mediaDevices', {
      configurable: true,
      value: { getUserMedia },
    })

    Object.defineProperty(globalThis, 'BarcodeDetector', {
      configurable: true,
      value: undefined,
    })

    decodeFromVideoElement.mockImplementation(async (_video, callback) => {
      callback(
        {
          getText: () => 'FALLBACK-900',
        },
        undefined,
        { stop: vi.fn() },
      )

      return {
        stop: vi.fn(),
      }
    })

    const onScan = vi.fn()
    render(<BarcodeScanButton onScan={onScan} />)

    await userEvent.click(screen.getByRole('button', { name: 'Scan barcode' }))

    await waitFor(() => expect(onScan).toHaveBeenCalledWith('FALLBACK-900'))
    expect(decodeFromVideoElement).toHaveBeenCalled()
    expect(stop).toHaveBeenCalled()
  })
})
