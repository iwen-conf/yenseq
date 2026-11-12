import { expect, test } from '@playwright/test'
import { mockAuthenticatedUser } from './helpers/auth'

test.describe('Supply Chain Workflow E2E', () => {
  test('happy path: clerk creates order request -> manager approves', async ({ page }) => {
    const auth = await mockAuthenticatedUser(page, { id: 'u1', role: 'store_clerk' })
    const orderRequest = {
      id: 'or-123',
      no: 'OR-123',
      store_id: 'store_a',
      status: 'submitted',
      total_amount_cents: 0,
      remark: '需要补货',
      created_at: '2026-06-01T00:00:00Z',
      items: [{ id: 'ori-1', request_id: 'or-123', product_id: 'PRD-001', quantity: 10, remark: '' }],
    }

    // 2. Mock Clerk creating an order request
    await page.route(/\/api\/v1\/order-requests(?:\/or-123)?(?:\?|$)/, async (route) => {
      const url = new URL(route.request().url())
      if (route.request().method() === 'POST' && url.pathname === '/api/v1/order-requests') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: orderRequest,
          },
        })
        return
      }
      if (route.request().method() === 'GET' && url.pathname === '/api/v1/order-requests/or-123') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: orderRequest,
          },
        })
        return
      }
      if (route.request().method() === 'GET' && url.pathname === '/api/v1/order-requests') {
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { items: [orderRequest], total: 1 },
          },
        })
        return
      }
      await route.fallback()
    })

    // 3. Clerk creates order request
    await page.goto('/supply-chain/order-requests/new')
    await page.waitForLoadState('networkidle')
    
    // Handle draft autosave prompt if it appears
    const draftPrompt = page.getByRole('button', { name: '丢弃草稿' })
    if (await draftPrompt.isVisible({ timeout: 1000 }).catch(() => false)) {
      await draftPrompt.click()
    }

    await page.getByPlaceholder('例如: store_a').fill('store_a')
    await page.getByPlaceholder('选填备注...').fill('需要补货')
    
    // Fill first item
    await page.getByRole('button', { name: '添加商品' }).click()
    await page.getByRole('textbox', { name: '请输入商品编号', exact: true }).fill('PRD-001')
    await page.getByRole('spinbutton').first().fill('10')

    await page.getByRole('button', { name: '提交单据' }).click()
    await page.getByRole('button', { name: '确认提交' }).click()
    
    // Assert redirect to detail
    await expect(page).toHaveURL(/\/supply-chain\/order-requests\/or-123$/)

    // 4. Mock Manager Login and Me
    auth.setUser({ id: 'u2', role: 'store_manager' })

    // 5. Mock Manager Inbox
    await page.route(/\/api\/v1\/workflow\/tasks/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            items: [
              {
                id: 'task-123',
                instance_id: 'inst-123',
                node: 'store_manager_approval',
                status: 'active',
                assignee_type: 'role',
                assignee_ref: 'store_manager',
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
    const auth = await mockAuthenticatedUser(page, { id: 'u2', role: 'store_manager' })

    // 2. Mock Manager Inbox with a task
    await page.route(/\/api\/v1\/workflow\/tasks/, async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            items: [
              {
                id: 'task-456',
                instance_id: 'inst-456',
                node: 'store_manager_approval',
                status: 'active',
                assignee_type: 'role',
                assignee_ref: 'store_manager',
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
    auth.setUser({ id: 'u1', role: 'store_clerk' })

    // 6. Mock Rejected Document Detail (Status = draft)
    await page.route(/\/api\/v1\/order-requests\/or-123(?:\/resubmit)?(?:\?|$)/, async (route) => {
      const draftOrderRequest = {
        id: 'or-123',
        no: 'OR-001',
        store_id: 'store_a',
        status: 'draft',
        total_amount_cents: 0,
        remark: '',
        created_at: '2026-06-01T00:00:00Z',
        items: [],
      }
      if (route.request().method() === 'GET') {
         await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: draftOrderRequest,
          },
        })
      } else if (route.request().method() === 'POST') {
        // Mock resubmit
        await route.fulfill({
          json: {
            success: true,
            code: 'OK',
            data: { ...draftOrderRequest, status: 'submitted' },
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
    await mockAuthenticatedUser(page, { id: 'u-clerk-b', role: 'store_clerk' })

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
