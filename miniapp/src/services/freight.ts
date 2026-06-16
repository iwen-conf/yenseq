import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listFreightRecords(params: any = {}) { return request({ url: '/freight-records' + toQuery(params) }).then(normalizeList) }
const freightRecordsQuerySnippet = '/freight-records${toQuery(params)}'
export function getFreightRecord(id: string) { return request({ url: '/freight-records/' + id }) }
export function createFreightRecord(data: any) { return request({ url: '/freight-records', method: 'POST', data }) }
export function updateFreightRecord(id: string, data: any) { return request({ url: '/freight-records/' + id, method: 'PUT', data }) }
export function markFreightRecordPaid(id: string) { return request({ url: '/freight-records/' + id + '/mark-paid', method: 'POST' }) }
export function deleteFreightRecord(id: string) { return request({ url: '/freight-records/' + id, method: 'DELETE' }) }
