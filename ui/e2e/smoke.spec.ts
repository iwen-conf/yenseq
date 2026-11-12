import fs from 'node:fs/promises'

import { expect, test } from '@playwright/test'
import { getPersistedAccessToken } from './helpers/auth'

const ownerEmail = 'owner_a@cloudpsi.local'
const ownerPassword = 'password123'
const ownerNickname = 'Owner A'
const backendBaseUrl = 'http://127.0.0.1:8115/api/v1'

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
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await expect(page.getByRole('button', { name: new RegExp(ownerNickname) })).toBeVisible()
}

async function getAccessToken(page: import('@playwright/test').Page) {
  return getPersistedAccessToken(page)
}

async function chooseSelectOption(page: import('@playwright/test').Page, label: string, optionName: string) {
  await page.getByRole('combobox', { name: label, exact: true }).click({ force: true })
  await page.getByRole('option', { name: optionName, exact: true }).click()
}

async function apiRegisterLocalUser(
  request: import('@playwright/test').APIRequestContext,
  params: {
    email: string
    password: string
    nickname: string
  },
) {
  const response = await request.post(`${backendBaseUrl}/auth/register`, {
    data: {
      email: params.email,
      password: params.password,
      nickname: params.nickname,
    },
  })
  expect(response.ok()).toBeTruthy()
}

async function apiLoginLocalUser(request: import('@playwright/test').APIRequestContext, email: string, password: string) {
  const response = await request.post(`${backendBaseUrl}/auth/login`, {
    data: { email, password },
  })
  expect(response.ok()).toBeTruthy()
  const payload = await response.json()
  return payload.data.access_token as string
}

async function apiCreateManagedUser(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: { email: string; nickname: string; password: string; role: string },
) {
  const response = await request.post(`${backendBaseUrl}/users`, {
    headers: { Authorization: `Bearer ${token}` },
    data: params,
  })
  expect(response.ok()).toBeTruthy()
  const payload = await response.json()
  return payload.data as { id: string; email: string; nickname: string; role: string; status: string }
}

async function apiCreateProduct(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: { name: string; defaultPurchasePriceCents?: number; defaultSalePriceCents?: number },
) {
  const response = await request.post(`${backendBaseUrl}/products`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      name: params.name,
      default_purchase_price_cents: params.defaultPurchasePriceCents ?? 0,
      default_sale_price_cents: params.defaultSalePriceCents ?? 0,
      tax_mode: 'EXCLUSIVE',
      status: 'active',
    },
  })
  expect(response.ok()).toBeTruthy()
}

async function apiCreateAndApprovePurchase(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    supplier: string
    product: string
    qty: number
    unitPriceCents: number
    occurredAt?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-create-${Date.now()}-${Math.random()}` },
    data: {
      supplier_name: params.supplier,
      occurred_at: params.occurredAt,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-submit-${Date.now()}-${Math.random()}` },
  })
  expect(submitResponse.ok()).toBeTruthy()

  const approveResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-approve-${Date.now()}-${Math.random()}` },
  })
  expect(approveResponse.ok()).toBeTruthy()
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
    occurredAt?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      customer_name: params.customer,
      occurred_at: params.occurredAt,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()

  const approveResponse = await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(approveResponse.ok()).toBeTruthy()
  return { docId, docNo }
}

async function apiCreateAndSubmitSales(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    customer: string
    product: string
    qty: number
    unitPriceCents: number
    occurredAt?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      customer_name: params.customer,
      occurred_at: params.occurredAt,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()
  return { docId, docNo }
}

async function apiSubmitAndApproveSalesReturnForSource(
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
  const itemId = created.data.id as string

  const submitResponse = await request.post(`${backendBaseUrl}/sales-returns/${itemId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()

  const approveResponse = await request.post(`${backendBaseUrl}/sales-returns/${itemId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(approveResponse.ok()).toBeTruthy()
}

async function apiCreateAndSubmitPurchase(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    supplier: string
    product: string
    qty: number
    unitPriceCents: number
    occurredAt?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-create-${Date.now()}-${Math.random()}` },
    data: {
      supplier_name: params.supplier,
      occurred_at: params.occurredAt,
      lines: [{ product_name: params.product, qty: params.qty, unit_price_cents: params.unitPriceCents }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}`, 'Idempotency-Key': `purchase-submit-${Date.now()}-${Math.random()}` },
  })
  expect(submitResponse.ok()).toBeTruthy()
  return { docId, docNo }
}

async function apiSubmitAndApprovePurchaseReturnForSource(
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
  const itemId = created.data.id as string

  const submitResponse = await request.post(`${backendBaseUrl}/purchase-returns/${itemId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()

  const approveResponse = await request.post(`${backendBaseUrl}/purchase-returns/${itemId}/approve`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(approveResponse.ok()).toBeTruthy()
}

async function apiCreateAndSubmitPurchaseReturnForSource(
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
  const itemId = created.data.id as string
  const itemNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/purchase-returns/${itemId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()
  return { itemId, itemNo }
}

async function apiCreateAndSubmitStockCount(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    product: string
    countQty: number
    remark?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/stock-counts`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      remark: params.remark,
      lines: [{ product_name: params.product, count_qty: params.countQty }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/stock-counts/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()
  return { docId, docNo }
}

async function apiCreateAndSubmitStockAdjust(
  request: import('@playwright/test').APIRequestContext,
  token: string,
  params: {
    product: string
    qtyDelta: number
    reason: string
    remark?: string
  },
) {
  const createResponse = await request.post(`${backendBaseUrl}/stock-adjusts`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      reason: params.reason,
      remark: params.remark,
      lines: [{ product_name: params.product, qty_delta: params.qtyDelta }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  const submitResponse = await request.post(`${backendBaseUrl}/stock-adjusts/${docId}/submit`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(submitResponse.ok()).toBeTruthy()
  return { docId, docNo }
}

async function createPurchaseAndApprove(
  page: import('@playwright/test').Page,
  params: {
    supplier: string
    product: string
    qty: string
    price: string
  },
) {
  await page.getByRole('button', { name: '问答录单' }).click()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('入库')
  await page.getByRole('button', { name: '发送' }).click()
  await page
    .getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶')
    .fill(`${params.product} ${params.qty} ${params.price}`)
  await page.getByRole('button', { name: '发送' }).click()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill(params.supplier)
  await page.getByRole('button', { name: '发送' }).click()
  await page.getByRole('button', { name: '确认提交' }).click()
  await page.getByRole('button', { name: '采购入库' }).click()
  await page.getByRole('button', { name: '审核通过' }).click()
  await expect(page.getByText('已完成').first()).toBeVisible()
}

async function readMoneyCard(page: import('@playwright/test').Page, label: string) {
  const card = page.locator('article').filter({ hasText: label }).first()
  const text = await card.innerText()
  const match = text.match(/¥([0-9]+(?:\.[0-9]{2})?)/)
  expect(match).toBeTruthy()
  return Number(match![1])
}

test.skip('register, create purchase via chat, approve, and view payable ledger (M3 chat module pending)', async ({ page }) => {
  await ensureOwner(page)

  await page.getByRole('button', { name: '问答录单' }).click()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('入库')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('要入库哪些商品？')).toBeVisible()

  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('可乐 5 3.2')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('供应商是谁？')).toBeVisible()

  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('杭州供应商')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('采购入库信息已齐')).toBeVisible()

  await page.getByRole('button', { name: '确认提交' }).click()
  await expect(page.getByRole('button', { name: '采购入库' })).toBeVisible()
  await expect(page.locator('span').filter({ hasText: '待审核' }).first()).toBeVisible()

  await page.getByRole('button', { name: '审核通过' }).click()
  await expect(page.getByText('已完成').first()).toBeVisible()

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('应付账款')).toBeVisible()
  const payableCard = page.getByRole('button', { name: /杭州供应商/ }).first()
  await expect(payableCard).toBeVisible()
  await expect(payableCard).toContainText('¥16.00')
})

test.skip('chat draft edits change purchase document before approval (M3 chat module pending)', async ({ page }) => {
  const suffix = Date.now().toString().slice(-6)
  const supplier = `改稿供应商${suffix}`

  await ensureOwner(page)
  await page.getByRole('button', { name: '问答录单' }).click()
  const chatInput = page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶')

  await chatInput.fill('入库')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('要入库哪些商品？')).toBeVisible()
  await chatInput.fill('可乐 5 3.2')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('供应商是谁？')).toBeVisible()
  await chatInput.fill(supplier)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('采购入库信息已齐')).toBeVisible()
  await chatInput.fill('改数量 8')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('数量：8')).toBeVisible()
  await chatInput.fill('改单价 4.5')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('单价：¥4.50')).toBeVisible()
  await chatInput.fill('加备注 急单')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('急单')).toBeVisible()
  await page.getByRole('button', { name: '确认提交' }).click()
  await page.getByRole('button', { name: '采购入库' }).click()
  await expect(page.getByText(supplier)).toBeVisible()
  await expect(page.getByText('数量：8 · 单价：¥4.50')).toBeVisible()
  await expect(page.getByText('含税合计 ¥36.00')).toBeVisible()
})

test.skip('create sales outbound and register receipt (legacy settlement UI pending)', async ({ page, request }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `纸巾${suffix}`
  const supplier = `销售供应商${suffix}`
  const customer = `零售客户${suffix}`
  const receiptProofPath = testInfo.outputPath('receipt-proof.pdf')

  await fs.writeFile(receiptProofPath, '%PDF-1.4\nreceipt proof\n', 'utf8')

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 10,
    unitPriceCents: 500,
  })
  await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 3,
    unitPriceCents: 800,
  })

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('应收账款')).toBeVisible()
  await page.getByRole('button', { name: new RegExp(customer) }).click()
  await page.getByLabel('金额（元）').fill('10')
  await page.getByLabel('备注').fill('部分收款')
  await page.getByLabel('凭证附件').fill('微信回单 20260323')
  await page.getByLabel('上传凭证文件').setInputFiles(receiptProofPath)
  await expect(page.getByText('凭证已上传：receipt-proof.pdf')).toBeVisible()
  await page.getByRole('button', { name: '登记收款' }).click()

  await expect(page.getByText('收款 · ¥10.00')).toBeVisible()
  await expect(page.getByText('部分收款')).toBeVisible()
  await expect(page.getByText('微信回单 20260323', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'receipt-proof.pdf' })).toBeVisible()
})

test.skip('create sales return and view payable ledger (legacy settlement UI pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `可颂${suffix}`
  const supplier = `退货供应商${suffix}`
  const customer = `退货客户${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 8,
    unitPriceCents: 400,
  })
  const sale = await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 2,
    unitPriceCents: 750,
  })

  await apiSubmitAndApproveSalesReturnForSource(request, token, sale.docId)

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('应付账款')).toBeVisible()
  await expect(page.getByRole('button', { name: new RegExp(`${customer}.*SR-`) }).first()).toBeVisible()
})

