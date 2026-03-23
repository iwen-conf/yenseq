import type { TabKey } from './types'

export const tabs: Array<{ key: TabKey; label: string }> = [
  { key: 'dashboard', label: '总览' },
  { key: 'chat', label: '问答录单' },
  { key: 'purchase', label: '采购入库' },
  { key: 'purchaseReturns', label: '采购退货' },
  { key: 'sales', label: '销售出库' },
  { key: 'salesReturns', label: '销售退货' },
  { key: 'counts', label: '盘点' },
  { key: 'adjusts', label: '调整' },
  { key: 'inventory', label: '库存' },
  { key: 'masterdata', label: '主数据' },
  { key: 'settlement', label: '结算' },
  { key: 'console', label: '控制台' },
  { key: 'team', label: '成员' },
  { key: 'audit', label: '记录' },
]

export const workspacePathByTab: Record<TabKey, string> = {
  dashboard: '/workspace/dashboard',
  chat: '/workspace/chat',
  purchase: '/workspace/purchase',
  purchaseReturns: '/workspace/purchase-returns',
  sales: '/workspace/sales',
  salesReturns: '/workspace/sales-returns',
  counts: '/workspace/counts',
  adjusts: '/workspace/adjusts',
  inventory: '/workspace/inventory',
  masterdata: '/workspace/masterdata',
  settlement: '/workspace/settlement',
  console: '/workspace/console',
  team: '/workspace/team',
  audit: '/workspace/audit',
}

export function tabFromPath(pathname: string): TabKey {
  const normalized = pathname.replace(/\/+$/, '') || '/'
  switch (normalized) {
    case '/workspace/chat':
      return 'chat'
    case '/workspace/purchase':
      return 'purchase'
    case '/workspace/purchase-returns':
      return 'purchaseReturns'
    case '/workspace/sales':
      return 'sales'
    case '/workspace/sales-returns':
      return 'salesReturns'
    case '/workspace/counts':
      return 'counts'
    case '/workspace/adjusts':
      return 'adjusts'
    case '/workspace/inventory':
      return 'inventory'
    case '/workspace/masterdata':
      return 'masterdata'
    case '/workspace/settlement':
      return 'settlement'
    case '/workspace/console':
      return 'console'
    case '/workspace/team':
      return 'team'
    case '/workspace/audit':
      return 'audit'
    case '/workspace/dashboard':
    case '/workspace':
    case '/':
    default:
      return 'dashboard'
  }
}
