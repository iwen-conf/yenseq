import { request } from './request'
import { toQuery } from '@/utils/query'

const configs: Record<string, any> = {
  receive: { type: 'receive', title: '采购入库', listTitle: '采购入库', base: '/purchase-inbounds', bizType: 'PurchaseInbound', draftKey: 'cloudpsi:inventory:receiveDraft', needsSupplier: true, needsReason: false, needsPrice: true, quantityLabel: '入库数量', quantityHint: '录入入库数量和采购单价' },
  count: { type: 'count', title: '库存盘点', listTitle: '库存盘点', base: '/stock-counts', bizType: 'StockCount', draftKey: 'cloudpsi:inventory:countDraft', needsSupplier: false, needsReason: false, needsPrice: false, quantityLabel: '实盘数量', quantityHint: '录入实盘数量' },
  adjust: { type: 'adjust', title: '库存调整', listTitle: '库存调整', base: '/stock-adjusts', bizType: 'StockAdjust', draftKey: 'cloudpsi:inventory:adjustDraft', needsSupplier: false, needsReason: true, needsPrice: false, quantityLabel: '调整数量', quantityHint: '正数增加，负数减少' },
}

export function inventoryDocumentConfig(type: string) { return configs[type] || configs.receive }
export function inventoryDocumentTypes() { return Object.values(configs) }
function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listInventoryDocuments(type: string, params: any = {}) { const cfg = inventoryDocumentConfig(type); return request({ url: cfg.base + toQuery(params) }).then(normalizeList) }
export function getInventoryDocument(type: string, id: string) { const cfg = inventoryDocumentConfig(type); return request({ url: cfg.base + '/' + id }) }
export function createInventoryDocument(type: string, data: any) { const cfg = inventoryDocumentConfig(type); return request({ url: cfg.base, method: 'POST', data }) }
export function submitInventoryDocument(type: string, id: string) { const cfg = inventoryDocumentConfig(type); return request({ url: cfg.base + '/' + id + '/submit', method: 'POST' }) }
export function cancelInventoryDocument(type: string, id: string) { const cfg = inventoryDocumentConfig(type); return request({ url: cfg.base + '/' + id + '/cancel', method: 'POST' }) }
export function workflowTasksForInventoryDocument(type: string, id: string) { const cfg = inventoryDocumentConfig(type); return request({ url: '/workflow/instances/' + cfg.bizType + '/' + id + '/tasks' }) }