test.skip('create purchase return and view supplier receivable ledger (legacy settlement UI pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `牛奶${suffix}`
  const supplier = `供货商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 6,
    unitPriceCents: 420,
  })

  await apiSubmitAndApprovePurchaseReturnForSource(request, token, purchase.docId)

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('应收账款')).toBeVisible()
  await expect(page.getByRole('button', { name: new RegExp(`${supplier}.*PR-`) }).first()).toBeVisible()
})

test.skip('completed purchase can open purchase return draft from detail action button (document UI placeholder)', async ({
  page,
  request,
}) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `按钮退货牛奶${suffix}`
  const supplier = `按钮退货供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 6,
    unitPriceCents: 420,
  })

  await page.getByRole('button', { name: '采购入库' }).click()
  await page.getByRole('button', { name: new RegExp(purchase.docNo) }).click()
  await expect(page.getByRole('button', { name: '生成采购退货单' })).toBeVisible()

  await page.getByRole('button', { name: '生成采购退货单' }).click()
  await expect(page.getByText('退货明细')).toBeVisible()
  await expect(page.getByText(product).first()).toBeVisible()
  await expect(page.getByRole('button', { name: '生成退货单' })).toBeVisible()
})

test.skip('completed sales can open sales return draft from detail action button (document UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `按钮销售退货商品${suffix}`
  const supplier = `按钮销售退货供应商${suffix}`
  const customer = `按钮销售退货客户${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 8,
    unitPriceCents: 400,
  })
  const sale = await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 3,
    unitPriceCents: 750,
  })

  await page.getByRole('button', { name: '销售出库' }).click()
  await page.getByRole('button', { name: new RegExp(sale.docNo) }).click()
  await expect(page.getByRole('button', { name: '生成销售退货单' })).toBeVisible()

  await page.getByRole('button', { name: '生成销售退货单' }).click()
  await expect(page.getByText('退货明细')).toBeVisible()
  await expect(page.getByText(product).first()).toBeVisible()
  await expect(page.getByRole('button', { name: '生成退货单' })).toBeVisible()
})

test.skip('register payable payment for supplier ledger (legacy settlement UI pending)', async ({ page, request }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `咖啡豆${suffix}`
  const supplier = `付款供应商${suffix}`
  const paymentProofPath = testInfo.outputPath('payment-proof.pdf')

  await fs.writeFile(paymentProofPath, '%PDF-1.4\npayment proof\n', 'utf8')

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 5,
    unitPriceCents: 600,
  })

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('应付账款')).toBeVisible()
  await page.getByRole('button', { name: new RegExp(supplier) }).click()
  await page.getByLabel('金额（元）').fill('12')
  await page.getByLabel('备注').fill('部分付款')
  await page.getByLabel('凭证附件').fill('付款回单 20260323')
  await page.getByLabel('上传凭证文件').setInputFiles(paymentProofPath)
  await expect(page.getByText('凭证已上传：payment-proof.pdf')).toBeVisible()
  await page.getByRole('button', { name: '登记付款' }).click()

  await expect(page.getByText('付款已登记，已记录 2 条凭证')).toBeVisible()
  await expect(page.getByText('付款 · ¥12.00')).toBeVisible()
  await expect(page.getByText('部分付款')).toBeVisible()
  await expect(page.getByText('付款回单 20260323')).toBeVisible()
  await expect(page.getByRole('button', { name: 'payment-proof.pdf' })).toBeVisible()
})

test.skip('settlement reconciliation exports download workbook files (settlement UI placeholder)', async ({ page, request }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `导出可乐${suffix}`
  const supplier = `导出供应商${suffix}`
  const customer = `导出客户${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 8,
    unitPriceCents: 320,
  })
  await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 4,
    unitPriceCents: 680,
  })

  await page.getByRole('button', { name: '结算' }).click()
  await expect(page.getByText('对账摘要')).toBeVisible()

  const customerDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出客户对账单' }).click()
  const customerDownload = await customerDownloadPromise
  const customerPath = testInfo.outputPath(customerDownload.suggestedFilename())
  await customerDownload.saveAs(customerPath)
  const customerStat = await fs.stat(customerPath)
  expect(customerDownload.suggestedFilename()).toMatch(/^cloudpsi-customers-reconciliation-.*\.xlsx$/)
  expect(customerStat.size).toBeGreaterThan(0)

  const supplierDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出供应商对账单' }).click()
  const supplierDownload = await supplierDownloadPromise
  const supplierPath = testInfo.outputPath(supplierDownload.suggestedFilename())
  await supplierDownload.saveAs(supplierPath)
  const supplierStat = await fs.stat(supplierPath)
  expect(supplierDownload.suggestedFilename()).toMatch(/^cloudpsi-suppliers-reconciliation-.*\.xlsx$/)
  expect(supplierStat.size).toBeGreaterThan(0)
})

