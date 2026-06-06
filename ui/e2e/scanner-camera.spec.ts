import { expect, test } from '@playwright/test'
import { mockAuthenticatedUser } from './helpers/auth'

test.describe('scanner and camera widgets', () => {
  test('PhotoUploader previews, promotes, and removes images', async ({ page }) => {
    await page.goto('/dev/sandbox')

    await page.getByTestId('photo-upload-input').setInputFiles([
      {
        name: 'front.png',
        mimeType: 'image/png',
        buffer: Buffer.from('front-image'),
      },
      {
        name: 'detail.png',
        mimeType: 'image/png',
        buffer: Buffer.from('detail-image'),
      },
    ])

    await expect(page.getByText('1. front.png')).toBeVisible()
    await expect(page.getByText('2. detail.png')).toBeVisible()

    await page.getByRole('button', { name: 'Make detail.png the primary photo' }).click()
    await expect(page.getByText('1. detail.png')).toBeVisible()
    await expect(page.getByText('2. front.png')).toBeVisible()

    await page.getByRole('button', { name: 'Remove detail.png' }).click()
    await expect(page.getByText('1. front.png')).toBeVisible()
  })

  test('BarcodeScanButton recovers from permission denial with manual entry', async ({ page }) => {
    await page.addInitScript(() => {
      Object.defineProperty(navigator, 'mediaDevices', {
        configurable: true,
        value: {
          getUserMedia: async () => {
            throw new DOMException('denied', 'NotAllowedError')
          },
        },
      })

      Object.defineProperty(HTMLMediaElement.prototype, 'play', {
        configurable: true,
        value: async () => undefined,
      })
    })

    await page.goto('/dev/sandbox')
    await page.getByRole('button', { name: 'Open scanner' }).click()

    await expect(page.getByText(/Camera permission was denied/i)).toBeVisible()
    await page.getByPlaceholder('Enter a barcode manually').fill('MANUAL-PLAYWRIGHT-7')
    await page.getByRole('button', { name: 'Use this code' }).click()

    await expect(page.getByTestId('scan-result')).toContainText('MANUAL-PLAYWRIGHT-7')
  })

  test('BarcodeScanButton resolves a native scan and releases tracks', async ({ page }) => {
    await page.addInitScript(() => {
      const scannerProbe = {
        stopCount: 0,
      }

      Object.defineProperty(window, '__scannerProbe', {
        configurable: true,
        value: scannerProbe,
      })

      Object.defineProperty(navigator, 'mediaDevices', {
        configurable: true,
        value: {
          getUserMedia: async () => {
            const track = {
              stop: () => {
                scannerProbe.stopCount += 1
              },
            }

            const stream = new MediaStream()
            Object.defineProperty(stream, 'getTracks', {
              configurable: true,
              value: () => [track],
            })

            return stream
          },
        },
      })

      Object.defineProperty(HTMLMediaElement.prototype, 'play', {
        configurable: true,
        value: async () => undefined,
      })

      Object.defineProperty(HTMLMediaElement.prototype, 'readyState', {
        configurable: true,
        get: () => HTMLMediaElement.HAVE_ENOUGH_DATA,
      })

      Object.defineProperty(window, 'BarcodeDetector', {
        configurable: true,
        value: class {
          static async getSupportedFormats() {
            return ['qr_code', 'ean_13', 'code_128']
          }

          async detect() {
            return [{ rawValue: 'NATIVE-PLAYWRIGHT-42' }]
          }
        },
      })
    })

    await page.goto('/dev/sandbox')
    await page.getByRole('button', { name: 'Open scanner' }).click()

    await expect(page.getByTestId('scan-result')).toContainText('NATIVE-PLAYWRIGHT-42')
    await expect.poll(() => page.evaluate(() => window.__scannerProbe?.stopCount ?? 0)).toBeGreaterThan(0)
  })

  test('draft page barcode scan backfills product_id', async ({ page }) => {
    await page.addInitScript(() => {
      Object.defineProperty(navigator, 'mediaDevices', {
        configurable: true,
        value: {
          getUserMedia: async () => {
            const track = { stop: () => {} }
            const stream = new MediaStream()
            Object.defineProperty(stream, 'getTracks', { configurable: true, value: () => [track] })
            return stream
          },
        },
      })

      Object.defineProperty(HTMLMediaElement.prototype, 'play', {
        configurable: true,
        value: async () => undefined,
      })

      Object.defineProperty(HTMLMediaElement.prototype, 'readyState', {
        configurable: true,
        get: () => HTMLMediaElement.HAVE_ENOUGH_DATA,
      })

      Object.defineProperty(window, 'BarcodeDetector', {
        configurable: true,
        value: class {
          static async getSupportedFormats() { return ['qr_code', 'ean_13', 'code_128'] }
          async detect() { return [{ rawValue: 'SCANNED-PRODUCT-001' }] }
        },
      })
    })
    await mockAuthenticatedUser(page, {
      id: 'scanner-owner',
      email: 'scanner-owner@example.test',
      nickname: 'Scanner Owner',
      role: 'owner',
    })

    await page.goto('/supply-chain/order-requests/new')

    await page.getByRole('button', { name: '添加商品' }).click()
    await expect(page.getByPlaceholder('product_id')).toBeVisible()

    // Click the barcode scan button inside the item row
    const itemRow = page.locator('.rounded-lg.bg-muted\\/20').first()
    await itemRow.getByRole('button').filter({ has: page.locator('svg.lucide-scan-line') }).click()

    // Wait for the scanned value to appear in the product_id input
    await expect(itemRow.getByPlaceholder('product_id')).toHaveValue('SCANNED-PRODUCT-001')
  })
})
