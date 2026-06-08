const { request } = require('./request')

function getOverview() {
  return request({ url: '/dashboard/overview' })
}

function getAlerts(limit = 5) {
  return request({ url: `/dashboard/alerts?limit=${limit}` })
}

function getMeScope() {
  return request({ url: '/me/scope' })
}

module.exports = {
  getOverview,
  getAlerts,
  getMeScope,
}
