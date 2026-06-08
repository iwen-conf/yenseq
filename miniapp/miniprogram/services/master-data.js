const { request } = require('./request')

function listProducts(keyword = '') {
  const query = keyword ? `?keyword=${encodeURIComponent(keyword)}` : ''
  return request({ url: `/products${query}` })
}

function listWarehouses() {
  return request({ url: '/warehouses' })
}

function listSuppliers() {
  return request({ url: '/suppliers' })
}

module.exports = {
  listProducts,
  listWarehouses,
  listSuppliers,
}