test.skip('dashboard operations report export downloads workbook file (legacy dashboard export UI pending)', async ({
  page,
  request,
}, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `报表可乐${suffix}`
  const supplier = `报表供应商${suffix}`
  const customer = `报表客户${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 9,
    unitPriceCents: 300,
  })
  await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 4,
    unitPriceCents: 650,
  })

  await page.getByRole('link', { name: '经营看板' }).click()
  await expect(page.getByText('经营趋势')).toBeVisible()

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出经营报表' }).click()
  const download = await downloadPromise
  const reportPath = testInfo.outputPath(download.suggestedFilename())
  await download.saveAs(reportPath)
  const stat = await fs.stat(reportPath)

  expect(download.suggestedFilename()).toMatch(/^cloudpsi-dashboard-operations-report-.*\.xlsx$/)
  expect(stat.size).toBeGreaterThan(0)
})

test.skip('purchase document print preview opens popup (document UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `打印可乐${suffix}`
  const supplier = `打印供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 6,
    unitPriceCents: 320,
  })

  await page.getByRole('button', { name: '采购入库' }).click()
  await page.getByRole('button', { name: new RegExp(purchase.docNo) }).click()
  await expect(page.getByText(purchase.docNo).first()).toBeVisible()

  const popupPromise = page.waitForEvent('popup')
  await page.getByRole('button', { name: '打印采购单' }).click()
  const popup = await popupPromise
  await expect(popup.getByText('CloudPSI Print Preview')).toBeVisible()
  await expect(popup.getByText('采购入库单')).toBeVisible()
  await expect(popup.getByText(purchase.docNo)).toBeVisible()
  await expect(popup.getByRole('button', { name: '打印此单' })).toBeVisible()
})

test.skip('purchase document detail export downloads workbook file (document UI placeholder)', async ({ page, request }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `导出详情可乐${suffix}`
  const supplier = `导出详情供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 5,
    unitPriceCents: 320,
  })

  await page.getByRole('button', { name: '采购入库' }).click()
  await page.getByRole('button', { name: new RegExp(purchase.docNo) }).click()
  await expect(page.getByText(purchase.docNo).first()).toBeVisible()

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出采购明细' }).click()
  const download = await downloadPromise
  const workbookPath = testInfo.outputPath(download.suggestedFilename())
  await download.saveAs(workbookPath)
  const stat = await fs.stat(workbookPath)

  expect(download.suggestedFilename()).toMatch(/^cloudpsi-purchase-inbound-PI-.*\.xlsx$/)
  expect(stat.size).toBeGreaterThan(0)
})

test('inventory exports download workbook files', async ({ page, request }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `库存导出可乐${suffix}`
  const supplier = `库存导出供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 7,
    unitPriceCents: 320,
  })

  await page.getByRole('link', { name: '实时库存' }).click()
  await expect(page.getByRole('heading', { name: '实时库存' })).toBeVisible()

  const inventoryDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出 Excel' }).click()
  const inventoryDownload = await inventoryDownloadPromise
  const inventoryPath = testInfo.outputPath(inventoryDownload.suggestedFilename())
  await inventoryDownload.saveAs(inventoryPath)
  const inventoryStat = await fs.stat(inventoryPath)
  expect(inventoryDownload.suggestedFilename()).toMatch(/^cloudpsi-inventory.*\.xlsx$/)
  expect(inventoryStat.size).toBeGreaterThan(0)

  await page.getByRole('link', { name: '库存流水' }).click()
  await expect(page.getByRole('heading', { name: '库存流水' })).toBeVisible()

  const movementDownloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出 Excel' }).click()
  const movementDownload = await movementDownloadPromise
  const movementPath = testInfo.outputPath(movementDownload.suggestedFilename())
  await movementDownload.saveAs(movementPath)
  const movementStat = await fs.stat(movementPath)
  expect(movementDownload.suggestedFilename()).toMatch(/^cloudpsi-stock-movements.*\.xlsx$/)
  expect(movementStat.size).toBeGreaterThan(0)
})

test('product import uploads csv and refreshes master data list', async ({ page }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const productName = `导入燕麦奶${suffix}`
  const skuCode = `OAT-${suffix}`
  const csvPath = testInfo.outputPath('products-import.csv')

  await fs.writeFile(
    csvPath,
    `商品名称,SKU,分类,单位,默认采购价,默认销售价,默认税率,低库存阈值,状态\n${productName},${skuCode},饮料,盒,5.6,8.8,13,4,active\n坏数据,BAD-${suffix},饮料,盒,abc,8.8,13,4,active\n`,
    'utf8',
  )

  await ensureOwner(page)
  await page.getByRole('link', { name: '商品' }).click()
  await expect(page.getByRole('heading', { name: '商品档案' })).toBeVisible()

  await page.getByRole('button', { name: '批量导入' }).click()
  const dialog = page.getByRole('dialog', { name: '批量导入商品' })
  await expect(dialog).toBeVisible()
  await dialog.locator('input[type="file"]').setInputFiles(csvPath)
  await expect(page.getByText('导入完成：新增 1，更新 0，失败 1')).toBeVisible()
  await expect(dialog.getByText(productName)).toBeVisible()
  await expect(dialog.getByText('坏数据')).toBeVisible()
  await dialog.locator('[data-slot="dialog-footer"]').getByRole('button', { name: '关闭', exact: true }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByText(productName, { exact: true })).toBeVisible()
  await expect(page.getByText(new RegExp(skuCode)).first()).toBeVisible()
})

