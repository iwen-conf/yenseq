const { request } = require('./request')
const { toQuery } = require('../utils/query')

function unwrapItems(payload) {
  if (Array.isArray(payload)) return payload
  return payload?.items || []
}

function normalizeParams(params, defaults) {
  if (typeof params === 'string') {
    return { ...defaults, keyword: params }
  }
  return { ...defaults, ...(params || {}) }
}

function withItems(data) {
  return {
    ...data,
    items: unwrapItems(data),
  }
}

function listProducts(params = {}) {
  return request({ url: `/products${toQuery(normalizeParams(params, { limit: 50 }))}` })
    .then(withItems)
}

function listWarehouses(params = {}) {
  return request({ url: `/warehouses${toQuery(normalizeParams(params, { limit: 50 }))}` })
    .then(withItems)
}

function listSuppliers(params = {}) {
  return request({ url: `/suppliers${toQuery(normalizeParams(params, { limit: 50 }))}` })
    .then(withItems)
}

module.exports = {
  listProducts,
  listWarehouses,
  listSuppliers,
}
