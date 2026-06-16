import Taro from '@tarojs/taro'
import { request } from './request'
import { toQuery } from '@/utils/query'

function unwrapItems(payload: any) { return Array.isArray(payload) ? payload : payload?.items || [] }
export function listNotifications(params: any = {}) { return request({ url: '/notifications' + toQuery(params) }).then(unwrapItems) }
export function getUnreadCount() { return request({ url: '/notifications/unread-count' }).then((data) => data?.count || 0) }
export function getSubscribeOptions() { return request({ url: '/notifications/subscribe-options' }) }
export async function requestSubscribeMessages() {
  const options = await getSubscribeOptions()
  const tmplIds = (options.templates || []).map((item: any) => item.template_id).filter(Boolean)
  if (!options.enabled || tmplIds.length === 0) return { enabled: false, result: null }
  return new Promise((resolve, reject) => {
    ;(Taro as any).requestSubscribeMessage({ tmplIds, success: (result: any) => resolve({ enabled: true, result, templates: options.templates }), fail: reject })
  })
}
export function markAllRead() { return request({ url: '/notifications/mark-all-read', method: 'POST' }) }
export function markNotificationRead(sourceType: string, sourceId: string) { return request({ url: '/notifications/' + sourceType + '/' + sourceId + '/read', method: 'POST' }) }
export function dismissNotification(sourceType: string, sourceId: string) { return request({ url: '/notifications/' + sourceType + '/' + sourceId + '/dismiss', method: 'POST' }) }