test('supplier import uploads csv and refreshes supplier list', async ({ page }, testInfo) => {
  const suffix = Date.now().toString().slice(-6)
  const supplierName = `导入供应商${suffix}`
  const supplierPath = testInfo.outputPath('suppliers-import.csv')

  await fs.writeFile(
    supplierPath,
    `名称,联系人,电话,邮箱,地址,税号,账期,状态\n${supplierName},老王,13300000000,test@example.com,杭州,TAX-${suffix},30,active\n`,
    'utf8',
  )

  await ensureOwner(page)
  await page.getByRole('link', { name: '供应商', exact: true }).click()
  await expect(page.getByRole('heading', { name: '供应商档案' })).toBeVisible()

  await page.getByRole('button', { name: '批量导入' }).click()
  const dialog = page.getByRole('dialog', { name: '批量导入供应商' })
  await expect(dialog).toBeVisible()
  await dialog.locator('input[type="file"]').setInputFiles(supplierPath)
  await expect(page.getByText('供应商导入完成：新增 1，更新 0，失败 0')).toBeVisible()
  await dialog.locator('[data-slot="dialog-footer"]').getByRole('button', { name: '关闭', exact: true }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByText(supplierName, { exact: true })).toBeVisible()
})

test('product import template downloads workbook file', async ({ page }, testInfo) => {
  await ensureOwner(page)
  await page.getByRole('link', { name: '商品' }).click()
  await expect(page.getByRole('heading', { name: '商品档案' })).toBeVisible()
  await page.getByRole('button', { name: '批量导入' }).click()
  const dialog = page.getByRole('dialog', { name: '批量导入商品' })
  await expect(dialog).toBeVisible()

  const downloadPromise = page.waitForEvent('download')
  await dialog.getByRole('button', { name: '下载模板' }).click()
  const download = await downloadPromise
  const filePath = testInfo.outputPath(download.suggestedFilename())
  await download.saveAs(filePath)
  const stat = await fs.stat(filePath)

  expect(download.suggestedFilename()).toMatch(/^cloudpsi-products.*template.*\.xlsx$/)
  expect(stat.size).toBeGreaterThan(0)
})

test.skip('owner can invite member and invited account can log in (user admin UI placeholder)', async ({ page }) => {
  const suffix = Date.now().toString().slice(-6)
  const memberEmail = `invited-${suffix}@example.com`
  const memberPassword = 'password123'
  const memberNickname = `新成员${suffix}`

  await ensureOwner(page)
  await page.getByRole('button', { name: '成员' }).click()
  await expect(page.getByText('成员与权限')).toBeVisible()

  await page.getByLabel('邮箱').fill(memberEmail)
  await page.getByLabel('昵称').fill(memberNickname)
  await page.getByLabel('临时密码').fill(memberPassword)
  await chooseSelectOption(page, '邀请角色', '销售')
  await page.getByRole('button', { name: '邀请成员' }).click()
  await expect(page.getByText(memberNickname)).toBeVisible()

  await page.getByRole('button', { name: '退出' }).click()
  await page.getByLabel('邮箱').fill(memberEmail)
  await page.getByLabel('密码').fill(memberPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByText(`${memberNickname} · 销售`)).toBeVisible()
})

test.skip('owner can deactivate member and inactive account cannot log in (user admin UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const memberEmail = `inactive-${suffix}@example.com`
  const memberPassword = 'password123'
  const memberNickname = `停用成员${suffix}`

  await apiRegisterLocalUser(request, {
    email: memberEmail,
    password: memberPassword,
    nickname: memberNickname,
  })

  await ensureOwner(page)
  await page.getByRole('button', { name: '成员' }).click()
  await expect(page.getByText('成员与权限')).toBeVisible()

  const userCard = page.locator('div').filter({ hasText: memberEmail }).first()
  await expect(userCard).toBeVisible()
  await page.getByLabel(`${memberEmail} 停用账号`).click()
  await expect(userCard.getByText('已停用', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: '退出' }).click()
  await page.getByLabel('邮箱').fill(memberEmail)
  await page.getByLabel('密码').fill(memberPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByText('当前账号已停用')).toBeVisible()
})

test.skip('owner can reset member password and new password can log in (user admin UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const memberEmail = `reset-${suffix}@example.com`
  const oldPassword = 'password123'
  const newPassword = 'password456'
  const memberNickname = `重置成员${suffix}`

  await apiRegisterLocalUser(request, {
    email: memberEmail,
    password: oldPassword,
    nickname: memberNickname,
  })

  await ensureOwner(page)
  await page.getByRole('button', { name: '成员' }).click()
  await page.getByLabel(`${memberEmail} 新密码`).fill(newPassword)
  await page.getByLabel(`${memberEmail} 重置密码`).click()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(memberEmail)
  await page.getByLabel('密码').fill(oldPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByText('邮箱或密码不对，请重新输入')).toBeVisible()

  await page.getByLabel('密码').fill(newPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByText(`${memberNickname} · 仓库`)).toBeVisible()
})

test.skip('audit log shows member invite and status changes (audit UI placeholder)', async ({ page }) => {
  const suffix = Date.now().toString().slice(-6)
  const memberEmail = `audit-member-${suffix}@example.com`
  const memberPassword = 'password123'
  const memberNickname = `审计成员${suffix}`

  await ensureOwner(page)
  await page.getByRole('button', { name: '成员' }).click()
  await page.getByLabel('邮箱').fill(memberEmail)
  await page.getByLabel('昵称').fill(memberNickname)
  await page.getByLabel('临时密码').fill(memberPassword)
  await chooseSelectOption(page, '邀请角色', '采购')
  await page.getByRole('button', { name: '邀请成员' }).click()
  await page.getByLabel(`${memberEmail} 停用账号`).click()

  await page.getByRole('button', { name: '记录' }).click()
  await expect(page.getByText('创建成员').first()).toBeVisible()
  await expect(page.getByText('修改账号状态').first()).toBeVisible()
  await expect(page.getByText(`成员账号 · ${memberEmail}`).first()).toBeVisible()
})

