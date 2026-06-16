#!/usr/bin/env node

const BASE_URL = process.env.CLOUDPSI_API_BASE_URL || 'http://127.0.0.1:8115/api/v1'
const PASSWORD = process.env.CLOUDPSI_QA_PASSWORD || 'password123'

const accounts = [
  ['owner', 'owner_a@cloudpsi.local'],
  ['store_manager', 'store_manager_a@cloudpsi.local'],
  ['store_clerk', 'store_clerk_a@cloudpsi.local'],
  ['product_lead', 'product_lead_a@cloudpsi.local'],
  ['operations_lead', 'operations_lead_a@cloudpsi.local'],
  ['supply_chain_lead', 'supply_chain_lead_a@cloudpsi.local'],
  ['buyer', 'qa_buyer_manual@cloudpsi.local'],
  ['seller', 'qa_seller_manual@cloudpsi.local'],
  ['warehouse_clerk', 'qa_warehouse_clerk_manual@cloudpsi.local'],
  ['auditor', 'qa_auditor_manual@cloudpsi.local'],
]

const requiredUsers = [
  ['qa_buyer_manual@cloudpsi.local', 'QA Buyer Manual', 'buyer'],
  ['qa_seller_manual@cloudpsi.local', 'QA Seller Manual', 'seller'],
  ['qa_warehouse_clerk_manual@cloudpsi.local', 'QA Warehouse Clerk Manual', 'warehouse_clerk'],
  ['qa_auditor_manual@cloudpsi.local', 'QA Auditor Manual', 'auditor'],
]

const receiveRoles = new Set(['owner', 'admin', 'buyer', 'warehouse_clerk', 'supply_chain_lead'])
const stockDocumentRoles = new Set(['owner', 'admin', 'warehouse_clerk', 'store_manager', 'store_clerk', 'supply_chain_lead'])
const orderDraftRoles = new Set(['store_clerk', 'store_manager', 'supply_chain_lead', 'owner', 'admin'])

const result = {
  baseUrl: BASE_URL,
  startedAt: new Date().toISOString(),
  checks: [],
  created: {},
}

function logCheck(name, ok, detail = {}) {
  result.checks.push({ name, ok, ...detail })
  const marker = ok ? 'PASS' : 'FAIL'
  const suffix = detail.note ? ` - ${detail.note}` : ''
  console.log(`[${marker}] ${name}${suffix}`)
}

function assert(condition, name, detail = {}) {
  logCheck(name, Boolean(condition), detail)
  if (!condition) {
    const err = new Error(`check failed: ${name}`)
    err.detail = detail
    throw err
  }
}

async function http(path, options = {}) {
  const headers = {
    Accept: 'application/json',
    ...(options.body === undefined ? {} : { 'Content-Type': 'application/json' }),
    ...(options.headers || {}),
  }
  if (options.token) headers.Authorization = `Bearer ${options.token}`
  if (options.role) headers['X-CloudPSI-Role'] = options.role
  if (options.idempotency !== false && options.method && options.method !== 'GET') {
    headers['Idempotency-Key'] = `qa-${Date.now()}-${Math.random().toString(36).slice(2)}`
  }
  const res = await fetch(`${BASE_URL}${path}`, {
    method: options.method || 'GET',
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })
  const text = await res.text()
  let payload = {}
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = { raw: text }
    }
  }
  const data = payload && Object.prototype.hasOwnProperty.call(payload, 'data') ? payload.data : payload
  if (!res.ok || payload?.success === false || payload?.error) {
    const error = new Error(payload?.error?.message || payload?.message || `HTTP ${res.status}`)
    error.status = res.status
    error.code = payload?.error?.code || payload?.code
    error.payload = payload
    throw error
  }
  return data
}

async function tryHttp(path, options = {}) {
  try {
    return { ok: true, status: 200, data: await http(path, options) }
  } catch (error) {
    return { ok: false, status: error.status || 0, code: error.code || '', message: error.message, payload: error.payload }
  }
}

