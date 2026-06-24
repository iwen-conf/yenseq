import type { AxiosRequestConfig } from 'axios'

import { api } from '../client'
import { downloadWorkbook } from '../download'
import { unwrap, type Envelope } from '../envelope'
import type {
  Customer,
  ImportSummary,
  ListEnvelope,
  PartyWritePayload,
  Product,
  ProductWritePayload,
  Store,
  StoreWritePayload,
  Supplier,
  SupplierProduct,
  SupplierProductWritePayload,
  Warehouse,
  WarehouseWritePayload,
} from '@/types/api'

interface ListQuery {
  keyword?: string
  limit?: number
}

function listConfig(query: ListQuery | undefined, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  const params: Record<string, string | number> = {}
  if (query?.keyword) params.keyword = query.keyword
  if (query?.limit !== undefined) params.limit = query.limit
  if (Object.keys(params).length > 0) cfg.params = params
  return cfg
}

function importConfig(file: File, signal?: AbortSignal): { form: FormData; cfg: AxiosRequestConfig } {
  const form = new FormData()
  form.append('file', file)
  const cfg: AxiosRequestConfig = {
    headers: { 'Content-Type': 'multipart/form-data' },
  }
  if (signal) cfg.signal = signal
  return { form, cfg }
}

export const productsApi = {
  list: async (query?: ListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<Product>>>('/products', listConfig(query, signal))
    return unwrap(res.data).items
  },
  get: async (id: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<Product>>(`/products/${encodeURIComponent(id)}`, cfg)
    return unwrap(res.data)
  },
  create: async (payload: ProductWritePayload) => {
    const res = await api.post<Envelope<Product>>('/products', payload)
    return unwrap(res.data)
  },
  update: async (id: string, payload: ProductWritePayload) => {
    const res = await api.patch<Envelope<Product>>(`/products/${encodeURIComponent(id)}`, payload)
    return unwrap(res.data)
  },
  delete: async (id: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(`/products/${encodeURIComponent(id)}`)
    return unwrap(res.data)
  },
  import: async (file: File, signal?: AbortSignal) => {
    const { form, cfg } = importConfig(file, signal)
    const res = await api.post<Envelope<ImportSummary>>('/products/import', form, cfg)
    return unwrap(res.data)
  },
  downloadTemplate: () =>
    downloadWorkbook('/products/import-template', undefined, 'cloudpsi-products-template.xlsx'),
}

export const suppliersApi = {
  list: async (query?: ListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<Supplier>>>('/suppliers', listConfig(query, signal))
    return unwrap(res.data).items
  },
  get: async (id: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<Supplier>>(`/suppliers/${encodeURIComponent(id)}`, cfg)
    return unwrap(res.data)
  },
  create: async (payload: PartyWritePayload) => {
    const res = await api.post<Envelope<Supplier>>('/suppliers', payload)
    return unwrap(res.data)
  },
  update: async (id: string, payload: PartyWritePayload) => {
    const res = await api.patch<Envelope<Supplier>>(`/suppliers/${encodeURIComponent(id)}`, payload)
    return unwrap(res.data)
  },
  delete: async (id: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(`/suppliers/${encodeURIComponent(id)}`)
    return unwrap(res.data)
  },
  listProducts: async (id: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<ListEnvelope<SupplierProduct>>>(
      `/suppliers/${encodeURIComponent(id)}/products`,
      cfg,
    )
    return unwrap(res.data).items
  },
  saveProduct: async (supplierId: string, payload: SupplierProductWritePayload) => {
    const relationId = payload.id?.trim()
    const path = relationId
      ? `/suppliers/${encodeURIComponent(supplierId)}/products/${encodeURIComponent(relationId)}`
      : `/suppliers/${encodeURIComponent(supplierId)}/products`
    const res = relationId
      ? await api.patch<Envelope<SupplierProduct>>(path, payload)
      : await api.post<Envelope<SupplierProduct>>(path, payload)
    return unwrap(res.data)
  },
  deleteProduct: async (supplierId: string, relationId: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(
      `/suppliers/${encodeURIComponent(supplierId)}/products/${encodeURIComponent(relationId)}`,
    )
    return unwrap(res.data)
  },
  quoteProduct: async (supplierId: string, productId: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = {
      params: { product_id: productId },
    }
    if (signal) cfg.signal = signal
    const res = await api.get<Envelope<SupplierProduct>>(
      `/suppliers/${encodeURIComponent(supplierId)}/products/quote`,
      cfg,
    )
    return unwrap(res.data)
  },
  import: async (file: File, signal?: AbortSignal) => {
    const { form, cfg } = importConfig(file, signal)
    const res = await api.post<Envelope<ImportSummary>>('/suppliers/import', form, cfg)
    return unwrap(res.data)
  },
  downloadTemplate: () =>
    downloadWorkbook('/suppliers/import-template', undefined, 'cloudpsi-suppliers-template.xlsx'),
}

export const customersApi = {
  list: async (query?: ListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<Customer>>>('/customers', listConfig(query, signal))
    return unwrap(res.data).items
  },
  get: async (id: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<Customer>>(`/customers/${encodeURIComponent(id)}`, cfg)
    return unwrap(res.data)
  },
  create: async (payload: PartyWritePayload) => {
    const res = await api.post<Envelope<Customer>>('/customers', payload)
    return unwrap(res.data)
  },
  update: async (id: string, payload: PartyWritePayload) => {
    const res = await api.patch<Envelope<Customer>>(`/customers/${encodeURIComponent(id)}`, payload)
    return unwrap(res.data)
  },
  delete: async (id: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(`/customers/${encodeURIComponent(id)}`)
    return unwrap(res.data)
  },
  import: async (file: File, signal?: AbortSignal) => {
    const { form, cfg } = importConfig(file, signal)
    const res = await api.post<Envelope<ImportSummary>>('/customers/import', form, cfg)
    return unwrap(res.data)
  },
  downloadTemplate: () =>
    downloadWorkbook('/customers/import-template', undefined, 'cloudpsi-customers-template.xlsx'),
}

export const warehousesApi = {
  list: async (query?: ListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<Warehouse>>>('/warehouses', listConfig(query, signal))
    return unwrap(res.data).items
  },
  create: async (payload: WarehouseWritePayload) => {
    const res = await api.post<Envelope<Warehouse>>('/warehouses', payload)
    return unwrap(res.data)
  },
  update: async (id: string, payload: WarehouseWritePayload) => {
    const res = await api.patch<Envelope<Warehouse>>(`/warehouses/${encodeURIComponent(id)}`, payload)
    return unwrap(res.data)
  },
  delete: async (id: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(`/warehouses/${encodeURIComponent(id)}`)
    return unwrap(res.data)
  },
}

export const storesApi = {
  list: async (query?: ListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<Store>>>('/stores', listConfig(query, signal))
    return unwrap(res.data).items
  },
  get: async (id: string, signal?: AbortSignal) => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<Store>>(`/stores/${encodeURIComponent(id)}`, cfg)
    return unwrap(res.data)
  },
  create: async (payload: StoreWritePayload) => {
    const res = await api.post<Envelope<Store>>('/stores', payload)
    return unwrap(res.data)
  },
  update: async (id: string, payload: StoreWritePayload) => {
    const res = await api.patch<Envelope<Store>>(`/stores/${encodeURIComponent(id)}`, payload)
    return unwrap(res.data)
  },
  delete: async (id: string) => {
    const res = await api.delete<Envelope<{ deleted: boolean }>>(`/stores/${encodeURIComponent(id)}`)
    return unwrap(res.data)
  },
}