test.skip('chat can create master data and query stock/documents (M3 chat module pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `燕麦奶${suffix}`
  const supplier = `聊天供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const pendingPurchase = await apiCreateAndSubmitPurchase(request, token, {
    supplier,
    product,
    qty: 4,
    unitPriceCents: 520,
  })
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 7,
    unitPriceCents: 520,
  })

  await page.getByRole('button', { name: '问答录单' }).click()
  const chatInput = page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶')

  await chatInput.fill(`建商品 ${product}建档`)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText(`已准备商品档案：${product}建档。`)).toBeVisible()

  await page.getByRole('button', { name: '结束会话' }).click()
  await page.getByRole('button', { name: '新建会话' }).click()
  await chatInput.fill(`查库存 ${product}`)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText(new RegExp(`和“${product}”相关的库存：${product}：7`))).toBeVisible()

  await page.getByRole('button', { name: '结束会话' }).click()
  await page.getByRole('button', { name: '新建会话' }).click()
  await chatInput.fill('查单据 采购 待审核')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText(new RegExp(pendingPurchase.docNo))).toBeVisible()

  await page.getByRole('button', { name: '主数据' }).click()
  await expect(page.getByText(`${product}建档`)).toBeVisible()
})

test.skip('chat purchase return can adjust quantity before commit (M3 chat module pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `退货奶${suffix}`
  const supplier = `聊天退货供应商${suffix}`

  await ensureOwner(page)
  const token = await getAccessToken(page)
  const purchase = await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 6,
    unitPriceCents: 430,
  })

  await page.getByRole('button', { name: '问答录单' }).click()
  const chatInput = page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶')

  await chatInput.fill('采购退货')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('要退哪张采购单？')).toBeVisible()

  await chatInput.fill(purchase.docNo)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('采购退货信息已齐')).toBeVisible()
  await expect(page.getByText(product)).toBeVisible()

  await chatInput.fill('改数量 2')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('数量：2')).toBeVisible()

  await page.getByRole('button', { name: '确认提交' }).click()
  await page.getByRole('button', { name: '采购退货' }).click()
  await expect(page.getByText(new RegExp(`${supplier}.*原单`)).first()).toBeVisible()
  await expect(page.getByText('数量：2 · 单价：¥4.30')).toBeVisible()
  await expect(page.getByText('合计 ¥8.60')).toBeVisible()
})

test.skip('dashboard shows latest seeded business activity (covered by dashboard.spec.ts current UI)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `看板可乐${suffix}`
  const supplier = `看板供应商${suffix}`
  const customer = `看板客户${suffix}`

  await ensureOwner(page)
  await page.getByRole('link', { name: '经营看板' }).click()
  const purchaseBefore = await readMoneyCard(page, '近30天采购')
  const salesBefore = await readMoneyCard(page, '近30天销售')
  const profitBefore = await readMoneyCard(page, '近30天毛利')

  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 9,
    unitPriceCents: 300,
  })
  await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 4,
    unitPriceCents: 650,
  })

  await page.getByRole('link', { name: '经营看板' }).click()
  await expect(page.getByText('经营趋势')).toBeVisible()
  await page.getByRole('button', { name: '刷新' }).click()
  await expect.poll(() => readMoneyCard(page, '近30天采购')).toBeCloseTo(purchaseBefore + 27, 2)
  await expect.poll(() => readMoneyCard(page, '近30天销售')).toBeCloseTo(salesBefore + 26, 2)
  await expect.poll(() => readMoneyCard(page, '近30天毛利')).toBeCloseTo(profitBefore + 14, 2)
})

test.skip('dashboard updates without refresh after another session approves purchase (covered by dashboard.spec.ts current UI)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `跨端采购商品${suffix}`
    const supplier = `跨端供应商${suffix}`
    const purchaseBefore = await readMoneyCard(observerPage, '近30天采购')

    await apiCreateProduct(request, actorToken, {
      name: product,
      defaultPurchasePriceCents: 270,
      defaultSalePriceCents: 460,
    })
    await apiCreateAndApprovePurchase(request, actorToken, {
      supplier,
      product,
      qty: 5,
      unitPriceCents: 270,
    })

    await expect.poll(() => readMoneyCard(observerPage, '近30天采购')).toBeCloseTo(purchaseBefore + 13.5, 2)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('purchase detail action buttons update without refresh after another session approves document (document UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `右侧按钮商品${suffix}`
    const supplier = `右侧按钮供应商${suffix}`
    const pendingPurchase = await apiCreateAndSubmitPurchase(request, actorToken, {
      supplier,
      product,
      qty: 4,
      unitPriceCents: 520,
    })

    await observerPage.getByRole('button', { name: '采购入库' }).click()
    await expect(observerPage.getByRole('button', { name: new RegExp(pendingPurchase.docNo) })).toBeVisible()
    await observerPage.getByRole('button', { name: new RegExp(pendingPurchase.docNo) }).click()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '生成采购退货单' })).toHaveCount(0)

    const approveResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${pendingPurchase.docId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}`, 'Idempotency-Key': `purchase-approve-${Date.now()}-${Math.random()}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(observerPage.getByText('已完成').first()).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '生成采购退货单' })).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toHaveCount(0)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('sales detail action buttons update without refresh after another session approves document (document UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `销售按钮商品${suffix}`
    const supplier = `销售按钮供应商${suffix}`
    const customer = `销售按钮客户${suffix}`

    await apiCreateAndApprovePurchase(request, actorToken, {
      supplier,
      product,
      qty: 9,
      unitPriceCents: 480,
    })
    const pendingSales = await apiCreateAndSubmitSales(request, actorToken, {
      customer,
      product,
      qty: 3,
      unitPriceCents: 880,
    })

    await observerPage.getByRole('button', { name: '销售出库' }).click()
    await expect(observerPage.getByRole('button', { name: new RegExp(pendingSales.docNo) })).toBeVisible()
    await observerPage.getByRole('button', { name: new RegExp(pendingSales.docNo) }).click()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '生成销售退货单' })).toHaveCount(0)

    const approveResponse = await request.post(`${backendBaseUrl}/sales-outbounds/${pendingSales.docId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(observerPage.getByText('已完成').first()).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '生成销售退货单' })).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toHaveCount(0)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('purchase return detail action buttons update without refresh after another session approves document (document UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `退货按钮商品${suffix}`
    const supplier = `退货按钮供应商${suffix}`
    const purchase = await apiCreateAndApprovePurchase(request, actorToken, {
      supplier,
      product,
      qty: 5,
      unitPriceCents: 430,
    })
    const pendingReturn = await apiCreateAndSubmitPurchaseReturnForSource(request, actorToken, purchase.docId)

    await observerPage.getByRole('button', { name: '采购退货' }).click()
    await expect(observerPage.getByRole('button', { name: new RegExp(pendingReturn.itemNo) })).toBeVisible()
    await observerPage.getByRole('button', { name: new RegExp(pendingReturn.itemNo) }).click()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toBeVisible()

    const approveResponse = await request.post(`${backendBaseUrl}/purchase-returns/${pendingReturn.itemId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(observerPage.getByText('已完成').first()).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toHaveCount(0)
    await expect(observerPage.getByRole('button', { name: '作废' })).toHaveCount(0)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('count detail action buttons update without refresh after another session approves document (document UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `盘点按钮商品${suffix}`
    const pendingCount = await apiCreateAndSubmitStockCount(request, actorToken, {
      product,
      countQty: 3,
      remark: '盘点按钮联动',
    })

    await observerPage.getByRole('button', { name: '盘点' }).click()
    await expect(observerPage.getByRole('button', { name: new RegExp(pendingCount.docNo) })).toBeVisible()
    await observerPage.getByRole('button', { name: new RegExp(pendingCount.docNo) }).click()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toBeVisible()

    const approveResponse = await request.post(`${backendBaseUrl}/stock-counts/${pendingCount.docId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(observerPage.getByText('已完成').first()).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toHaveCount(0)
    await expect(observerPage.getByRole('button', { name: '作废' })).toHaveCount(0)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('adjust detail action buttons update without refresh after another session approves document (document UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `调整按钮商品${suffix}`
    const pendingAdjust = await apiCreateAndSubmitStockAdjust(request, actorToken, {
      product,
      qtyDelta: 2,
      reason: '盘亏修正',
      remark: '调整按钮联动',
    })

    await observerPage.getByRole('button', { name: '调整' }).click()
    await expect(observerPage.getByRole('button', { name: new RegExp(pendingAdjust.docNo) })).toBeVisible()
    await observerPage.getByRole('button', { name: new RegExp(pendingAdjust.docNo) }).click()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toBeVisible()

    const approveResponse = await request.post(`${backendBaseUrl}/stock-adjusts/${pendingAdjust.docId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(observerPage.getByText('已完成').first()).toBeVisible()
    await expect(observerPage.getByRole('button', { name: '审核通过' })).toHaveCount(0)
    await expect(observerPage.getByRole('button', { name: '作废' })).toHaveCount(0)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('settlement right panel updates without refresh after another session registers payment (settlement UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `结算联动商品${suffix}`
    const supplier = `结算联动供应商${suffix}`
    const purchase = await apiCreateAndApprovePurchase(request, actorToken, {
      supplier,
      product,
      qty: 5,
      unitPriceCents: 600,
    })

    const ledgerListResponse = await request.get(`${backendBaseUrl}/settlements/payables`, {
      headers: { Authorization: `Bearer ${actorToken}` },
    })
    expect(ledgerListResponse.ok()).toBeTruthy()
    const ledgerListPayload = await ledgerListResponse.json()
    const ledger = ledgerListPayload.data.items.find(
      (item: { source_doc_no: string; counterparty_name: string }) =>
        item.source_doc_no === purchase.docNo && item.counterparty_name === supplier,
    )
    expect(ledger).toBeTruthy()

    await observerPage.getByRole('button', { name: '结算' }).click()
    await observerPage.getByRole('button', { name: new RegExp(supplier) }).click()
    const settlementPanel = observerPage.locator('article').filter({ hasText: '账款操作' }).first()
    await expect(settlementPanel.getByText(`未结 ¥30.00`)).toBeVisible()
    await expect(settlementPanel.getByText('付款 · ¥12.00')).toHaveCount(0)

    const paymentResponse = await request.post(`${backendBaseUrl}/settlements/payables/${ledger.id}/payments`, {
      headers: {
        Authorization: `Bearer ${actorToken}`,
        'Idempotency-Key': `e2e-payment-${Date.now()}`,
      },
      data: {
        amount_cents: 1200,
        remark: '跨会话付款',
        attachments: [],
      },
    })
    expect(paymentResponse.ok()).toBeTruthy()

    await expect(settlementPanel.getByText(`未结 ¥18.00`)).toBeVisible()
    await expect(settlementPanel.getByText('付款 · ¥12.00')).toBeVisible()
    await expect(settlementPanel.getByText('跨会话付款')).toBeVisible()
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('team member status updates without refresh after another session disables account (user admin UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const memberEmail = `team-sync-${suffix}@example.com`
    const createdUser = await apiCreateManagedUser(request, actorToken, {
      email: memberEmail,
      nickname: `联动成员${suffix}`,
      password: 'password123',
      role: 'seller',
    })

    await observerPage.getByRole('button', { name: '成员' }).click()
    const userCard = observerPage.locator('div.rounded-xl').filter({ hasText: memberEmail }).first()
    await expect(userCard.getByText('启用中')).toBeVisible()
    await expect(userCard.getByLabel(`${memberEmail} 停用账号`)).toBeVisible()

    const disableResponse = await request.patch(`${backendBaseUrl}/users/${createdUser.id}/status`, {
      headers: { Authorization: `Bearer ${actorToken}` },
      data: { status: 'inactive' },
    })
    expect(disableResponse.ok()).toBeTruthy()

    await expect(userCard.getByText('已停用')).toBeVisible()
    await expect(userCard.getByLabel(`${memberEmail} 启用账号`)).toBeVisible()
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('dashboard alert panel updates without refresh after another session creates pending purchase (covered by dashboard.spec.ts current UI)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `待办联动商品${suffix}`
    const supplier = `待办联动供应商${suffix}`

    await observerPage.getByRole('link', { name: '经营看板' }).click()
    const alertPanel = observerPage.locator('article').filter({ hasText: '预警与待办' }).first()
    const initialAlerts = await alertPanel.locator('div.rounded-xl').count()

    const pendingPurchase = await apiCreateAndSubmitPurchase(request, actorToken, {
      supplier,
      product,
      qty: 2,
      unitPriceCents: 510,
    })

    await expect(alertPanel.getByText(new RegExp(pendingPurchase.docNo))).toBeVisible()
    await expect.poll(() => alertPanel.locator('div.rounded-xl').count()).toBeGreaterThanOrEqual(initialAlerts + 1)
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('audit page updates without refresh after another session approves purchase (audit UI placeholder)', async ({
  browser,
  request,
}) => {
  const observerContext = await browser.newContext()
  const actorContext = await browser.newContext()
  const observerPage = await observerContext.newPage()
  const actorPage = await actorContext.newPage()

  try {
    await ensureOwner(observerPage)
    await ensureOwner(actorPage)

    const actorToken = await getAccessToken(actorPage)
    const suffix = Date.now().toString().slice(-6)
    const product = `审计联动商品${suffix}`
    const supplier = `审计联动供应商${suffix}`
    const pendingPurchase = await apiCreateAndSubmitPurchase(request, actorToken, {
      supplier,
      product,
      qty: 4,
      unitPriceCents: 520,
    })

    await observerPage.getByRole('button', { name: '记录' }).click()
    const auditSection = observerPage.locator('section').filter({ hasText: '操作记录' }).first()

    const approveResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${pendingPurchase.docId}/approve`, {
      headers: { Authorization: `Bearer ${actorToken}`, 'Idempotency-Key': `purchase-approve-${Date.now()}-${Math.random()}` },
    })
    expect(approveResponse.ok()).toBeTruthy()

    await expect(auditSection.getByText('审核采购入库').first()).toBeVisible()
    await expect(auditSection.getByText(pendingPurchase.docNo).first()).toBeVisible()
  } finally {
    await actorContext.close()
    await observerContext.close()
  }
})

test.skip('admin console updates dashboard alert policies (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const product = `控制台商品${suffix}`
  const supplier = `控制台供应商${suffix}`
  const customer = `控制台客户${suffix}`
  const oldOccurredAt = new Date(Date.now() - 3 * 24 * 60 * 60 * 1000).toISOString()

  await ensureOwner(page)
  const token = await getAccessToken(page)
  await apiCreateAndApprovePurchase(request, token, {
    supplier,
    product,
    qty: 5,
    unitPriceCents: 300,
    occurredAt: oldOccurredAt,
  })
  const overdueSale = await apiCreateAndApproveSales(request, token, {
    customer,
    product,
    qty: 2,
    unitPriceCents: 680,
    occurredAt: oldOccurredAt,
  })
  const pendingPurchase = await apiCreateAndSubmitPurchase(request, token, {
    supplier: `${supplier}-待审核`,
    product: `${product}-待审核`,
    qty: 1,
    unitPriceCents: 100,
    occurredAt: oldOccurredAt,
  })

  const alertsBeforeResponse = await request.get(`${backendBaseUrl}/dashboard/alerts?limit=50`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(alertsBeforeResponse.ok()).toBeTruthy()
  const alertsBefore = await alertsBeforeResponse.json()
  expect(JSON.stringify(alertsBefore)).toContain(overdueSale.docNo)
  expect(JSON.stringify(alertsBefore)).toContain(pendingPurchase.docNo)

  await page.getByRole('link', { name: '经营看板' }).click()
  await page.getByRole('button', { name: '刷新' }).click()
  await expect(page.getByText(`${overdueSale.docNo} 已逾期`).first()).toBeVisible()

  await page.getByRole('button', { name: '控制台' }).click()
  await expect(page.getByText('高级管理控制台')).toBeVisible()
  await page.getByLabel('pending_review_enabled').uncheck()
  await page.getByLabel('settlement_overdue_grace_days').fill('5')
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()

  const alertsAfterResponse = await request.get(`${backendBaseUrl}/dashboard/alerts?limit=50`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(alertsAfterResponse.ok()).toBeTruthy()
  const alertsAfter = await alertsAfterResponse.json()
  expect(JSON.stringify(alertsAfter)).not.toContain(pendingPurchase.docNo)

  await page.getByRole('link', { name: '经营看板' }).click()
  await page.getByRole('button', { name: '刷新' }).click()
  await expect(page.getByText(`${overdueSale.docNo} 已逾期`)).toHaveCount(0)
})

test.skip('admin console can disable auditor report exports end to end (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const auditorEmail = `auditor-${suffix}@example.com`
  const auditorPassword = 'password123'

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: auditorEmail,
    nickname: `审计员${suffix}`,
    password: auditorPassword,
    role: 'auditor',
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('auditor-export_reports').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(auditorEmail)
  await page.getByLabel('密码').fill(auditorPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await page.getByRole('link', { name: '经营看板' }).click()
  await expect(page.getByRole('button', { name: '导出经营报表' })).toHaveCount(0)

  const auditorToken = await apiLoginLocalUser(request, auditorEmail, auditorPassword)
  const exportResponse = await request.get(`${backendBaseUrl}/dashboard/reports/operations/export?days=30`, {
    headers: { Authorization: `Bearer ${auditorToken}` },
  })
  expect(exportResponse.status()).toBe(403)
})

test.skip('admin console can disable admin document cancellation end to end (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const adminEmail = `admin-cancel-${suffix}@example.com`
  const adminPassword = 'password123'
  const supplier = `作废供应商${suffix}`
  const product = `作废商品${suffix}`

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: adminEmail,
    nickname: `管理员${suffix}`,
    password: adminPassword,
    role: 'admin',
  })
  const pendingPurchase = await apiCreateAndSubmitPurchase(request, ownerToken, {
    supplier,
    product,
    qty: 1,
    unitPriceCents: 100,
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('admin-cancel_purchase_inbound').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(adminEmail)
  await page.getByLabel('密码').fill(adminPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await page.getByRole('button', { name: '采购入库' }).click()
  await page.getByRole('button', { name: pendingPurchase.docNo }).click()
  await expect(page.getByRole('button', { name: '作废' })).toHaveCount(0)

  const adminToken = await apiLoginLocalUser(request, adminEmail, adminPassword)
  const cancelResponse = await request.post(`${backendBaseUrl}/purchase-inbounds/${pendingPurchase.docId}/cancel`, {
    headers: { Authorization: `Bearer ${adminToken}`, 'Idempotency-Key': `purchase-cancel-${Date.now()}-${Math.random()}` },
  })
  expect(cancelResponse.status()).toBe(403)
})

test.skip('admin console can disable warehouse clerk document creation end to end (admin console UI placeholder)', async ({
  page,
  request,
}) => {
  const suffix = Date.now().toString().slice(-6)
  const clerkEmail = `clerk-create-${suffix}@example.com`
  const clerkPassword = 'password123'

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: clerkEmail,
    nickname: `仓库员${suffix}`,
    password: clerkPassword,
    role: 'warehouse_clerk',
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('warehouse_clerk-create_stock_count').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(clerkEmail)
  await page.getByLabel('密码').fill(clerkPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await page.getByRole('button', { name: '盘点' }).click()
  await expect(page.getByRole('button', { name: '新建盘点单' })).toHaveCount(0)

  const clerkToken = await apiLoginLocalUser(request, clerkEmail, clerkPassword)
  const createResponse = await request.post(`${backendBaseUrl}/stock-counts`, {
    headers: { Authorization: `Bearer ${clerkToken}` },
    data: {
      remark: '禁止录单',
      lines: [{ product_name: `盘点商品${suffix}`, count_qty: 1 }],
    },
  })
  expect(createResponse.status()).toBe(403)
})

test.skip('admin console can disable seller document submit end to end (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const sellerEmail = `seller-submit-${suffix}@example.com`
  const sellerPassword = 'password123'

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: sellerEmail,
    nickname: `销售员${suffix}`,
    password: sellerPassword,
    role: 'seller',
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('seller-submit_sales_outbound').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()

  const sellerToken = await apiLoginLocalUser(request, sellerEmail, sellerPassword)
  const createResponse = await request.post(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
    data: {
      customer_name: `提交客户${suffix}`,
      lines: [{ product_name: `提交商品${suffix}`, qty: 1, unit_price_cents: 500 }],
    },
  })
  expect(createResponse.ok()).toBeTruthy()
  const created = await createResponse.json()
  const docId = created.data.id as string
  const docNo = created.data.no as string

  await page.getByRole('button', { name: '退出' }).click()
  await page.getByLabel('邮箱').fill(sellerEmail)
  await page.getByLabel('密码').fill(sellerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await page.getByRole('button', { name: '销售出库' }).click()
  await page.getByRole('button', { name: docNo }).click()
  await expect(page.getByRole('button', { name: '提交审核' })).toHaveCount(0)

  const submitResponse = await request.post(`${backendBaseUrl}/sales-outbounds/${docId}/submit`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
  })
  expect(submitResponse.status()).toBe(403)
})

test.skip('admin console can disable buyer purchase price editing end to end (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const buyerEmail = `buyer-price-${suffix}@example.com`
  const buyerPassword = 'password123'
  const product = `采购限价商品${suffix}`

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: buyerEmail,
    nickname: `采购员${suffix}`,
    password: buyerPassword,
    role: 'buyer',
  })
  await apiCreateProduct(request, ownerToken, {
    name: product,
    defaultPurchasePriceCents: 320,
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('buyer-submit_purchase_inbound').check()
  await page.getByLabel('buyer-edit_purchase_price').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(buyerEmail)
  await page.getByLabel('密码').fill(buyerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.getByRole('button', { name: '采购入库' }).click()
  await expect(page.getByPlaceholder('按默认采购价')).toBeDisabled()
  await page.getByLabel('供应商').fill(`默认价供应商${suffix}`)
  await page.getByPlaceholder('商品名称').fill(product)
  await page.getByPlaceholder('数量').fill('2')
  await page.getByRole('button', { name: '新建采购单' }).click()
  await expect(page.getByText('采购单已创建')).toBeVisible()
  const buyerToken = await apiLoginLocalUser(request, buyerEmail, buyerPassword)
  const latestPurchaseListResponse = await request.get(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${buyerToken}` },
  })
  expect(latestPurchaseListResponse.ok()).toBeTruthy()
  const latestPurchaseList = await latestPurchaseListResponse.json()
  const latestPurchaseId = latestPurchaseList.data.items[0].id as string
  const latestPurchaseDetailResponse = await request.get(`${backendBaseUrl}/purchase-inbounds/${latestPurchaseId}`, {
    headers: { Authorization: `Bearer ${buyerToken}` },
  })
  expect(latestPurchaseDetailResponse.ok()).toBeTruthy()
  const latestPurchaseDetail = await latestPurchaseDetailResponse.json()
  expect(latestPurchaseDetail.data.lines[0].product_name).toBe(product)
  expect(latestPurchaseDetail.data.lines[0].unit_price_cents).toBe(320)

  const createResponse = await request.post(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${buyerToken}`, 'Idempotency-Key': `purchase-create-${Date.now()}-${Math.random()}` },
    data: {
      supplier_name: `越权供应商${suffix}`,
      lines: [{ product_name: product, qty: 1, unit_price_cents: 500 }],
    },
  })
  expect(createResponse.status()).toBe(403)
})

