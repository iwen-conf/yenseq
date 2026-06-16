import React, { useMemo, useState } from 'react'
import Taro, { useDidShow, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, Empty, EntityListItem, GhostButton, MetricCard } from '@/components'
import { getAlerts, getOverview } from '@/services/dashboard'
import { listInventory, listMovements } from '@/services/inventory'
import { listInventoryDocuments } from '@/services/inventory-documents'
import { list as listOrderRequests } from '@/services/order-requests'
import { listOperation } from '@/services/supply-chain'
import { dateTime, money, statusText, stockMovementTypeText } from '@/utils/format'
import * as storage from '@/utils/storage'
import { go, toastError } from './common'

function isSameDay(value: any, ref = new Date()) { const date = new Date(value); if (Number.isNaN(date.getTime())) return false; return date.getFullYear() === ref.getFullYear() && date.getMonth() === ref.getMonth() && date.getDate() === ref.getDate() }
function isRecent(value: any, days = 7) { const date = new Date(value); if (Number.isNaN(date.getTime())) return false; return Date.now() - date.getTime() <= days * 24 * 60 * 60 * 1000 }
function countByStatus(items: any[], statuses: string[]) { const set = new Set(statuses); return items.filter((item) => set.has(String(item.status || '').toLowerCase())).length }

