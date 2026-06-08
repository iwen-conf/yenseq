const { request } = require('./request')
const { toQuery } = require('../utils/query')

function unwrapItems(payload) {
  if (Array.isArray(payload)) return payload
  return payload?.items || []
}

function listMyTasks(params = {}) {
  return request({ url: `/workflow/tasks${toQuery(params)}` }).then((data) => ({
    ...data,
    items: unwrapItems(data),
  }))
}

function approveTask(id, comment = '') {
  return request({
    url: `/workflow/tasks/${id}/approve`,
    method: 'POST',
    data: { comment },
  })
}

function rejectTask(id, comment = '') {
  return request({
    url: `/workflow/tasks/${id}/reject`,
    method: 'POST',
    data: { comment },
  })
}

module.exports = {
  listMyTasks,
  approveTask,
  rejectTask,
}
