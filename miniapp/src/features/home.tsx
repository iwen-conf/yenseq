import React, { useMemo, useState } from 'react'
import Taro, { useDidShow, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, Empty, EntityListItem, GhostButton, IconGlyph, MetricCard } from '@/components'
import * as storage from '@/utils/storage'
import { quickActions, roleLabel } from '@/utils/session-role'
import { bindWechatOfficialAccount, getAuthOptions, loadCurrentUser, logout } from '@/services/auth'
import { listMyTasks } from '@/services/workflow'
import { getSubscribeOptions, getUnreadCount, listNotifications, markNotificationRead, requestSubscribeMessages } from '@/services/notifications'
import { go, toastError } from './common'

const notificationRoutes: Record<string, (id: string) => string> = {
  PurchaseInbound: (id) => '/packages/inventory/document-detail/index?type=receive&id=' + id,
  StockCount: (id) => '/packages/inventory/document-detail/index?type=count&id=' + id,
  StockAdjust: (id) => '/packages/inventory/document-detail/index?type=adjust&id=' + id,
  OrderRequest: (id) => '/packages/order/detail/index?id=' + id,
  StoreTransfer: (id) => '/packages/supply-chain/detail/index?type=transfer&id=' + id,
  StockDamage: (id) => '/packages/supply-chain/detail/index?type=damage&id=' + id,
  AdHocPurchase: (id) => '/packages/supply-chain/detail/index?type=purchase&id=' + id,
  AssetClaim: (id) => '/packages/asset/request-detail/index?type=claim&id=' + id,
  AssetRepair: (id) => '/packages/asset/request-detail/index?type=repair&id=' + id,
  AssetScrap: (id) => '/packages/asset/request-detail/index?type=scrap&id=' + id,
  FreightRecord: (id) => '/packages/freight/detail/index?id=' + id,
}

function ActionCard({ item }: { item: any }) {
  return (
    <View className={'action action--' + item.tone} onClick={() => go(item.url)}>
      <IconGlyph name={item.icon} className='action__icon' />
      <Text className='action__label'>{item.label}</Text>
    </View>
  )
}

export default function HomePage() {
  const [user, setUser] = useState<any>(null)
  const [activeRole, setActiveRole] = useState('')
  const [tasks, setTasks] = useState<any[]>([])
  const [notifications, setNotifications] = useState<any[]>([])
  const [unreadCount, setUnreadCount] = useState(0)
  const [authOptions, setAuthOptions] = useState<any>({})
  const [subscribeEnabled, setSubscribeEnabled] = useState(false)
  const [loading, setLoading] = useState(false)
  const actions = useMemo(() => quickActions(activeRole || user?.role), [activeRole, user])
  async function refresh() {
    const tokens = storage.getTokens()
    if (!tokens.accessToken) { Taro.reLaunch({ url: '/pages/auth/login/index' }); return }
    setLoading(true)
    try {
      const current = await loadCurrentUser()
      setUser(current.user); setActiveRole(current.activeRole)
      const [options, taskData, unread, notificationData, subscribeOptions] = await Promise.all([
        getAuthOptions().catch(() => ({})),
        listMyTasks({ limit: 5 }).catch(() => ({ items: [] })),
        getUnreadCount().catch(() => 0),
        listNotifications({ limit: 5 }).catch(() => []),
        getSubscribeOptions().catch(() => ({})),
      ])
      setAuthOptions(options || {})
      setTasks(taskData.items || [])
      setUnreadCount(unread)
      setNotifications(notificationData || [])
      setSubscribeEnabled(Boolean(subscribeOptions?.enabled && (subscribeOptions.templates || []).some((item: any) => item.template_id)))
    } finally { setLoading(false) }
  }
  useDidShow(() => { refresh() })
  usePullDownRefresh(() => { refresh().finally(() => Taro.stopPullDownRefresh()) })
  async function openNotification(item: any) { await markNotificationRead(item.source_type, item.source_id).catch(() => null); const route = item.biz_ref?.type && notificationRoutes[item.biz_ref.type]?.(item.biz_ref.id); if (route) go(route); else if (item.source_type === 'workflow') go('/packages/workflow/detail/index?id=' + item.source_id) }
  async function bindWechat() { try { await bindWechatOfficialAccount(); Taro.showToast({ title: '已绑定微信', icon: 'success' }); refresh() } catch (err) { toastError(err, '绑定失败') } }
  async function subscribeNotifications() { try { const res: any = await requestSubscribeMessages(); Taro.showToast({ title: res.enabled ? '已请求订阅' : '未配置模板', icon: 'none' }) } catch (err) { toastError(err, '订阅失败') } }
  async function doLogout() { await logout(); Taro.reLaunch({ url: '/pages/auth/login/index' }) }
  return <AppShell title='CloudPSI 工作台' showTab activeTab='home'>
    <View className='home-hero'>
      <View className='home-hero__content'>
        <Text className='eyebrow'>CloudPSI</Text>
        <Text className='headline'>{user?.nickname || user?.email || '工作台'}</Text>
        <Text className='home-hero__meta'>{roleLabel(activeRole || user?.role)} · {user?.email || '当前账号'}</Text>
      </View>
      <GhostButton className='home-hero__action' onClick={() => go('/pages/auth/role-select/index')}>切换身份</GhostButton>
    </View>
    <View className='section panel account-card'>
      <View>
        <Text className='panel__title'>账号状态</Text>
        <Text className='muted'>{authOptions.wechat_login_enabled ? (user?.wechat_bound ? '已绑定微信' : '未绑定微信') : '微信登录未启用'}</Text>
      </View>
      {authOptions.wechat_login_enabled && !user?.wechat_bound ? <GhostButton onClick={bindWechat}>绑定微信</GhostButton> : null}
    </View>
    <View className='metrics'><MetricCard label='待办' value={tasks.length} hint='当前身份' icon='task' /><MetricCard label='未读' value={unreadCount} hint='通知消息' icon='notification' /></View>
    <View className='section panel'><View className='panel__header'><Text className='panel__title'>快捷操作</Text></View><View className='actions'>{actions.map((item) => <ActionCard key={item.label} item={item} />)}</View></View>
    <View className='section panel'><View className='panel__header'><Text className='panel__title'>待办审批</Text><GhostButton onClick={() => go('/packages/workflow/inbox/index')}>查看全部</GhostButton></View>{tasks.map((task) => <EntityListItem key={task.id} title={task.node_name || task.node || task.action || '待办'} subtitle={task.instance_id} status={task.status} meta={[task.created_at]} onClick={() => go('/packages/workflow/detail/index?id=' + task.id)} />)}{!loading && tasks.length === 0 ? <Empty text='暂无待办' /> : null}</View>
    <View className='section panel'><View className='panel__header'><Text className='panel__title'>通知</Text><View className='row'>{subscribeEnabled ? <GhostButton onClick={subscribeNotifications}>开启提醒</GhostButton> : null}<GhostButton onClick={() => go('/pages/notifications/index')}>查看全部</GhostButton></View></View>{notifications.map((item) => <EntityListItem key={item.source_type + '-' + item.source_id} title={item.title} subtitle={item.summary} meta={[item.occurred_at]} onClick={() => openNotification(item)} />)}{!loading && notifications.length === 0 ? <Empty text='暂无通知' /> : null}</View>
    <View className='section'><GhostButton danger onClick={doLogout}>退出登录</GhostButton></View>
  </AppShell>
}
