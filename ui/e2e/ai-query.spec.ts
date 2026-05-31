import { test, expect } from '@playwright/test'

test.describe('AI Query Page', () => {
  test.beforeEach(async ({ page }) => {
    // Mock login state if needed or ensure routing to the ai-query page
    // Assume auth happens elsewhere or we intercept to bypass
    await page.route('/api/v1/auth/me', async (route) => {
      await route.fulfill({ json: { success: true, code: 'OK', data: { id: 'u1', role: 'admin' } } })
    })
    await page.goto('/ai-query')
  })

  test('happy path: renders table and chart for chartable result', async ({ page }) => {
    await page.route('/api/v1/ai-query', async (route) => {
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            question: '上个月哪个门店报损最多',
            sql: 'SELECT store_id, SUM(total_amount_cents) as total FROM stock_damages GROUP BY store_id',
            columns: ['store_id', 'total'],
            rows: [
              { store_id: 'Store A', total: 5000 },
              { store_id: 'Store B', total: 2000 },
            ],
            row_count: 2
          }
        }
      })
    })

    const input = page.getByPlaceholder(/请输入您的业务查询问题/)
    await input.fill('上个月哪个门店报损最多')
    await page.getByRole('button', { name: '查询' }).click()

    // Assert table
    await expect(page.getByText('AI 生成的查询结果')).toBeVisible()
    await expect(page.getByText('Store A')).toBeVisible()
    await expect(page.getByText('5000')).toBeVisible()

    // Assert chart is rendered (Recharts container)
    await expect(page.locator('.recharts-responsive-container')).toBeVisible()

    // Assert SQL panel
    await page.getByText('执行的 SQL 语句').click()
    await expect(page.getByText('SELECT store_id, SUM(total_amount_cents)')).toBeVisible()
  })

  test('handles unsupported cross-table query', async ({ page }) => {
    await page.route('/api/v1/ai-query', async (route) => {
      await route.fulfill({
        status: 400,
        json: {
          success: false,
          code: 'UNSUPPORTED_QUERY',
          error: {
            code: 'UNSUPPORTED_QUERY',
            message: '暂不支持跨表查询'
          }
        }
      })
    })

    const input = page.getByPlaceholder(/请输入您的业务查询问题/)
    await input.fill('销售单和客户的关联信息')
    await page.getByRole('button', { name: '查询' }).click()

    // Assert error banner
    await expect(page.getByText('查询未能执行')).toBeVisible()
    await expect(page.getByText('暂不支持跨表查询，请换一个针对单个数据表的问题')).toBeVisible()
  })

  test('loading to result transition', async ({ page }) => {
    await page.route('/api/v1/ai-query', async (route) => {
      // delay the response
      await new Promise(resolve => setTimeout(resolve, 500))
      await route.fulfill({
        json: {
          success: true,
          code: 'OK',
          data: {
            question: '加载测试',
            sql: 'SELECT 1',
            columns: ['num'],
            rows: [{ num: 1 }],
            row_count: 1
          }
        }
      })
    })

    const input = page.getByPlaceholder(/请输入您的业务查询问题/)
    await input.fill('加载测试')
    
    const queryButton = page.getByRole('button', { name: '查询' })
    await queryButton.click()

    // Check loading indicator in button
    await expect(queryButton.locator('.animate-spin')).toBeVisible()

    // Check final result
    await expect(page.getByText('AI 生成的查询结果')).toBeVisible()
    await expect(page.locator('.animate-spin')).toBeHidden()
  })
})
