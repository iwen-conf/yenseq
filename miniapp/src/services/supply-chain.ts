import { request } from './request'
import { toQuery } from '@/utils/query'

const configs: Record<string, any> = {
  transfer: { type: 'transfer', title: '门店调货', listTitle: '调货', base: '/store-transfers', bizType: 'StoreTransfer', needsTargetStore: true, reasonLabel: '调货原因' },
  damage: { type: 'damage', title: '库存报损', listTitle: '报损', base: '/stock-damages', bizType: 'StockDamage', needsTargetStore: false, reasonLabel: '报损原因' },
  purchase: { type: 'purchase', title: '临时采购', listTitle: '临采', base: '/ad-hoc-purchases', bizType: 'AdHocPurchase', needsTargetStore: false, reasonLabel: '采购原因' },
}

export function operationConfig(type: string) { return configs[type] || configs.transfer }
export function operationTypes() { return Object.values(configs) }
function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listOperation(type: string, params: any = {}) { const cfg = operationConfig(type); return request({ url: cfg.base + toQuery(params) }).then(normalizeList) }
export function getOperation(type: string, id: string) { const cfg = operationConfig(type); return request({ url: cfg.base + '/' + id }) }
export function createOperation(type: string, data: any) { const cfg = operationConfig(type); return request({ url: cfg.base, method: 'POST', data }) }
export function resubmitOperation(type: string, id: string) { const cfg = operationConfig(type); return request({ url: cfg.base + '/' + id + '/resubmit', method: 'POST' }) }
export function workflowTasksForOperation(type: string, id: string) { const cfg = operationConfig(type); return request({ url: '/workflow/instances/' + cfg.bizType + '/' + id + '/tasks' }) }
