const { request } = require('./request')
const { toQuery } = require('../utils/query')

function unwrapItems(payload) {
  if (Array.isArray(payload)) return payload
  return payload?.items || []
}

function listInventory(params = {}) {
  return request({ url: `/inventory${toQuery(params)}` }).then((data) => ({
    ...data,
    items: unwrapItems(data),
  }))
}

function listMovements(params = {}) {
  return request({ url: `/stock-movements${toQuery(params)}` })
}

module.exports = {
  listInventory,
  listMovements,
}
