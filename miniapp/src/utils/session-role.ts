import config from '@/config/index'
import * as storage from './storage'

export function roleLabel(role: string) {
  return config.roles[role] || role || '未登录'
}

export function availableRoles(user: any, scope: any) {
  const roles: string[] = []
  if (Array.isArray(scope?.roles)) roles.push(...scope.roles)
  if (Array.isArray(scope?.available_roles)) roles.push(...scope.available_roles)
  if (scope?.active_role) roles.push(scope.active_role)
  if (user?.role) roles.push(user.role)
  return [...new Set(roles.filter(Boolean))]
}

export function getActiveRole() {
  return storage.get(storage.keys.activeRole, '')
}

export function setActiveRole(role: string) {
  if (role) storage.set(storage.keys.activeRole, role)
}

export function clearActiveRole() {
  storage.remove(storage.keys.activeRole)
}

export function ensureActiveRole(user: any, scope: any) {
  const roles = availableRoles(user, scope)
  const stored = getActiveRole()
  const next = roles.includes(stored) ? stored : roles[0] || user?.role || ''
  if (next) setActiveRole(next)
  return next
}

const quickActionMap: Record<string, any[]> = {
  store_clerk: [
    { label: '新建订货', icon: 'add', url: '/packages/order/draft/index', tone: 'primary' },
    { label: '查库存', icon: 'search', url: '/packages/inventory/index/index', tone: 'success' },
    { label: '盘点', icon: 'task', url: '/packages/inventory/document-draft/index?type=count', tone: 'primary' },
    { label: '调整', icon: 'swap', url: '/packages/inventory/document-draft/index?type=adjust', tone: 'warning' },
    { label: '临采', icon: 'cart', url: '/packages/supply-chain/draft/index?type=purchase', tone: 'warning' },
    { label: '资产清单', icon: 'search', url: '/packages/asset/list/index', tone: 'neutral' },
    { label: 'AI 快录', icon: 'chat', url: '/packages/ai/quick/index', tone: 'primary' },
    { label: '扫码', icon: 'scan', url: '/pages/scan/index', tone: 'neutral' },
  ],
  store_manager: [
    { label: '待办审批', icon: 'task', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '门店看板', icon: 'list', url: '/packages/dashboard/store/index', tone: 'success' },
    { label: '订货请求', icon: 'list', url: '/packages/order/list/index', tone: 'neutral' },
    { label: '盘点', icon: 'task', url: '/packages/inventory/document-draft/index?type=count', tone: 'primary' },
    { label: '调整', icon: 'swap', url: '/packages/inventory/document-draft/index?type=adjust', tone: 'warning' },
    { label: '调货', icon: 'swap', url: '/packages/supply-chain/draft/index?type=transfer', tone: 'success' },
    { label: '报损', icon: 'error-circle', url: '/packages/supply-chain/draft/index?type=damage', tone: 'warning' },
    { label: '运费台账', icon: 'list', url: '/packages/freight/list/index', tone: 'neutral' },
    { label: '资产清单', icon: 'search', url: '/packages/asset/list/index', tone: 'neutral' },
    { label: '资产流程', icon: 'task', url: '/packages/asset/request-list/index', tone: 'neutral' },
    { label: 'AI 快录', icon: 'chat', url: '/packages/ai/quick/index', tone: 'primary' },
  ],
  supply_chain_lead: [
    { label: '供应链待办', icon: 'task', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '移动作业', icon: 'list', url: '/packages/supply-chain/list/index?type=transfer', tone: 'neutral' },
    { label: '库存单据', icon: 'list', url: '/packages/inventory/document-list/index', tone: 'primary' },
    { label: '发运收货', icon: 'shop', url: '/packages/shipment/index/index', tone: 'success' },
    { label: '运费台账', icon: 'list', url: '/packages/freight/list/index', tone: 'neutral' },
    { label: '资产清单', icon: 'search', url: '/packages/asset/list/index', tone: 'neutral' },
    { label: '资产流程', icon: 'task', url: '/packages/asset/request-list/index', tone: 'neutral' },
    { label: 'AI 快录', icon: 'chat', url: '/packages/ai/quick/index', tone: 'primary' },
    { label: '通知', icon: 'notification', url: '/pages/notifications/index', tone: 'warning' },
  ],
  warehouse_clerk: [
    { label: '采购入库', icon: 'shop', url: '/packages/inventory/document-draft/index?type=receive', tone: 'success' },
    { label: '盘点', icon: 'task', url: '/packages/inventory/document-draft/index?type=count', tone: 'primary' },
    { label: '调整', icon: 'swap', url: '/packages/inventory/document-draft/index?type=adjust', tone: 'warning' },
    { label: '待办', icon: 'task', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '发运收货', icon: 'shop', url: '/packages/shipment/index/index', tone: 'neutral' },
    { label: '资产清单', icon: 'search', url: '/packages/asset/list/index', tone: 'neutral' },
    { label: 'AI 快录', icon: 'chat', url: '/packages/ai/quick/index', tone: 'primary' },
    { label: '扫码', icon: 'scan', url: '/pages/scan/index', tone: 'neutral' },
  ],
}

const defaultActions = [
  { label: '工作台', icon: 'home', url: '/pages/home/index', tone: 'neutral' },
  { label: '待办', icon: 'task', url: '/packages/workflow/inbox/index', tone: 'primary' },
  { label: '库存', icon: 'shop', url: '/packages/inventory/index/index', tone: 'success' },
  { label: '运费台账', icon: 'list', url: '/packages/freight/list/index', tone: 'neutral' },
  { label: '资产清单', icon: 'search', url: '/packages/asset/list/index', tone: 'neutral' },
  { label: '资产流程', icon: 'task', url: '/packages/asset/request-list/index', tone: 'neutral' },
  { label: 'AI 快录', icon: 'chat', url: '/packages/ai/quick/index', tone: 'primary' },
]

const tabs = [
  { value: 'home', label: '工作台', icon: 'home', url: '/pages/home/index', roles: ['*'] },
  { value: 'workflow', label: '待办', icon: 'task', url: '/packages/workflow/inbox/index', roles: ['store_manager', 'supply_chain_lead', 'product_lead', 'operations_lead', 'buyer', 'seller', 'warehouse_clerk', 'owner', 'admin'] },
  { value: 'inventory', label: '库存', icon: 'shop', url: '/packages/inventory/index/index', roles: ['*'] },
  { value: 'order', label: '订货', icon: 'cart', url: '/packages/order/list/index', roles: ['store_clerk', 'store_manager', 'supply_chain_lead', 'owner', 'admin'] },
]

export function quickActions(role: string) {
  return quickActionMap[role] || defaultActions
}

export function visibleTabs(role: string) {
  return tabs.filter((item) => item.roles.includes('*') || item.roles.includes(role))
}

export function currentTab(path?: string) {
  const normalized = path?.startsWith('/') ? path : '/' + (path || '')
  const found = tabs.find((item) => normalized.startsWith(item.url.replace(/\/index$/, '')))
  return found?.value || 'home'
}

export function firstScopedStoreID(scope = storage.getScope()) {
  if (scope?.store_id) return scope.store_id
  if (Array.isArray(scope?.store_ids) && scope.store_ids[0]) return scope.store_ids[0]
  if (Array.isArray(scope?.stores) && scope.stores[0]?.id) return scope.stores[0].id
  return ''
}
