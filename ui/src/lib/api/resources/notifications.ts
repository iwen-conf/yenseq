import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'
import type { ListEnvelope } from '@/types/api'

export interface NotificationBizRef {
  type: string
  id: string
  no?: string
}

export interface NotificationActor {
  user_id: string
  name: string
}

export interface NotificationFeedItem {
  source_type: string
  source_id: string
  title: string
  summary: string
  biz_ref: NotificationBizRef
  actor: NotificationActor
  occurred_at: string
  read: boolean
  dismissed: boolean
  meta?: Record<string, unknown>
}

export async function fetchNotifications(params?: { limit?: number; include_dismissed?: boolean }) {
  const { data } = await api.get<Envelope<ListEnvelope<NotificationFeedItem>>>('/notifications', { params })
  return unwrap(data).items ?? []
}

export async function fetchNotificationUnreadCount() {
  const { data } = await api.get<{ data: { count: number } }>('/notifications/unread-count')
  return data.data?.count ?? 0
}

export async function markAllNotificationsRead() {
  await api.post('/notifications/mark-all-read')
}

export async function markNotificationRead(sourceType: string, sourceId: string) {
  await api.post(`/notifications/${sourceType}/${sourceId}/read`)
}
