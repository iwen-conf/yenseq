const { request } = require('./request')

function unreadCount() {
  return request({ url: '/notifications/unread-count' })
}

function list(limit = 10) {
  return request({ url: `/notifications?limit=${limit}` })
}

module.exports = {
  unreadCount,
  list,
}
