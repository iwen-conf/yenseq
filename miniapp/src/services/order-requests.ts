import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function list(params: any = {}) { return request({ url: '/order-requests' + toQuery(params) }).then(normalizeList) }
export function get(id: string) { return request({ url: '/order-requests/' + id }) }
export function create(data: any) { return request({ url: '/order-requests', method: 'POST', data }) }
export function resubmit(id: string) { return request({ url: '/order-requests/' + id + '/resubmit', method: 'POST' }) }