async function login(email, role) {
  const auth = await http('/auth/login', {
    method: 'POST',
    idempotency: false,
    body: { email, password: PASSWORD },
  })
  const token = auth.access_token
  const headers = { token, role }
  const [me, scope] = await Promise.all([
    http('/me', headers),
    http('/me/scope', headers),
  ])
  return { email, role, token, me, scope }
}

async function ensureManagedUsers(owner) {
  const users = await http('/users?limit=500', owner)
  const byEmail = new Map((users.items || []).map((item) => [item.email, item]))
  for (const [email, nickname, role] of requiredUsers) {
    if (byEmail.has(email)) continue
    const user = await http('/users', {
      ...owner,
      method: 'POST',
      body: { email, nickname, password: PASSWORD, role },
    })
    byEmail.set(email, user)
    logCheck(`create missing QA user ${role}`, true, { note: email })
  }
}

function firstItem(list, label) {
  const item = list?.items?.[0]
  assert(item && item.id, `seed data exists: ${label}`, { note: item?.id || 'missing' })
  return item
}

function statusIs(actual, expected) {
  return String(actual || '').trim().toLowerCase() === String(expected || '').trim().toLowerCase()
}

async function approveFirstPendingTask(actor, expectedBizID, action = 'approve', comment = 'miniapp QA') {
  const tasks = await http('/workflow/tasks?limit=50', actor)
  const task = (tasks.items || []).find((item) => item.status === 'pending' && (!expectedBizID || item.biz_id === expectedBizID || item.business_id === expectedBizID || item.instance?.biz_id === expectedBizID)) ||
    (tasks.items || []).find((item) => item.status === 'pending')
  assert(task && task.id, `${actor.role} has pending workflow task`, { note: expectedBizID || 'any pending task' })
  await http(`/workflow/tasks/${task.id}`, actor)
  const path = action === 'reject' ? `/workflow/tasks/${task.id}/reject` : `/workflow/tasks/${task.id}/approve`
  const updated = await http(path, { ...actor, method: 'POST', body: { comment } })
  assert(updated, `${actor.role} ${action}s workflow task`, { note: task.id })
  return task
}

