const workflow = require('../../../services/workflow')
const storage = require('../../../utils/storage')
const { dateTime } = require('../../../utils/format')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    loading: false,
    tasks: [],
  },

  onShow() {
    this.load()
  },

  onPullDownRefresh() {
    this.load().finally(() => wx.stopPullDownRefresh())
  },

  load() {
    this.setData({ loading: true })
    return workflow.listMyTasks({ limit: 50 })
      .then((res) => {
        this.setData({ tasks: (res.items || []).map(normalizeTask) })
      })
      .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
      .finally(() => this.setData({ loading: false }))
  },

  onOpen(event) {
    const task = this.data.tasks[event.currentTarget.dataset.index]
    if (!task) return
    storage.set(storage.keys.selectedTask, task.raw)
    wx.navigateTo({ url: `/packages/workflow/detail/index?id=${task.id}` })
  },
})

function normalizeTask(item) {
  return {
    id: item.id,
    title: item.node_name || item.node || '待办任务',
    note: `${item.assignee_ref || ''} ${dateTime(item.created_at)}`,
    status: item.status,
    raw: item,
  }
}