test.skip('admin console can disable seller sales price editing end to end (admin console UI placeholder)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const sellerEmail = `seller-price-${suffix}@example.com`
  const sellerPassword = 'password123'
  const product = `销售限价商品${suffix}`

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: sellerEmail,
    nickname: `销售员${suffix}`,
    password: sellerPassword,
    role: 'seller',
  })
  await apiCreateProduct(request, ownerToken, {
    name: product,
    defaultSalePriceCents: 680,
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('seller-submit_sales_outbound').check()
  await page.getByLabel('seller-edit_sales_price').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(sellerEmail)
  await page.getByLabel('密码').fill(sellerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.getByRole('button', { name: '销售出库' }).click()
  await expect(page.getByPlaceholder('按默认售价')).toBeDisabled()
  await page.getByLabel('客户').fill(`默认价客户${suffix}`)
  await page.getByPlaceholder('商品名称').fill(product)
  await page.getByPlaceholder('数量').fill('2')
  await page.getByRole('button', { name: '新建销售单' }).click()
  await expect(page.getByText('销售单已创建')).toBeVisible()
  const sellerToken = await apiLoginLocalUser(request, sellerEmail, sellerPassword)
  const latestSalesListResponse = await request.get(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
  })
  expect(latestSalesListResponse.ok()).toBeTruthy()
  const latestSalesList = await latestSalesListResponse.json()
  const latestSalesId = latestSalesList.data.items[0].id as string
  const latestSalesDetailResponse = await request.get(`${backendBaseUrl}/sales-outbounds/${latestSalesId}`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
  })
  expect(latestSalesDetailResponse.ok()).toBeTruthy()
  const latestSalesDetail = await latestSalesDetailResponse.json()
  expect(latestSalesDetail.data.lines[0].product_name).toBe(product)
  expect(latestSalesDetail.data.lines[0].unit_price_cents).toBe(680)

  const createResponse = await request.post(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
    data: {
      customer_name: `越权客户${suffix}`,
      lines: [{ product_name: product, qty: 1, unit_price_cents: 1000 }],
    },
  })
  expect(createResponse.status()).toBe(403)
})