async function main() {
  await http('/dashboard/overview', { token: (await http('/auth/login', {
    method: 'POST',
    idempotency: false,
    body: { email: accounts[0][1], password: PASSWORD },
  })).access_token })

  const owner = await login('owner_a@cloudpsi.local', 'owner')
  assert(owner.me.email === 'owner_a@cloudpsi.local', 'owner login and /me', { note: owner.me.email })
  assert(Array.isArray(owner.scope.available_roles) && owner.scope.available_roles.includes('owner'), 'owner /me/scope includes role', { note: owner.scope.mode })
  await ensureManagedUsers(owner)

  const sessions = {}
  for (const [role, email] of accounts) {
    const session = await login(email, role)
    sessions[role] = session
    assert(session.me.email === email, `${role} password login and /me`, { note: session.scope.mode })
    assert((session.scope.available_roles || []).includes(role), `${role} scope exposes active role`, { note: session.scope.base_role })
  }

  for (const role of Object.keys(sessions)) {
    const actor = sessions[role]
    const [overview, alerts, unread, notifications, subscribeOptions] = await Promise.all([
      http('/dashboard/overview', actor),
      http('/dashboard/alerts?limit=5', actor),
      http('/notifications/unread-count', actor),
      http('/notifications?limit=5', actor),
      http('/notifications/subscribe-options', actor),
    ])
    assert(overview && overview.metrics, `${role} dashboard overview loads`)
    assert(Array.isArray(alerts.items), `${role} dashboard alerts loads`)
    assert(typeof (unread.count ?? unread.unread_count) === 'number', `${role} unread count loads`)
    assert(Array.isArray(notifications.items), `${role} notifications list loads`)
    assert(Array.isArray(subscribeOptions.templates), `${role} subscribe options loads`)
  }

  const products = await http('/products?limit=20', owner)
  const product = firstItem(products, 'products')
  const warehouses = await http('/warehouses?limit=20', owner)
  firstItem(warehouses, 'warehouses')
  const suppliers = await http('/suppliers?limit=20', owner)
  assert(Array.isArray(suppliers.items), 'suppliers list loads')

  for (const role of Object.keys(sessions)) {
    const actor = sessions[role]
    const create = await tryHttp('/purchase-inbounds', {
      ...actor,
      method: 'POST',
      body: {
        supplier_name: `Miniapp QA Supplier ${role}`,
        remark: `miniapp receive permission ${role}`,
        lines: [{ product_id: product.id, product_code: product.sku_code || '', product_name: product.name || '', qty: 1, unit_price_cents: product.default_purchase_price_cents || 100 }],
      },
    })
    const expected = receiveRoles.has(role)
    assert(create.ok === expected, `${role} receive create permission ${expected ? 'allowed' : 'blocked'}`, { note: create.ok ? create.data.no : `${create.status} ${create.code}` })
    if (role === 'warehouse_clerk' && create.ok) {
      result.created.purchaseInbound = create.data
      const submitted = await http(`/purchase-inbounds/${create.data.id}/submit`, { ...actor, method: 'POST' })
      assert(statusIs(submitted.status, 'pending_review'), 'warehouse clerk submits receive for review', { note: `${submitted.no} ${submitted.status}` })
      const approved = await http(`/purchase-inbounds/${create.data.id}/approve`, { ...sessions.supply_chain_lead, method: 'POST' })
      assert(statusIs(approved.status, 'completed'), 'supply chain lead approves receive document', { note: `${approved.no} ${approved.status}` })
      const inventory = await http(`/inventory?keyword=${encodeURIComponent(product.name || product.id)}`, sessions.warehouse_clerk)
      assert(Array.isArray(inventory.items), 'inventory refreshes after receive approval')
    }
  }

  const stockCount = await http('/stock-counts', {
    ...sessions.store_clerk,
    method: 'POST',
    body: {
      remark: 'miniapp stock count',
      lines: [{ product_id: product.id, product_code: product.sku_code || '', product_name: product.name || '', count_qty: 2 }],
    },
  })
  assert(statusIs(stockCount.status, 'draft'), 'store clerk creates stock count draft', { note: `${stockCount.no} ${stockCount.status}` })
  await http(`/stock-counts/${stockCount.id}/submit`, { ...sessions.store_clerk, method: 'POST' })
  await http(`/stock-counts/${stockCount.id}/approve`, { ...sessions.store_manager, method: 'POST' })
  logCheck('store manager approves stock count', true, { note: stockCount.no })

  const stockAdjust = await http('/stock-adjusts', {
    ...sessions.store_clerk,
    method: 'POST',
    body: {
      reason: 'miniapp stock adjust increase',
      remark: 'miniapp stock adjust',
      lines: [{ product_id: product.id, product_code: product.sku_code || '', product_name: product.name || '', qty_delta: 1 }],
    },
  })
  assert(statusIs(stockAdjust.status, 'draft'), 'store clerk creates stock adjust draft', { note: `${stockAdjust.no} ${stockAdjust.status}` })
  await http(`/stock-adjusts/${stockAdjust.id}/submit`, { ...sessions.store_clerk, method: 'POST' })
  await http(`/stock-adjusts/${stockAdjust.id}/approve`, { ...sessions.store_manager, method: 'POST' })
  logCheck('store manager approves stock adjust', true, { note: stockAdjust.no })

  for (const role of Object.keys(sessions)) {
    const actor = sessions[role]
    const canStock = stockDocumentRoles.has(role)
    const response = await tryHttp('/stock-counts', {
      ...actor,
      method: 'POST',
      body: {
        remark: `miniapp stock permission ${role}`,
        lines: [{ product_id: product.id, product_code: product.sku_code || '', product_name: product.name || '', count_qty: 1 }],
      },
    })
    assert(response.ok === canStock, `${role} stock count create permission ${canStock ? 'allowed' : 'blocked'}`, { note: response.ok ? response.data.no : `${response.status} ${response.code}` })
  }

  const storeID = sessions.store_clerk.scope.store_ids?.[0] || sessions.store_clerk.scope.stores?.[0]?.id || 'store_a'
  for (const role of Object.keys(sessions)) {
    const actor = sessions[role]
    const order = await tryHttp('/order-requests', {
      ...actor,
      method: 'POST',
      body: {
        store_id: storeID,
        remark: `miniapp order permission ${role}`,
        items: [{ product_id: product.id, product_code: product.sku_code || '', product_name: product.name || '', quantity: 1, unit_price_cents: product.default_purchase_price_cents || 100 }],
      },
    })
    const expected = orderDraftRoles.has(role) && role !== 'supply_chain_lead'
    assert(order.ok === expected, `${role} order request create permission ${expected ? 'allowed' : 'blocked'}`, { note: order.ok ? order.data.no : `${order.status} ${order.code}` })
    if (role === 'store_clerk' && order.ok) {
      result.created.orderRequest = order.data
      await http(`/order-requests/${order.data.id}`, actor)
      await approveFirstPendingTask(sessions.store_manager, order.data.id)
      await approveFirstPendingTask(sessions.product_lead, order.data.id)
      await approveFirstPendingTask(sessions.supply_chain_lead, order.data.id)
      logCheck('order request workflow chain reaches supply chain execution', true, { note: order.data.no })
    }
  }

  const assets = await http('/assets?limit=20', sessions.supply_chain_lead)
  assert(Array.isArray(assets.items), 'asset list loads')

  const conversation = await http('/conversations', { ...sessions.warehouse_clerk, method: 'POST' })
  const conversationId = conversation.conversation_id || conversation.id
  assert(Boolean(conversationId), 'AI quick conversation creates id', { note: conversationId })
  const message = await http(`/conversations/${encodeURIComponent(conversationId)}/messages`, {
    ...sessions.warehouse_clerk,
    method: 'POST',
    body: { text: `采购入库 ${product.name || '供应链可乐'} 1 3.2` },
  })
  assert(message.reply && message.draft, 'AI quick message returns reply and draft')
  const commit = await tryHttp(`/conversations/${encodeURIComponent(conversationId)}/actions/commit`, {
    ...sessions.warehouse_clerk,
    method: 'POST',
  })
  assert(commit.ok || ['SUPPLIER_REQUIRED', 'LINES_REQUIRED', 'UNSUPPORTED_INTENT'].includes(commit.code), 'AI quick commit returns business result or actionable validation', { note: commit.ok ? commit.data.doc_no || commit.data.doc_id : commit.code })
  if (!commit.ok) {
    await http(`/conversations/${encodeURIComponent(conversationId)}/actions/cancel`, { ...sessions.warehouse_clerk, method: 'POST' })
  }

  const badSwitch = await tryHttp('/me/scope', { ...sessions.store_clerk, role: 'owner' })
  assert(!badSwitch.ok && badSwitch.code === 'ROLE_NOT_AVAILABLE', 'invalid active role switch is rejected', { note: `${badSwitch.status} ${badSwitch.code}` })

  result.finishedAt = new Date().toISOString()
  result.passed = result.checks.every((item) => item.ok)
  console.log(`\nminiapp business QA ${result.passed ? 'PASSED' : 'FAILED'}: ${result.checks.length} checks`)
  console.log(JSON.stringify(result, null, 2))
}

main().catch((error) => {
  result.finishedAt = new Date().toISOString()
  result.passed = false
  result.error = {
    message: error.message,
    status: error.status,
    code: error.code,
    detail: error.detail,
    payload: error.payload,
  }
  console.error(`\nminiapp business QA FAILED: ${error.message}`)
  console.error(JSON.stringify(result, null, 2))
  process.exit(1)
})
