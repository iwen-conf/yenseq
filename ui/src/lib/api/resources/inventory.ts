import type { AxiosRequestConfig } from 'axios'

import { api } from '../client'
import { downloadWorkbook, type WorkbookSaveOptions } from '../download'
import { unwrap, type Envelope } from '../envelope'
import type {
  InventoryQuery,
  ListEnvelope,
  StockMovement,
} from '@/types/api'

interface InventoryListQuery {
  keyword?: string
}

interface StockMovementsListQuery {
  product_id?: string
  limit?: number
}

function buildInventoryConfig(query: InventoryListQuery | undefined, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  if (query?.keyword) cfg.params = { keyword: query.keyword }
  return cfg
}

function buildMovementsConfig(query: StockMovementsListQuery | undefined, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  const params: Record<string, string | number> = {}
  if (query?.product_id) params.product_id = query.product_id
  if (query?.limit !== undefined) params.limit = query.limit
  if (Object.keys(params).length > 0) cfg.params = params
  return cfg
}

export const inventoryApi = {
  get: async (query?: InventoryListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<InventoryQuery>>('/inventory', buildInventoryConfig(query, signal))
    return unwrap(res.data)
  },
  export: (options?: WorkbookSaveOptions) =>
    downloadWorkbook('/inventory/export', undefined, 'cloudpsi-inventory.xlsx', options),
}

export const stockMovementsApi = {
  list: async (query?: StockMovementsListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<StockMovement>>>('/stock-movements', buildMovementsConfig(query, signal))
    return unwrap(res.data).items
  },
  export: (query?: StockMovementsListQuery, options?: WorkbookSaveOptions) =>
    downloadWorkbook(
      '/stock-movements/export',
      query as Record<string, unknown> | undefined,
      'cloudpsi-stock-movements.xlsx',
      options,
    ),
}
