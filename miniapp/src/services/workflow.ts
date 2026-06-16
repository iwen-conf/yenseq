import { request } from './request'
import { toQuery } from '@/utils/query'

function normalizeList(payload: any) { return Array.isArray(payload) ? { items: payload } : { items: payload?.items || [], total: payload?.total || payload?.items?.length || 0 } }
export function listMyTasks(params: any = {}) { return request({ url: '/workflow/tasks/my' + toQuery(params) }).then(normalizeList) }
export function getMyTask(id: string) { return request({ url: '/workflow/tasks/my/' + id }) }
export function approveTask(id: string, comment = '') { return request({ url: '/workflow/tasks/' + id + '/approve', method: 'POST', data: { comment } }) }
export function rejectTask(id: string, comment = '') { return request({ url: '/workflow/tasks/' + id + '/reject', method: 'POST', data: { comment } }) }