test.skip('chat price permission rewrites buyer draft price to default (M3 chat module pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const buyerEmail = `buyer-chat-price-${suffix}@example.com`
  const buyerPassword = 'password123'
  const product = `问答采购商品${suffix}`

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: buyerEmail,
    nickname: `问答采购员${suffix}`,
    password: buyerPassword,
    role: 'buyer',
  })
  await apiCreateProduct(request, ownerToken, {
    name: product,
    defaultPurchasePriceCents: 320,
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('buyer-edit_purchase_price').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(buyerEmail)
  await page.getByLabel('密码').fill(buyerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()

  await page.getByRole('button', { name: '问答录单' }).click()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('入库')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('要入库哪些商品？请按 `商品名 数量 单价` 输入，例如：`可乐 24 3.2`。')).toBeVisible()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill(`${product} 2 4.5`)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('当前角色没有采购改价权限')).toBeVisible()
  await expect(page.getByText('数量：2 · 单价：¥3.20')).toBeVisible()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill(`问答采购供应商${suffix}`)
  await page.getByRole('button', { name: '发送' }).click()
  await page.getByRole('button', { name: '确认提交' }).click()
  await expect(page.getByText('当前账号没有执行该操作的权限')).toHaveCount(0)
  await expect(page.getByText('数量：2 · 单价：¥3.20')).toBeVisible()

  const buyerToken = await apiLoginLocalUser(request, buyerEmail, buyerPassword)
  const listResponse = await request.get(`${backendBaseUrl}/purchase-inbounds`, {
    headers: { Authorization: `Bearer ${buyerToken}` },
  })
  expect(listResponse.ok()).toBeTruthy()
  const listPayload = await listResponse.json()
  const latestId = listPayload.data.items[0].id as string
  const detailResponse = await request.get(`${backendBaseUrl}/purchase-inbounds/${latestId}`, {
    headers: { Authorization: `Bearer ${buyerToken}` },
  })
  expect(detailResponse.ok()).toBeTruthy()
  const detailPayload = await detailResponse.json()
  expect(detailPayload.data.lines[0].product_name).toBe(product)
  expect(detailPayload.data.lines[0].unit_price_cents).toBe(320)
})

