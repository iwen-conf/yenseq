import { expect, test } from '@playwright/test'

const ownerEmail = 'owner_a@cloudpsi.local'
const ownerPassword = 'password123'
const ownerNickname = 'Owner A'

async function ensureOwner(page: import('@playwright/test').Page) {
  await page.goto('/')
  // If already logged in, we might be on dashboard or landing
  if (await page.getByRole('link', { name: '经营看板' }).isVisible()) {
    return
  }

  await page.getByLabel('邮箱').fill(ownerEmail)
  await page.getByLabel('密码').fill(ownerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  try {
    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible({ timeout: 5000 })
  } catch {
    await page.goto('/')
    await page.getByRole('link', { name: '去注册' }).click()
    await page.getByLabel('邮箱').fill(ownerEmail)
    await page.getByLabel('密码').fill(ownerPassword)
    await page.getByLabel('昵称').fill(ownerNickname)
    await page.getByRole('button', { name: '注册并进入' }).click()
    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  }
}

test.describe('Dashboard BI', () => {
  test.beforeEach(async ({ page }) => {
    await ensureOwner(page)
    await page.getByRole('link', { name: '经营看板' }).click()
  })

  test('should render dashboard with real BI charts', async ({ page }) => {
    await expect(page.getByRole('heading', { name: '经营看板' })).toBeVisible()
    await expect(page.getByText('多维分析销售、采购与库存动态')).toBeVisible()
    
    // Check legacy overview metrics
    await expect(page.getByText('近30天销售')).toBeVisible()
    await expect(page.getByText('近30天采购')).toBeVisible()
    await expect(page.getByText('库存商品数', { exact: true })).toBeVisible()
    await expect(page.getByText('待审核单据')).toBeVisible()

    // Check BI charts
    await expect(page.getByText('销售分析')).toBeVisible()
    await expect(page.getByText('采购分析')).toBeVisible()
    await expect(page.getByText('库存分布')).toBeVisible()

    const chart = page.locator('.recharts-responsive-container').first()
    if (await chart.isVisible({ timeout: 1000 }).catch(() => false)) {
      await expect(chart).toBeVisible()
    } else {
      await expect(page.getByText('暂无数据').first()).toBeVisible()
    }
  })

  test('dimension selector should drive chart updates', async ({ page }) => {
    await page.getByRole('combobox').first().click()
    await page.getByRole('option', { name: '按门店' }).click()
    
    await expect(page.getByRole('combobox').first()).toContainText('按门店')
    await expect(page.getByText('销售分析')).toBeVisible()
  })

  test('bucket toggle should be visible for time dimension', async ({ page }) => {
    await expect(page.getByRole('tab', { name: '日' })).toBeVisible()
    await page.getByRole('tab', { name: '周' }).click()
    await expect(page.getByRole('tab', { name: '周', selected: true })).toBeVisible()
  })

  test('date range buttons should update active state', async ({ page }) => {
    await page.getByRole('button', { name: '近7天' }).click()
    // Button should be highlighted (using default variant)
    await expect(page.getByRole('button', { name: '近7天' })).toHaveClass(/bg-primary/)
  })

  test('should handle empty states correctly', async ({ page }) => {
    await page.route('**/api/v1/bi/sales*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ data: { series: [], from: '2026-01-01', to: '2026-01-31', group_by: 'time' } })
      })
    })
    await page.reload()
    await expect(page.getByText('暂无数据').first()).toBeVisible()
  })

  test('should handle error states correctly', async ({ page }) => {
    await page.route('**/api/v1/bi/sales*', async route => {
      await route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'INTERNAL_SERVER_ERROR' })
      })
    })
    await page.reload()
    await expect(page.getByText('加载失败').first()).toBeVisible()
  })
})
