import type { AxiosRequestConfig } from 'axios'

import { api } from '../client'
import { downloadWorkbook, type WorkbookSaveOptions } from '../download'
import { unwrap, type Envelope } from '../envelope'
import type {
  BusinessDocument,
  BusinessDocumentCreatePayload,
  ListEnvelope,
  PurchaseInbound,
  PurchaseInboundCreatePayload,
  PurchaseReturn,
  PurchaseReturnCreatePayload,
  SalesOutbound,
  SalesOutboundCreatePayload,
  SalesReturn,
  SalesReturnCreatePayload,
  StockAdjust,
  StockAdjustCreatePayload,
  StockCount,
  StockCountCreatePayload,
} from '@/types/api'

export type DocumentKind = 'purchase-inbound' | 'purchase-return' | 'sales-outbound' | 'sales-return' | 'stock-count' | 'stock-adjust'

export type DocumentAction = 'submit' | 'approve' | 'cancel'

export interface DocumentListQuery {
  status?: string
  limit?: number
}

interface DocumentEndpoint {
  path: string
  filename: string
}

const ENDPOINTS: Record<DocumentKind, DocumentEndpoint> = {
  'purchase-inbound': {
    path: '/purchase-inbounds',
    filename: 'cloudpsi-purchase-inbound.xlsx',
  },
  'purchase-return': {
    path: '/purchase-returns',
    filename: 'cloudpsi-purchase-return.xlsx',
  },
  'sales-outbound': {
    path: '/sales-outbounds',
    filename: 'cloudpsi-sales-outbound.xlsx',
  },
  'sales-return': {
    path: '/sales-returns',
    filename: 'cloudpsi-sales-return.xlsx',
  },
  'stock-count': {
    path: '/stock-counts',
    filename: 'cloudpsi-stock-count.xlsx',
  },
  'stock-adjust': {
    path: '/stock-adjusts',
    filename: 'cloudpsi-stock-adjust.xlsx',
  },
}

type DocumentByKind<K extends DocumentKind> = K extends 'purchase-inbound'
  ? PurchaseInbound
  : K extends 'purchase-return'
    ? PurchaseReturn
    : K extends 'sales-outbound'
      ? SalesOutbound
      : K extends 'sales-return'
        ? SalesReturn
        : K extends 'stock-count'
          ? StockCount
          : K extends 'stock-adjust'
            ? StockAdjust
            : BusinessDocument

type CreatePayloadByKind<K extends DocumentKind> = K extends 'purchase-inbound'
  ? PurchaseInboundCreatePayload
  : K extends 'purchase-return'
    ? PurchaseReturnCreatePayload
    : K extends 'sales-outbound'
      ? SalesOutboundCreatePayload
      : K extends 'sales-return'
        ? SalesReturnCreatePayload
        : K extends 'stock-count'
          ? StockCountCreatePayload
          : K extends 'stock-adjust'
            ? StockAdjustCreatePayload
            : BusinessDocumentCreatePayload

function endpoint(kind: DocumentKind): DocumentEndpoint {
  return ENDPOINTS[kind]
}

function listConfig(query: DocumentListQuery | undefined, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  const params: Record<string, string | number> = {}
  if (query?.status) params.status = query.status
  if (query?.limit !== undefined) params.limit = query.limit
  if (Object.keys(params).length > 0) cfg.params = params
  return cfg
}

export const documentsApi = {
  list: async <K extends DocumentKind>(kind: K, query?: DocumentListQuery, signal?: AbortSignal): Promise<DocumentByKind<K>[]> => {
    const res = await api.get<Envelope<ListEnvelope<DocumentByKind<K>>>>(endpoint(kind).path, listConfig(query, signal))
    return unwrap(res.data).items
  },

  get: async <K extends DocumentKind>(kind: K, id: string, signal?: AbortSignal): Promise<DocumentByKind<K>> => {
    const cfg: AxiosRequestConfig = signal ? { signal } : {}
    const res = await api.get<Envelope<DocumentByKind<K>>>(`${endpoint(kind).path}/${encodeURIComponent(id)}`, cfg)
    return unwrap(res.data)
  },

  create: async <K extends DocumentKind>(kind: K, payload: CreatePayloadByKind<K>, idempotencyKey?: string): Promise<DocumentByKind<K>> => {
    const res = await api.post<Envelope<DocumentByKind<K>>>(
      endpoint(kind).path,
      payload,
      idempotencyKey ? { headers: { 'Idempotency-Key': idempotencyKey } } : undefined,
    )
    return unwrap(res.data)
  },

  action: async <K extends DocumentKind>(
    kind: K,
    id: string,
    action: DocumentAction,
    idempotencyKey?: string,
  ): Promise<DocumentByKind<K>> => {
    const res = await api.post<Envelope<DocumentByKind<K>>>(
      `${endpoint(kind).path}/${encodeURIComponent(id)}/${action}`,
      undefined,
      idempotencyKey ? { headers: { 'Idempotency-Key': idempotencyKey } } : undefined,
    )
    return unwrap(res.data)
  },

  export: (kind: DocumentKind, id: string, options?: WorkbookSaveOptions) =>
    downloadWorkbook(`${endpoint(kind).path}/${encodeURIComponent(id)}/export`, undefined, endpoint(kind).filename, options),
}
