const { request } = require('./request')
const { toQuery } = require('../utils/query')

function unwrapItems(payload) {
  if (Array.isArray(payload)) return payload
  return payload?.items || []
}

function list(params = {}) {
  return request({ url: `/order-requests${toQuery(params)}` }).then((data) => ({
    ...data,
    items: unwrapItems(data),
  }))
}

function get(id) {
  return request({ url: `/order-requests/${id}` })
}

function create(data) {
  return request({
    url: '/order-requests',
    method: 'POST',
    data,
  })
}

function resubmit(id) {
  return request({
    url: `/order-requests/${id}/resubmit`,
    method: 'POST',
  })
}

module.exports = {
  list,
  get,
  create,
  resubmit,
}
