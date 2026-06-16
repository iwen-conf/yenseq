import { request } from './request'
import { toQuery } from '@/utils/query'

function unwrapItems(payload: any) { return Array.isArray(payload) ? payload : payload?.items || [] }
export function listWarehouses(params: any = {}) { return request({ url: '/warehouses' + toQuery(params) }).then(unwrapItems) }
export function listProducts(params: any = {}) { return request({ url: '/products' + toQuery(params) }).then(unwrapItems) }
export function getSupplierQuote(supplierId: string, params: any = {}) { return request({ url: '/suppliers/' + supplierId + '/quote' + toQuery(params) }) }
