const storage = require('../../utils/storage')
const { roleLabel, quickActions } = require('../../utils/role')
const sessionRole = require('../../utils/session-role')
const { cents, dateTime } = require('../../utils/format')
const dashboard = require('../../services/dashboard')
const workflow = require('../../services/workflow')
const notifications = require('../../services/notifications')

Page({
  data: {
    loading: true,
    user: null,
    roleLabel: '',
    metrics: {},
    alerts: [],
    tasks: [],
    unread: 0,
    actions: [],
    canSwitchRole: false,
  },

  onShow() {
    if (!storage.hasAccessToken()) {
      wx.reLaunch({ url: '/pages/auth/login/index' })
      return
    }
    this.load()
  },

  load() {
    const user = storage.get(storage.keys.user, null)
    const scope = storage.get(storage.keys.scope, null)
    const role = sessionRole.ensureActiveRole(user, scope)
    this.setData({
      loading: true,
      user,
      roleLabel: roleLabel(role),
      actions: quickActions(role),
      canSwitchRole: sessionRole.hasMultipleRoles(user, scope),
    })

    Promise.all([
      dashboard.getOverview().catch(() => ({})),
      dashboard.getAlerts(5).catch(() => ({ items: [] })),
      workflow.listMyTasks({ limit: 5 }).catch(() => ({ items: [] })),
      notifications.unreadCount().catch(() => ({ count: 0 })),
    ]).then(([overview, alerts, tasks, unread]) => {
      this.setData({
        metrics: normalizeMetrics(overview.metrics || {}),
        alerts: (alerts.items || []).map(normalizeAlert),
        tasks: (tasks.items || []).slice(0, 5).map(normalizeTask),
        unread: unread.count || unread.unread_count || 0,
      })
    }).finally(() => this.setData({ loading: false }))
  },

  onNavigate(event) {
    const url = event.currentTarget.dataset.url
    if (url) wx.navigateTo({ url })
  },

  onSwitchRole() {
    wx.navigateTo({ url: '/pages/auth/role-select/index?from=home' })
  },

  onOpenTask(event) {
    const task = this.data.tasks[event.currentTarget.dataset.index]
    if (!task) return
    storage.set(storage.keys.selectedTask, task.raw)
    wx.navigateTo({ url: `/packages/workflow/detail/index?id=${task.id}` })
  },

  onLogout() {
    storage.clearSession()
    wx.reLaunch({ url: '/pages/auth/login/index' })
  },
})

function normalizeMetrics(metrics) {
  return {
    sales: cents(metrics.sales_amount_cents || metrics.today_sales_cents || 0),
    purchase: cents(metrics.purchase_amount_cents || metrics.today_purchase_cents || 0),
    documents: metrics.document_count || metrics.today_document_count || 0,
    lowStock: metrics.low_stock_count || 0,
  }
}

function normalizeAlert(item) {
  return {
    title: item.title || item.message || '库存预警',
    note: item.note || item.level || '',
  }
}

function normalizeTask(item) {
  return {
    id: item.id,
    title: item.node_name || item.node || '待办任务',
    note: dateTime(item.created_at),
    status: item.status,
    raw: item,
  }
}
