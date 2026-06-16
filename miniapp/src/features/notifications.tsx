import React, { useState } from 'react'
import Taro, { useDidShow, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, Empty, EntityListItem, GhostButton } from '@/components'
import { getSubscribeOptions, listNotifications, markAllRead, markNotificationRead, requestSubscribeMessages } from '@/services/notifications'
import { go, toastError } from './common'

const notificationRoutes: Record<string, (id: string) => string> = {
  PurchaseInbound: (id) => '/packages/inventory/document-detail/index?type=receive&id=' + id,
  StockCount: (id) => '/packages/inventory/document-detail/index?type=count&id=' + id,
  StockAdjust: (id) => '/packages/inventory/document-detail/index?type=adjust&id=' + id,
  AssetClaim: (id) => '/packages/asset/request-detail/index?type=claim&id=' + id,
  AssetRepair: (id) => '/packages/asset/request-detail/index?type=repair&id=' + id,
  AssetScrap: (id) => '/packages/asset/request-detail/index?type=scrap&id=' + id,
  FreightRecord: (id) => '/packages/freight/detail/index?id=' + id,
  OrderRequest: (id) => '/packages/order/detail/index?id=' + id,
  StoreTransfer: (id) => '/packages/supply-chain/detail/index?type=transfer&id=' + id,
  StockDamage: (id) => '/packages/supply-chain/detail/index?type=damage&id=' + id,
  AdHocPurchase: (id) => '/packages/supply-chain/detail/index?type=purchase&id=' + id,
}

export default function NotificationsPage() {
  const [items, setItems] = useState<any[]>([])
  const [subscribeEnabled, setSubscribeEnabled] = useState(false)
  async function load() { const [list, options] = await Promise.all([listNotifications({ limit: 50 }).catch(() => []), getSubscribeOptions().catch(() => ({}))]); setItems(list); setSubscribeEnabled(Boolean(options?.enabled && (options.templates || []).some((item: any) => item.template_id))) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  async function open(item: any) { await markNotificationRead(item.source_type, item.source_id).catch(() => null); const route = item.biz_ref?.type && notificationRoutes[item.biz_ref.type]?.(item.biz_ref.id); if (route) go(route); else if (item.source_type === 'workflow') go('/packages/workflow/detail/index?id=' + item.source_id) }
  async function subscribe() { try { await requestSubscribeMessages(); Taro.showToast({ title: '已请求订阅', icon: 'none' }) } catch (err) { toastError(err, '订阅失败') } }
  async function readAll() { await markAllRead(); Taro.showToast({ title: '已全部标记', icon: 'success' }); load() }
  return <AppShell title='通知中心'><View className='panel'><View className='panel__header'><Text className='panel__title'>通知中心</Text><View className='row'>{subscribeEnabled ? <GhostButton onClick={subscribe}>开启提醒</GhostButton> : null}<GhostButton onClick={readAll}>全部已读</GhostButton></View></View>{items.map((item) => <EntityListItem key={item.source_type + '-' + item.source_id} title={item.title} subtitle={item.summary} meta={[item.occurred_at]} onClick={() => open(item)} />)}{items.length === 0 ? <Empty text='暂无通知' /> : null}</View></AppShell>
}
