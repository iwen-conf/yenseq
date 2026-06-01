import { expect, test } from '@playwright/test'

test.describe('Supply Chain Workflow E2E', () => {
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
    // By default mock an authenticated state so we don't get stuck on /login
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u1', role: 'store_clerk' },
        },
      })
    })
  })

  test('happy path: clerk creates order request -> manager approves', async ({ page }) => {
    // 2. Mock Clerk creating an order request
    await page.route(/\/api\/v1\/order-requests/, async (route) => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { id: 'or-123', status: 'submitted' },
          },
        })
      } else {
        await route.fallback()
      }
    })

    // 3. Clerk creates order request
    await page.goto('/supply-chain/order-requests/new')
    await page.waitForLoadState('networkidle')
    
    // Handle draft autosave prompt if it appears
    const draftPrompt = page.getByRole('button', { name: '丢弃草稿' })
    if (await draftPrompt.isVisible({ timeout: 1000 }).catch(() => false)) {
      await draftPrompt.click()
    }

    await page.waitForSelector('form')
    await page.getByPlaceholder('例如: store_a').fill('store_a')
    await page.getByPlaceholder('选填备注...').fill('需要补货')
    
    // Fill first item
    await page.getByPlaceholder('product_id').first().fill('PRD-001')
    await page.getByPlaceholder('输入数量').first().fill('10')

    await page.getByRole('button', { name: '提交' }).click()
    
    // Assert redirect to list
    await expect(page).toHaveURL(/\/supply-chain\/order-requests$/)

    // 4. Mock Manager Login and Me
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u2', role: 'store_manager' },
        },
      })
    })

    // 5. Mock Manager Inbox
    await page.route(/\/api\/v1\/workflow\/tasks/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            items: [
              {
                ID: 'task-123',
                InstanceID: 'inst-123',
                Node: 'store_manager_approval',
                Status: 'active',
                AssigneeType: 'role',
                AssigneeRef: 'store_manager',
              },
            ],
            total: 1
          },
        },
      })
    })

    // 6. Mock Manager Approval
    let approved = false
    await page.route(/\/api\/v1\/workflow\/tasks\/task-123\/approve/, async (route) => {
      approved = true
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { ok: true },
        },
      })
    })

    // 7. Manager views inbox and approves
    await page.goto('/workflow/inbox')
    await page.waitForLoadState('networkidle')
    await expect(page.getByText('节点: store_manager_approval')).toBeVisible()
    await page.getByRole('button', { name: '同意' }).click()

    // 8. Assert approval API called
    expect(approved).toBe(true)
    await expect(page.getByText('审批已通过')).toBeVisible()
  })

  test('reject path: task returns to draft and can be resubmitted', async ({ page }) => {
    // 1. Mock Manager Login and Me
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u2', role: 'store_manager' },
        },
      })
    })

    // 2. Mock Manager Inbox with a task
    await page.route(/\/api\/v1\/workflow\/tasks/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            items: [
              {
                ID: 'task-456',
                InstanceID: 'inst-456',
                Node: 'store_manager_approval',
                Status: 'active',
                AssigneeType: 'role',
                AssigneeRef: 'store_manager',
              },
            ],
            total: 1
          },
        },
      })
    })

    // 3. Mock Reject API
    await page.route(/\/api\/v1\/workflow\/tasks\/task-456\/reject/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { ok: true },
        },
      })
    })

    // 4. Manager rejects
    await page.goto('/workflow/inbox')
    await page.waitForLoadState('networkidle')
    await page.getByRole('button', { name: '驳回' }).click()
    await page.getByPlaceholder('至少输入 5 个字符...').fill('信息不完整')
    await page.getByRole('button', { name: '确认驳回' }).click()
    await expect(page.getByText('单据已驳回')).toBeVisible()

    // 5. Mock Clerk Login
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u1', role: 'store_clerk' },
        },
      })
    })

    // 6. Mock Rejected Document Detail (Status = draft)
    await page.route(/\/api\/v1\/order-requests\/or-123/, async (route) => {
      if (route.request().method() === 'GET') {
         await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { id: 'or-123', no: 'OR-001', status: 'draft', items: [] },
          },
        })
      } else if (route.request().method() === 'POST') {
        // Mock resubmit
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { ok: true },
          },
        })
      } else {
         await route.fallback()
      }
    })

    // 7. Clerk resubmits
    await page.goto('/supply-chain/order-requests/or-123')
    await page.waitForLoadState('networkidle')
    await expect(page.getByText('此单据在草稿状态或被驳回，请编辑后重新提交。')).toBeVisible()
    
    // Resubmit
    await page.getByRole('button', { name: '重新提交' }).click()
    await expect(page.getByText('单据已重新提交')).toBeVisible()
  })

  test('cross-store isolation: clerk B cannot see clerk A docs', async ({ page }) => {
    // 1. Mock Clerk B Login
    await page.route(/\/api\/v1\/auth\/me/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: { id: 'u-clerk-b', role: 'store_clerk' },
        },
      })
    })

    // 2. Mock Clerk B trying to fetch Clerk A's document and getting 403
    await page.route(/\/api\/v1\/order-requests\/or-store-a/, async (route) => {
      await route.fulfill({
        status: 403,
        json: {
          success: false,
          code: 'FORBIDDEN',
          error: {
            code: 'FORBIDDEN',
            message: 'You do not have permission to access this store\'s data',
          }
        },
      })
    })

    // 3. Clerk B attempts access
    await page.goto('/supply-chain/order-requests/or-store-a')
    await page.waitForLoadState('networkidle')
    
    // Assert 403 error is shown via ErrorState component
    await expect(page.getByText('You do not have permission to access this store\'s data')).toBeVisible()
  })
})
