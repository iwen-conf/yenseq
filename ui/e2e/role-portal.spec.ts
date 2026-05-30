import { expect, test } from '@playwright/test'

const PASSWORD = 'password123'

test.describe('Role Portal Visibility', () => {
  test('store_clerk sees store views and not HQ views', async ({ page }) => {
    await page.goto('/login')
    await page.getByLabel('邮箱').fill('store_clerk_a@cloudpsi.local')
    await page.getByLabel('密码').fill(PASSWORD)
    await page.getByRole('button', { name: '登录' }).click()
    
    // Store clerks should be redirected to /dashboard or /workflow/inbox.
    // Currently fallback is /dashboard
    await expect(page).toHaveURL(/\/dashboard|\/workflow\/inbox/)
    
    // They should not see master data, admin, or BI
    await expect(page.getByRole('button', { name: '主数据' })).toBeHidden()
    await expect(page.getByRole('button', { name: '管理控制台' })).toBeHidden()
    
    // Wait, dashboard (BI) is an a tag not a button if it doesn't have children
    await expect(page.getByRole('link', { name: '经营看板' })).toBeHidden()
  })

  test('supply_chain_lead sees HQ views', async ({ page }) => {
    await page.goto('/login')
    await page.getByLabel('邮箱').fill('supply_chain_lead_a@cloudpsi.local')
    await page.getByLabel('密码').fill(PASSWORD)
    await page.getByRole('button', { name: '登录' }).click()
    
    // Supply chain lead should see dashboard (经营看板)
    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
    
    // But they don't see master data or admin because those are admin/owner only
    // Wait, portal gating for master data is admin/owner
    await expect(page.getByRole('button', { name: '主数据' })).toBeHidden()
  })
  
  test('owner sees everything', async ({ page }) => {
    await page.goto('/login')
    await page.getByLabel('邮箱').fill('owner_a@cloudpsi.local')
    await page.getByLabel('密码').fill(PASSWORD)
    await page.getByRole('button', { name: '登录' }).click()
    
    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
    await expect(page.getByRole('button', { name: '主数据' })).toBeVisible()
    await expect(page.getByRole('button', { name: '管理控制台' })).toBeVisible()
  })
})
