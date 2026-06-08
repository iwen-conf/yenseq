const { statusText } = require('../../utils/format')

const themeMap = {
  pending: 'warning',
  running: 'primary',
  done: 'success',
  completed: 'success',
  approved: 'success',
  rejected: 'danger',
  canceled: 'default',
  draft: 'default',
  submitted: 'primary',
  shipped: 'primary',
  received: 'success',
}

Component({
  properties: {
    status: {
      type: String,
      value: '',
    },
  },

  data: {
    label: '',
    theme: 'default',
  },

  observers: {
    status(value) {
      const normalized = String(value || '').toLowerCase()
      this.setData({
        label: statusText(normalized),
        theme: themeMap[normalized] || 'default',
      })
    },
  },
})
