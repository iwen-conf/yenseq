const config = require('../config/index')

const quickActionMap = {
  store_clerk: [
    { label: '订货', url: '/packages/order/draft/index', tone: 'primary' },
    { label: '查库存', url: '/packages/inventory/index/index', tone: 'success' },
    { label: '扫码', url: '/pages/scan/index', tone: 'neutral' },
  ],
  store_manager: [
    { label: '待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '订货单', url: '/packages/order/list/index', tone: 'neutral' },
    { label: '库存', url: '/packages/inventory/index/index', tone: 'success' },
  ],
  supply_chain_lead: [
    { label: '供应链待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '订货请求', url: '/packages/order/list/index', tone: 'neutral' },
    { label: '库存预警', url: '/packages/inventory/index/index', tone: 'warning' },
  ],
  buyer: [
    { label: '采购待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '查库存', url: '/packages/inventory/index/index', tone: 'success' },
    { label: '扫码', url: '/pages/scan/index', tone: 'neutral' },
  ],
  seller: [
    { label: '销售待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '查库存', url: '/packages/inventory/index/index', tone: 'success' },
    { label: '扫码', url: '/pages/scan/index', tone: 'neutral' },
  ],
  warehouse_clerk: [
    { label: '库存', url: '/packages/inventory/index/index', tone: 'success' },
    { label: '仓库待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
    { label: '扫码', url: '/pages/scan/index', tone: 'neutral' },
  ],
}

const defaultActions = [
  { label: '工作台', url: '/pages/home/index', tone: 'neutral' },
  { label: '待办', url: '/packages/workflow/inbox/index', tone: 'primary' },
  { label: '库存', url: '/packages/inventory/index/index', tone: 'success' },
]

const tabs = [
  { value: 'home', label: '工作台', url: '/pages/home/index', roles: ['*'] },
  { value: 'workflow', label: '待办', url: '/packages/workflow/inbox/index', roles: ['store_manager', 'supply_chain_lead', 'product_lead', 'operations_lead', 'buyer', 'seller', 'warehouse_clerk', 'owner', 'admin'] },
  { value: 'inventory', label: '库存', url: '/packages/inventory/index/index', roles: ['*'] },
  { value: 'order', label: '订货', url: '/packages/order/list/index', roles: ['store_clerk', 'store_manager', 'supply_chain_lead', 'owner', 'admin'] },
]

function roleLabel(role) {
  return config.roles[role] || role || '未登录'
}

function quickActions(role) {
  return quickActionMap[role] || defaultActions
}

function visibleTabs(role) {
  return tabs.filter((item) => item.roles.includes('*') || item.roles.includes(role))
}

function currentTab(path) {
  const normalized = path.startsWith('/') ? path : `/${path}`
  const found = tabs.find((item) => normalized.startsWith(item.url.replace(/\/index$/, '')))
  return found ? found.value : 'home'
}

module.exports = {
  roleLabel,
  quickActions,
  visibleTabs,
  currentTab,
}
