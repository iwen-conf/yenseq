import { execFileSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { expect, test } from '@playwright/test'

test('purchase UI recovers committed create, submit, approve and cancel after dropped responses', async ({ page, request }) => {
  const base = 'http://127.0.0.1:8115/api/v1'
  const login = await request.post(`${base}/auth/login`, { data: { email: 'owner_a@cloudpsi.local', password: 'password123' } })
  expect(login.ok()).toBeTruthy()
  const token = (await login.json()).data.access_token as string
  const supplier = `Recovery supplier ${randomUUID()}`
  const product = `Recovery SKU ${randomUUID()}`
  const headers = { Authorization: `Bearer ${token}` }
  const opening = await request.post(`${base}/purchase-inbounds`, {
    headers: { ...headers, 'Idempotency-Key': randomUUID() },
    data: { supplier_name: supplier, lines: [{ product_name: product, qty: 10, unit_price_cents: 1000 }] },
  })
  expect(opening.ok()).toBeTruthy()
  const openingDoc = (await opening.json()).data
  for (const action of ['submit', 'approve']) {
    const res = await request.post(`${base}/purchase-inbounds/${openingDoc.id}/${action}`, {
      headers: { ...headers, 'Idempotency-Key': randomUUID() },
    })
    expect(res.ok()).toBeTruthy()
  }

  await page.goto('/')
  await page.getByLabel('邮箱').fill('owner_a@cloudpsi.local')
  await page.getByLabel('密码').fill('password123')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()

  const attempts = new Map<string, string[]>()
  let createResponsesToDrop = 2
  await page.route(/\/api\/v1\/purchase-inbounds(?:\/[^/?]+\/(?:submit|approve|cancel))?$/, async (route) => {
    if (route.request().method() !== 'POST') return route.continue()
    const path = new URL(route.request().url()).pathname
    const keys = attempts.get(path) ?? []
    keys.push(route.request().headers()['idempotency-key'] ?? '')
    attempts.set(path, keys)
    if (keys.length <= (path === '/api/v1/purchase-inbounds' ? createResponsesToDrop : 1)) {
      const committed = await route.fetch()
      expect(committed.ok()).toBeTruthy()
      // The server commits; the browser receives a connection reset instead of that response.
      await route.abort('connectionreset')
    } else {
      await route.continue()
    }
  })

  async function createDraft() {
    await page.goto('/documents/purchase-inbounds')
    await page.getByRole('button', { name: '新建单据' }).click()
    const dialog = page.getByRole('dialog')
    await dialog.getByRole('combobox', { name: '供应商', exact: true }).click()
    await page.getByRole('option', { name: supplier, exact: true }).click()
    await dialog.getByRole('combobox', { name: '商品', exact: true }).click()
    await page.getByRole('option', { name: product, exact: true }).click()
    await dialog.getByLabel('数量', { exact: true }).fill('5')
    await dialog.getByLabel('单价', { exact: true }).fill('10')
    await dialog.getByRole('button', { name: '创建草稿', exact: true }).click()
    if (createResponsesToDrop === 2) {
      await expect(page.getByText('网络不太稳定，请检查后再试', { exact: true })).toBeVisible()
      await expect(dialog).toBeVisible()
      await expect(dialog.getByRole('button', { name: '创建草稿', exact: true })).toBeEnabled()
      expect(attempts.get('/api/v1/purchase-inbounds')).toHaveLength(2)
      await dialog.getByRole('button', { name: '创建草稿', exact: true }).click()
    }
    await expect(dialog).not.toBeVisible()
    await expect(page).toHaveURL(/\/documents\/purchase-inbounds\/[^/]+$/)
    return page.url().split('/').at(-1)!
  }

  const docID = await createDraft()
  const createKeys = attempts.get('/api/v1/purchase-inbounds')!
  expect(createKeys).toHaveLength(3)
  expect(new Set(createKeys).size).toBe(1)
  const conflict = await request.post(`${base}/purchase-inbounds`, {
    headers: { ...headers, 'Idempotency-Key': createKeys[0]! },
    data: { supplier_name: supplier, lines: [{ product_name: product, qty: 999, unit_price_cents: 1000 }] },
  })
  expect(conflict.status()).toBe(409)
  expect((await conflict.json()).error.code).toBe('IDEMPOTENCY_KEY_REUSED')
  await page.getByRole('button', { name: '提交', exact: true }).click()
  await expect(page.getByRole('button', { name: '审核通过', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '审核通过', exact: true }).click()
  await expect(page.getByText('已完成', { exact: true }).first()).toBeVisible()

  // A new successful create is a new intent; reset only the injection counter for this route.
  attempts.delete('/api/v1/purchase-inbounds')
  createResponsesToDrop = 1
  const canceledID = await createDraft()
  expect(attempts.get('/api/v1/purchase-inbounds')?.[0]).not.toBe(createKeys[0])
  await page.getByRole('button', { name: '作废', exact: true }).click()
  await expect(page.getByText('已作废', { exact: true }).first()).toBeVisible()
  for (const keys of attempts.values()) {
    expect(keys).toHaveLength(2)
    expect(keys[0]).not.toBe('')
    expect(keys[1]).toBe(keys[0])
  }
  expect(attempts.size).toBe(4)

  const facts = JSON.parse(
    execFileSync(
      'python3',
      [
        '-c',
        `
import json, sqlite3, sys
db = sqlite3.connect('file:/tmp/cloudpsi-e2e.db?mode=ro', uri=True)
doc, canceled, product, warehouse, supplier = sys.argv[1:]
def scalar(sql, *args):
    return db.execute(sql, args).fetchone()[0]
print(json.dumps({
 'stock': scalar('SELECT COALESCE(SUM(qty_delta),0) FROM stock_movements WHERE product_id=? AND warehouse_id=?', product, warehouse),
 'documents': scalar('SELECT COUNT(*) FROM purchase_inbounds WHERE supplier_name=?', supplier),
 'movement_count': scalar('SELECT COUNT(*) FROM stock_movements WHERE doc_id=?', doc),
 'payable_count': scalar('SELECT COUNT(*) FROM settlement_ledgers WHERE source_doc_id=?', doc),
 'payable': scalar('SELECT amount_due_cents FROM settlement_ledgers WHERE source_doc_id=?', doc),
 'audit_count': scalar("SELECT COUNT(*) FROM audit_logs WHERE doc_id=? AND action IN ('purchase_inbound.created','purchase_inbound.submitted','purchase_inbound.approved')", doc),
 'canceled_status': scalar('SELECT status FROM purchase_inbounds WHERE id=?', canceled),
 'canceled_movements': scalar('SELECT COUNT(*) FROM stock_movements WHERE doc_id=?', canceled),
 'canceled_payables': scalar('SELECT COUNT(*) FROM settlement_ledgers WHERE source_doc_id=?', canceled),
 'cancel_audit': scalar("SELECT COUNT(*) FROM audit_logs WHERE doc_id=? AND action='purchase_inbound.canceled'", canceled)
}))
`,
        docID,
        canceledID,
        openingDoc.lines[0].product_id,
        openingDoc.warehouse_id,
        supplier,
      ],
      { encoding: 'utf8' },
    ),
  )
  expect(facts).toEqual({
    stock: 15,
    documents: 3,
    movement_count: 1,
    payable_count: 1,
    payable: 5000,
    audit_count: 3,
    canceled_status: 'CANCELED',
    canceled_movements: 0,
    canceled_payables: 0,
    cancel_audit: 1,
  })
  console.info('purchase recovery SQL facts:', facts)
})