test.skip('chat price permission rewrites seller draft price to default (M3 chat module pending)', async ({ page, request }) => {
  const suffix = Date.now().toString().slice(-6)
  const sellerEmail = `seller-chat-price-${suffix}@example.com`
  const sellerPassword = 'password123'
  const product = `问答销售商品${suffix}`

  await ensureOwner(page)
  const ownerToken = await getAccessToken(page)
  await apiCreateManagedUser(request, ownerToken, {
    email: sellerEmail,
    nickname: `问答销售员${suffix}`,
    password: sellerPassword,
    role: 'seller',
  })
  await apiCreateProduct(request, ownerToken, {
    name: product,
    defaultSalePriceCents: 680,
  })

  await page.getByRole('button', { name: '控制台' }).click()
  await page.getByLabel('seller-edit_sales_price').uncheck()
  await page.getByRole('button', { name: '保存控制台' }).click()
  await expect(page.getByText('控制台配置已保存')).toBeVisible()
  await page.getByRole('button', { name: '退出' }).click()

  await page.getByLabel('邮箱').fill(sellerEmail)
  await page.getByLabel('密码').fill(sellerPassword)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()

  await page.getByRole('button', { name: '问答录单' }).click()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill('出库')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('要出库哪些商品？请按 `商品名 数量 单价` 输入，例如：`纸巾 10 12.5`。')).toBeVisible()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill(`${product} 2 10`)
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.getByText('当前角色没有销售改价权限')).toBeVisible()
  await expect(page.getByText('数量：2 · 单价：¥6.80')).toBeVisible()
  await page.getByPlaceholder('例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶').fill(`问答零售客户${suffix}`)
  await page.getByRole('button', { name: '发送' }).click()
  await page.getByRole('button', { name: '确认提交' }).click()
  await expect(page.getByText('当前账号没有执行该操作的权限')).toHaveCount(0)
  await expect(page.getByText('数量：2 · 单价：¥6.80')).toBeVisible()

  const sellerToken = await apiLoginLocalUser(request, sellerEmail, sellerPassword)
  const listResponse = await request.get(`${backendBaseUrl}/sales-outbounds`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
  })
  expect(listResponse.ok()).toBeTruthy()
  const listPayload = await listResponse.json()
  const latestId = listPayload.data.items[0].id as string
  const detailResponse = await request.get(`${backendBaseUrl}/sales-outbounds/${latestId}`, {
    headers: { Authorization: `Bearer ${sellerToken}` },
  })
  expect(detailResponse.ok()).toBeTruthy()
  const detailPayload = await detailResponse.json()
  expect(detailPayload.data.lines[0].product_name).toBe(product)
  expect(detailPayload.data.lines[0].unit_price_cents).toBe(680)
})
