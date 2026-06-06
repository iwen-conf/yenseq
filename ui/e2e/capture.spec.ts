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
    headers: { Authorization: `Bearer ${token}` },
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
    headers: { Authorization: `Bearer ${token}` },
  })
  await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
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

async function apiCreateAndApproveSalesReturn(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  sourceDocId: string,
) {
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

async function expectPlaceholder(
  page: import('@playwright/test').Page,
  params: { title: string; description: string; milestone: string },
) {
  await expect(page.getByRole('heading', { name: params.title })).toBeVisible()
  await expect(page.getByText(params.description)).toBeVisible()
  await expect(page.getByText(`将在 ${params.milestone} 阶段上线`)).toBeVisible()
}

test.describe.configure({ mode: 'serial' })

test('capture reviewer screenshots', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `截图可乐${suffix}`
  const supplier = `截图供应商${suffix}`
  const customer = `截图客户${suffix}`

  await page.goto('/')
  await expect(page.getByText('CloudPSI', { exact: true })).toBeVisible()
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
  await expectPlaceholder(page, {
    title: '快速录单',
    description: '对话式录单会在 M3 阶段上线。',
    milestone: 'M3',
  })
  await capture(page, '02-chat.png')

  await page.goto('/documents/purchase-inbounds')
  await expectPlaceholder(page, {
    title: '采购入库',
    description: '采购入库单；M2 阶段上线。',
    milestone: 'M2',
  })
  await capture(page, '03-purchase.png')

  await page.goto('/documents/sales-outbounds')
  await expectPlaceholder(page, {
    title: '销售出库',
    description: '销售出库单；M2 阶段上线。',
    milestone: 'M2',
  })
  await capture(page, '04-sales.png')

  await page.goto('/documents/purchase-returns')
  await expectPlaceholder(page, {
    title: '采购退货',
    description: '采购退货单；M2 阶段上线。',
    milestone: 'M2',
  })
  await capture(page, '05-purchase-return.png')

  await page.goto('/documents/sales-returns')
  await expectPlaceholder(page, {
    title: '销售退货',
    description: '销售退货单；M2 阶段上线。',
    milestone: 'M2',
  })
  await capture(page, '06-sales-return.png')

  await page.goto('/inventory/movements')
  await expect(page.getByText('库存流水', { exact: true })).toBeVisible()
  await capture(page, '07-inventory.png')

  await page.goto('/settlement/receivables')
  await expectPlaceholder(page, {
    title: '应收',
    description: '应收与收款；M4 阶段上线。',
    milestone: 'M4',
  })
  await capture(page, '08-settlement.png')

  await page.goto('/master-data/products')
  await expect(page.getByRole('heading', { name: '商品档案' })).toBeVisible()
  await capture(page, '09-masterdata.png')

  await page.goto('/admin/users')
  await expectPlaceholder(page, {
    title: '成员与角色',
    description: '成员管理；M4 阶段上线。',
    milestone: 'M4',
  })
  await capture(page, '10-team.png')

  await page.goto('/admin/audit-logs')
  await expectPlaceholder(page, {
    title: '审计日志',
    description: '审计与导出；M4 阶段上线。',
    milestone: 'M4',
  })
  await capture(page, '11-audit.png')
})
