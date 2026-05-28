/// <reference types="vite/client" />

interface DetectedBarcode {
  rawValue?: string
  format?: string
}

interface BarcodeDetectorOptions {
  formats?: string[]
}

declare class BarcodeDetector {
  constructor(options?: BarcodeDetectorOptions)
  detect(source: ImageBitmapSource): Promise<DetectedBarcode[]>
  static getSupportedFormats(): Promise<string[]>
}

interface Window {
  webkitAudioContext?: typeof AudioContext
  __scannerProbe?: {
    stopCount: number
  }
}
