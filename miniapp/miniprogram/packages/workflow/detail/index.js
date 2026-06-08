const workflow = require('../../../services/workflow')
const storage = require('../../../utils/storage')
const { dateTime } = require('../../../utils/format')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    id: '',
    task: null,
    comment: '',
    submitting: false,
  },

  onLoad(query) {
    const task = storage.get(storage.keys.selectedTask, null)
    this.setData({
      id: query.id || task?.id || '',
      task: task ? normalizeTask(task) : null,
    })
  },

  onCommentChange(event) {
    this.setData({ comment: event.detail.value })
  },

  onApprove() {
    this.confirmAction('通过审批', () => workflow.approveTask(this.data.id, this.data.comment))
  },

  onReject() {
    if (!this.data.comment.trim()) {
      wx.showToast({ title: '请填写驳回原因', icon: 'none' })
      return
    }
    this.confirmAction('驳回审批', () => workflow.rejectTask(this.data.id, this.data.comment))
  },

  confirmAction(title, action) {
    wx.showModal({
      title,
      content: '确认后将立即提交审批结果。',
      confirmColor: '#0052d9',
      success: (res) => {
        if (!res.confirm) return
        this.setData({ submitting: true })
        action()
          .then(() => {
            wx.showToast({ title: '已提交', icon: 'success' })
            setTimeout(() => wx.navigateBack(), 500)
          })
          .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
          .finally(() => this.setData({ submitting: false }))
      },
    })
  },
})

function normalizeTask(item) {
  return {
    id: item.id,
    title: item.node_name || item.node || '待办任务',
    status: item.status,
    assignee: item.assignee_ref || '-',
    createdAt: dateTime(item.created_at),
    instanceId: item.instance_id || '-',
  }
}