export default function StoreDashboardPage() {
  const [overview, setOverview] = useState<any>({})
  const [alerts, setAlerts] = useState<any[]>([])
  const [inventory, setInventory] = useState<any[]>([])
  const [movements, setMovements] = useState<any[]>([])
  const [orders, setOrders] = useState<any[]>([])
  const [damages, setDamages] = useState<any[]>([])
  const [counts, setCounts] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const scope = storage.getScope()
  const store = scope?.stores?.[0]
  const storeTitle = store?.name || scope?.store_name || '本店经营看板'
  const metrics = overview?.metrics || {}
  const todayOrders = useMemo(() => orders.filter((item) => isSameDay(item.created_at || item.occurred_at || item.updated_at)), [orders])
  const recentDamages = useMemo(() => damages.filter((item) => isRecent(item.created_at || item.occurred_at || item.updated_at)), [damages])
  const recentCounts = useMemo(() => counts.filter((item) => isRecent(item.created_at || item.occurred_at || item.updated_at)), [counts])
  const inventoryPreview = useMemo(() => [...inventory].sort((a, b) => Number(a.on_hand_qty ?? a.quantity ?? a.qty ?? 0) - Number(b.on_hand_qty ?? b.quantity ?? b.qty ?? 0)).slice(0, 6), [inventory])
  const inventoryTotal = inventory.reduce((sum, item) => sum + Number(item.on_hand_qty ?? item.quantity ?? item.qty ?? 0), 0)
  const lowStockAlerts = alerts.filter((item) => String(item.type || '').toLowerCase() === 'low_stock').length
  const orderStatusCards = [
    { label: '全部', value: todayOrders.length },
    { label: '待处理', value: countByStatus(todayOrders, ['draft', 'pending', 'pending_review', 'submitted']) },
    { label: '已完成', value: countByStatus(todayOrders, ['approved', 'completed', 'received']) },
    { label: '已驳回', value: countByStatus(todayOrders, ['rejected', 'cancelled', 'canceled']) },
  ]
  function latestDocText(items: any[]) { const item = [...items].sort((a, b) => new Date(b.created_at || b.occurred_at || b.updated_at || 0).getTime() - new Date(a.created_at || a.occurred_at || a.updated_at || 0).getTime())[0]; return item ? (item.no || item.id || '单据') + ' ' + statusText(item.status) : '暂无' }
  const damageHint = countByStatus(recentDamages, ['draft', 'pending', 'pending_review', 'submitted']) + ' 张待处理，最近 ' + latestDocText(recentDamages)
  const countHint = countByStatus(recentCounts, ['approved', 'completed']) + ' 张已完成，最近 ' + latestDocText(recentCounts)
  async function load() {
    setLoading(true)
    try {
      const [overviewData, alertData, inventoryData, movementData, orderData, damageData, countData] = await Promise.all([
        getOverview(),
        getAlerts(8),
        listInventory({ limit: 100 }).catch(() => ({ items: [] })),
        listMovements({ limit: 8 }).catch(() => ({ items: [] })),
        listOrderRequests({ limit: 100 }).catch(() => ({ items: [] })),
        listOperation('damage', { limit: 50 }).catch(() => ({ items: [] })),
        listInventoryDocuments('count', { limit: 50 }).catch(() => ({ items: [] })),
      ])
      setOverview(overviewData || {})
      setAlerts(alertData?.items || alertData || [])
      setInventory(inventoryData.items || [])
      setMovements(movementData.items || [])
      setOrders(orderData.items || [])
      setDamages(damageData.items || [])
      setCounts(countData.items || [])
    } catch (err) { toastError(err, '门店看板加载失败') } finally { setLoading(false) }
  }
  async function loadAlerts() { try { const data = await getAlerts(8); setAlerts(data.items || data || []) } catch (err) { toastError(err, '预警加载失败') } }
  function openMovement(item: any) { go('/packages/inventory/movement-detail/index?payload=' + encodeURIComponent(JSON.stringify(item || {}))) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  return <AppShell title='门店经营看板' showTab activeTab='home'>
    <View className='row row--between'><View><Text className='eyebrow'>门店经营</Text><Text className='headline'>{storeTitle}</Text></View><GhostButton loading={loading} onClick={load}>刷新</GhostButton></View>
    <View className='metrics'><MetricCard label='库存 SKU' value={metrics.inventory_sku_count ?? inventory.length} hint='本店有库存商品' icon='库' /><MetricCard label='库存总量' value={metrics.inventory_qty_total ?? inventoryTotal} hint='按库存流水汇总' icon='存' /><MetricCard label='今日订货' value={todayOrders.length} hint='门店订货请求' icon='订' /><MetricCard label='低库预警' value={metrics.low_stock_count ?? lowStockAlerts} hint='需关注补货' icon='警' /></View>
    <View className='section panel'><View className='panel__header'><View><Text className='panel__title'>今日订货状态</Text><Text className='panel__hint'>{todayOrders.length} 张订货单</Text></View><GhostButton onClick={() => go('/packages/order/list/index')}>明细</GhostButton></View><View className='metrics'>{orderStatusCards.map((item) => <MetricCard key={item.label} label={item.label} value={item.value} />)}</View>{todayOrders.slice(0, 3).map((item) => <EntityListItem key={item.id} title={item.no || item.id} subtitle={item.remark || item.store_id || '订货请求'} status={item.status} meta={[money(item.total_amount_cents), dateTime(item.created_at || item.occurred_at)]} onClick={() => go('/packages/order/detail/index?id=' + item.id)} />)}{!loading && todayOrders.length === 0 ? <Empty text='今日暂无订货' /> : null}</View>
    <View className='section panel'><View className='panel__header'><View><Text className='panel__title'>本店库存概览</Text><Text className='panel__hint'>按当前角色数据范围展示</Text></View><GhostButton onClick={() => go('/packages/inventory/index/index')}>查库存</GhostButton></View>{inventoryPreview.map((item) => <EntityListItem key={item.id || item.warehouse_id + '-' + item.product_id} title={item.product_name || item.sku_name || item.product_id || '-'} subtitle={item.warehouse_name || item.warehouse_id || '默认仓'} meta={['现存 ' + (item.on_hand_qty ?? item.quantity ?? item.qty ?? 0)]} />)}{!loading && inventoryPreview.length === 0 ? <Empty text='暂无库存数据' /> : null}</View>
    <View className='section metrics'><View className='panel' style={{ padding: '22px' }}><View className='row row--between'><Text className='panel__title'>近期报损</Text><GhostButton onClick={() => go('/packages/supply-chain/list/index?type=damage')}>查看</GhostButton></View><MetricCard label='报损单' value={recentDamages.length} hint={damageHint} /></View><View className='panel' style={{ padding: '22px' }}><View className='row row--between'><Text className='panel__title'>近期盘点</Text><GhostButton onClick={() => go('/packages/inventory/document-list/index?type=count')}>查看</GhostButton></View><MetricCard label='盘点单' value={recentCounts.length} hint={countHint} /></View></View>
    <View className='section panel'><View className='panel__header'><Text className='panel__title'>经营预警</Text><GhostButton onClick={loadAlerts}>刷新</GhostButton></View>{alerts.map((item) => <EntityListItem key={String(item.type) + '-' + String(item.entity_id)} title={item.title} subtitle={item.message} status={item.severity} meta={[dateTime(item.occurred_at)]} />)}{!loading && alerts.length === 0 ? <Empty text='暂无经营预警' /> : null}</View>
    <View className='section panel'><View className='panel__header'><Text className='panel__title'>最近库存流水</Text><GhostButton onClick={() => go('/packages/inventory/index/index')}>更多</GhostButton></View>{movements.map((item) => <EntityListItem key={item.id} title={item.doc_no || item.id} subtitle={stockMovementTypeText(item.movement_type) + ' / ' + (item.product_name || item.product_id || '-')} meta={[item.warehouse_name || item.warehouse_id || '-', dateTime(item.created_at)]} onClick={() => openMovement(item)} />)}{!loading && movements.length === 0 ? <Empty text='暂无库存流水' /> : null}</View>
  </AppShell>
}
