import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listShipments(params: any = {}) { return request({ url: '/shipments' + toQuery(params) }).then(normalizeList) }
export function getShipment(id: string) { return request({ url: '/shipments/' + id }) }
export function allocateShipment(id: string, params: any = {}) { return request({ url: '/shipments/' + id + '/allocate', method: 'POST', data: params }) }
export function shipShipment(id: string, params: any = {}) { return request({ url: '/shipments/' + id + '/ship', method: 'POST', data: params }) }
export function receiveShipment(id: string, params: any = {}) { return request({ url: '/shipments/' + id + '/receive', method: 'POST', data: params }) }
