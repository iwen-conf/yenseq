import fs from 'node:fs'
import path from 'node:path'

import { expect, test } from '@playwright/test'
import { getPersistedAccessToken } from './helpers/auth'

const ownerEmail = 'owner_a@cloudpsi.local'
const ownerPassword = 'password123'
const ownerNickname = 'Owner A'
const backendBaseUrl = 'http://127.0.0.1:8115/api/v1'
const outputDir = path.resolve(process.cwd(), '../docs/release-prep/generated')

async function ensureOwner(page: import('@playwright/test').Page) {
  await page.goto('/')
  await page.getByLabel('邮箱').fill(ownerEmail)
  await page.getByLabel('密码').fill(ownerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  try {
    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible({ timeout: 3000 })
  } catch {
    await page.goto('/')
    await page.getByRole('link', { name: '去注册' }).click()
    await page.getByLabel('邮箱').fill(ownerEmail)
    await page.getByLabel('密码').fill(ownerPassword)
    await page.getByLabel('昵称').fill(ownerNickname)
    await page.getByRole('button', { name: '注册并进入' }).click()
  }
  await expect(page.getByRole('button', { name: new RegExp(ownerNickname) })).toBeVisible()
}

async function getAccessToken(page: import('@playwright/test').Page) {
  return getPersistedAccessToken(page)
}

async function apiCreateAndApprovePurchase(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    supplier: string
    product: string
    qty: number
    unitPriceCents: number
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-create-${Date.now()}-${Math.random()}` },
    data: {
      supplier_name: params.supplier,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-submit-${Date.now()}-${Math.random()}` },
  })
  await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-approve-${Date.now()}-${Math.random()}` },
  })
  return { docId, docNo }
}

async function apiCreateAndApproveSales(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    customer: string
    product: string
    qty: number
    unitPriceCents: number
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      customer_name: params.customer,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  return { docId, docNo }
}

async function apiCreateAndApprovePurchaseReturn(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  sourceDocId: string,
) {
  const createResponse = await request.post(`${backendBaseUrl}/purchase-returns`, {
    headers: { Authorization: `Bearer ${token}` },
    data: { source_doc_id: sourceDocId },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string

  await request.post(`${backendBaseUrl}/purchase-returns/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  await request.post(`${backendBaseUrl}/purchase-returns/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  return { docId }
}

async function apiCreateAndApproveSalesReturn(request: import('@playwright/test').APIRequestContext, token: string, sourceDocId: string) {
  const createResponse = await request.post(`${backendBaseUrl}/sales-returns`, {
    headers: { Authorization: `Bearer ${token}` },
    data: { source_doc_id: sourceDocId },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string

  await request.post(`${backendBaseUrl}/sales-returns/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  await request.post(`${backendBaseUrl}/sales-returns/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  return { docId }
}

async function apiRegisterReceipt(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  ledgerId: string,
  amountCents: number,
) {
  const response = await request.post(`${backendBaseUrl}/settlements/receivables/${ledgerId}/receipts`, {
    headers: {
      Authorization: `Bearer ${token}`,
      'Idempotency-Key': `receipt-${Date.now()}`,
    },
    data: {
      amount_cents: amountCents,
      remark: '截图收款',
    },
  })
  expect(response.ok()).toBeTruthy()
}

async function apiRegisterPayment(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  ledgerId: string,
  amountCents: number,
) {
  const response = await request.post(`${backendBaseUrl}/settlements/payables/${ledgerId}/payments`, {
    headers: {
      Authorization: `Bearer ${token}`,
      'Idempotency-Key': `payment-${Date.now()}`,
    },
    data: {
      amount_cents: amountCents,
      remark: '截图付款',
    },
  })
  expect(response.ok()).toBeTruthy()
}

async function fetchLedgerIdBySource(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  kind: 'receivables' | 'payables',
  sourceDocNo: string,
) {
  const response = await request.get(`${backendBaseUrl}/settlements/${kind}`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(response.ok()).toBeTruthy()
  const payload = await response.json()
  const item = (payload.data.items as Array<{ id: string; source_doc_no: string }>).find((entry) => entry.source_doc_no === sourceDocNo)
  expect(item).toBeTruthy()
  return item!.id
}

async function capture(page: import('@playwright/test').Page, filename: string) {
  fs.mkdirSync(outputDir, { recursive: true })
  await page.screenshot({ path: path.join(outputDir, filename), fullPage: true })
}

test.describe.configure({ mode: 'serial' })

test('capture reviewer screenshots', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `截图可乐${suffix}`
  const supplier = `截图供应商${suffix}`
  const customer = `截图客户${suffix}`

  await page.goto('/')
  await expect(page.getByRole('heading', { name: '欢迎回到 CloudPSI' })).toBeVisible()
  await expect(page.getByRole('button', { name: '登录' })).toBeVisible()
  await capture(page, '00-login.png')

  await ensureOwner(page)
  const token = await getAccessToken(page)

  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 9,
    unitPriceCents: 320,
  })
  const sale = await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 4,
    unitPriceCents: 680,
  })
  await apiCreateAndApprovePurchaseReturn(request, token, purchase.docId)
  await apiCreateAndApproveSalesReturn(request, token, sale.docId)

  const receivableId = await fetchLedgerIdBySource(request, token, 'receivables', sale.docNo)
  const payableId = await fetchLedgerIdBySource(request, token, 'payables', purchase.docNo)
  await apiRegisterReceipt(request, token, receivableId, 1000)
  await apiRegisterPayment(request, token, payableId, 800)

  await page.goto('/dashboard')
  await expect(page.getByRole('heading', { name: '经营看板' })).toBeVisible()
  await capture(page, '01-dashboard.png')

  await page.goto('/chat')
  await expect(page.getByRole('heading', { name: '快速录单' })).toBeVisible()
  await expect(page.getByText('用自然语言完成业务录入、查询和单据提交。')).toBeVisible()
  await expect(page.getByPlaceholder('输入录单内容')).toBeVisible()
  await capture(page, '02-chat.png')

  await page.goto('/documents/purchase-inbounds')
  await expect(page.getByRole('heading', { name: '采购入库' })).toBeVisible()
  await expect(page.getByText('跟踪供应商采购入库、审核、入账与库存增加。')).toBeVisible()
  await expect(page.getByRole('button', { name: '新建单据' })).toBeVisible()
  await capture(page, '03-purchase.png')

  await page.goto('/documents/sales-outbounds')
  await expect(page.getByRole('heading', { name: '销售出库' })).toBeVisible()
  await expect(page.getByText('管理客户销售出库、审核扣减库存，并形成应收台账。')).toBeVisible()
  await expect(page.getByRole('button', { name: '新建单据' })).toBeVisible()
  await capture(page, '04-sales.png')

  await page.goto('/documents/purchase-returns')
  await expect(page.getByRole('heading', { name: '采购退货' })).toBeVisible()
  await expect(page.getByText('基于已完成采购入库单创建退货，审核后扣减库存与应付。')).toBeVisible()
  await expect(page.getByRole('button', { name: '新建单据' })).toBeVisible()
  await capture(page, '05-purchase-return.png')

  await page.goto('/documents/sales-returns')
  await expect(page.getByRole('heading', { name: '销售退货' })).toBeVisible()
  await expect(page.getByText('基于已完成销售出库单创建退货，审核后回补库存与应收。')).toBeVisible()
  await expect(page.getByRole('button', { name: '新建单据' })).toBeVisible()
  await capture(page, '06-sales-return.png')

  await page.goto('/inventory/movements')
  await expect(page.getByText('库存流水', { exact: true })).toBeVisible()
  await capture(page, '07-inventory.png')

  await page.goto('/settlement/receivables')
  await expect(page.getByRole('heading', { name: '应收台账' })).toBeVisible()
  await expect(page.getByText('跟踪客户应收、已收与未收余额。')).toBeVisible()
  await expect(page.getByRole('button', { name: '刷新' })).toBeVisible()
  await capture(page, '08-settlement.png')

  await page.goto('/master-data/products')
  await expect(page.getByRole('heading', { name: '商品档案' })).toBeVisible()
  await capture(page, '09-masterdata.png')

  await page.goto('/admin/users')
  await expect(page.getByRole('heading', { name: '成员与权限' })).toBeVisible()
  await expect(page.getByText('创建本地成员账号，调整角色、启停状态，并为协作成员重置临时密码。')).toBeVisible()
  await expect(page.getByRole('button', { name: '邀请成员' })).toBeVisible()
  await capture(page, '10-team.png')

  await page.goto('/admin/audit-logs')
  await expect(page.getByRole('heading', { name: '审计日志' })).toBeVisible()
  await expect(page.getByText('追踪成员、单据、结算和资产相关的关键操作，便于回溯责任与异常。')).toBeVisible()
  await expect(page.getByRole('button', { name: '查询' })).toBeVisible()
  await capture(page, '11-audit.png')
})
