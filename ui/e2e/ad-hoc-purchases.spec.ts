import { expect, test } from '@playwright/test'

test.describe('Ad Hoc Purchases', () => {
  test.use({
    storageState: {
      cookies: [],
      origins: [
        {
          origin: 'http://127.0.0.1:4173',
          localStorage: [
            {
              name: 'cloudpsi:auth',
              value: JSON.stringify({
                state: {
                  accessToken: 'mock-token',
                  refreshToken: 'mock-refresh-token',
                  accessTokenExpires: Date.now() + 3600000,
                },
                version: 0,
              }),
            },
          ],
        },
      ],
    },
  })

  test.beforeEach(async ({ page }) => {
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u1', role: 'store_clerk' },
        },
      })
    })

    await page.route(/\/api\/v1\/products/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            items: [
              { id: 'prod-1', name: '测试商品', sku_code: 'SKU-1', barcode: '', category_name: '', unit_name: '件', default_purchase_price_cents: 100, default_sale_price_cents: 120, default_tax_rate_bps: 0, tax_mode: 'EXCLUSIVE', low_stock_threshold: 0, status: 'active', created_at: '', updated_at: '' },
            ],
            total: 1,
          },
        },
      })
    })
  })

  test('purchase flow submits with inventory-impact copy', async ({ page }) => {
    await page.route(/\/api\/v1\/ad-hoc-purchases$/, async (route) => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { id: 'ap-1', kind: 'purchase', status: 'submitted' },
          },
        })
        return
      }
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { items: [], total: 0 },
        },
      })
    })

    await page.route(/\/api\/v1\/ad-hoc-purchases\/ap-1/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            id: 'ap-1',
            no: 'AHP-001',
            kind: 'purchase',
            store_id: 'store_a',
            reason: '紧急补货',
            status: 'submitted',
            total_amount_cents: 500,
            remark: '',
            created_at: '2026-06-01T00:00:00Z',
            items: [{ id: 'i1', purchase_id: 'ap-1', product_id: 'prod-1', quantity: 5, unit_price_cents: 100, remark: '' }],
          },
        },
      })
    })

    await page.goto('/supply-chain/ad-hoc-purchases/new')
    const discard = page.getByRole('button', { name: '丢弃草稿' })
    if (await discard.isVisible({ timeout: 500 }).catch(() => false)) {
      await discard.click()
    }

    await page.getByPlaceholder('例如: store_a').fill('store_a')
    await page.getByPlaceholder('请填写申请原因').fill('紧急补货')
    await page.getByPlaceholder('product_id').fill('prod-1')
    await page.getByPlaceholder('输入数量').fill('5')
    await page.getByRole('button', { name: '提交单据' }).click()

    await expect(page.getByText('临时采购会在终审通过后生成入库并增加库存。')).toBeVisible()
    await page.getByRole('button', { name: '确认提交' }).click()
    await expect(page).toHaveURL(/\/supply-chain\/ad-hoc-purchases\/ap-1$/)
  })

  test('registration flow shows no-inventory copy', async ({ page }) => {
    await page.route(/\/api\/v1\/ad-hoc-purchases$/, async (route) => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { id: 'ap-2', kind: 'registration', status: 'submitted' },
          },
        })
        return
      }
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { items: [], total: 0 },
        },
      })
    })

    await page.route(/\/api\/v1\/ad-hoc-purchases\/ap-2/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            id: 'ap-2',
            no: 'AHP-002',
            kind: 'registration',
            store_id: 'store_a',
            reason: '固定陈列登记',
            status: 'submitted',
            total_amount_cents: 0,
            remark: '',
            created_at: '2026-06-01T00:00:00Z',
            items: [{ id: 'i1', purchase_id: 'ap-2', product_id: 'prod-1', quantity: 1, remark: '' }],
          },
        },
      })
    })

    await page.goto('/supply-chain/ad-hoc-purchases/new')
    const discard = page.getByRole('button', { name: '丢弃草稿' })
    if (await discard.isVisible({ timeout: 500 }).catch(() => false)) {
      await discard.click()
    }

    await page.getByRole('button', { name: '物品登记' }).click()
    await page.getByPlaceholder('例如: store_a').fill('store_a')
    await page.getByPlaceholder('请填写申请原因').fill('固定陈列登记')
    await page.getByPlaceholder('product_id').fill('prod-1')
    await page.getByPlaceholder('输入数量').fill('1')
    await page.getByRole('button', { name: '提交单据' }).click()

    await expect(page.getByText('物品登记仅做记录留痕，不会影响库存。')).toBeVisible()
  })

  test('reject and resubmit path shows banner and action', async ({ page }) => {
    await page.route(/\/api\/v1\/ad-hoc-purchases\/ap-3$/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            id: 'ap-3',
            no: 'AHP-003',
            kind: 'purchase',
            store_id: 'store_a',
            reason: '补货',
            status: 'draft',
            total_amount_cents: 100,
            remark: '',
            created_at: '2026-06-01T00:00:00Z',
            items: [],
          },
        },
      })
    })

    let resubmitted = false
    await page.route(/\/api\/v1\/ad-hoc-purchases\/ap-3\/resubmit$/, async (route) => {
      resubmitted = true
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'ap-3', status: 'submitted' },
        },
      })
    })

    await page.goto('/supply-chain/ad-hoc-purchases/ap-3')
    await expect(page.getByText('此单据被驳回，请编辑后重新提交。')).toBeVisible()
    await page.getByRole('button', { name: '重新提交' }).click()
    expect(resubmitted).toBe(true)
  })
})
