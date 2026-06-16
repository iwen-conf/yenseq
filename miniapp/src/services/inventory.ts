import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listInventory(params: any = {}) { return request({ url: '/inventory' + toQuery(params) }).then(normalizeList) }
export function listMovements(params: any = {}) { return request({ url: '/inventory/movements' + toQuery(params) }).then(normalizeList) }
