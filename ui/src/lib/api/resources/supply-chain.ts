import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'
import type { ListEnvelope } from '@/types/api'

// --- Types ---

export interface DocumentLineParam {
  product_id: string
  quantity: number
  unit_price_cents?: number
  remark: string
}

export interface OrderRequestItem {
  id: string
  request_id: string
  product_id: string
  quantity: number
  unit_price_cents?: number
  remark: string
}

export interface OrderRequest {
  id: string
  no: string
  store_id: string
  org_node_id: string
  status: string
  total_amount_cents: number
  remark: string
  created_by: string
  created_at: string
  updated_at: string
  items?: OrderRequestItem[]
}

export interface OrderRequestCreateParam {
  store_id: string
  remark: string
  items: DocumentLineParam[]
}

export interface StoreTransferItem {
  id: string
  transfer_id: string
  product_id: string
  quantity: number
  unit_price_cents?: number
  remark: string
}

export interface StoreTransfer {
  id: string
  no: string
  from_store_id: string
  to_store_id: string
  org_node_id: string
  status: string
  remark: string
  created_by: string
  created_at: string
  updated_at: string
  items?: StoreTransferItem[]
}

export interface StoreTransferCreateParam {
  from_store_id: string
  to_store_id: string
  remark: string
  items: DocumentLineParam[]
}

export interface StockDamageItem {
  id: string
  damage_id: string
  product_id: string
  quantity: number
  unit_price_cents?: number
  remark: string
}

export interface StockDamage {
  id: string
  no: string
  store_id: string
  org_node_id: string
  reason: string
  status: string
  total_amount_cents: number
  remark: string
  created_by: string
  created_at: string
  updated_at: string
  items?: StockDamageItem[]
}

export interface StockDamageCreateParam {
  store_id: string
  reason: string
  remark: string
  items: DocumentLineParam[]
}

export interface WorkflowTask {
  id: string
  instance_id: string
  node: string
  assignee_type: string
  assignee_ref: string
  candidate_user_id?: string
  status: string
  action: string
  comment: string
  acted_by: string
  acted_at?: string
  created_at: string
}

// --- API Calls ---

export const orderRequests = {
  list(params?: { status?: string; limit?: number }) {
    return api.get<Envelope<ListEnvelope<OrderRequest>>>('/order-requests', { params }).then(res => unwrap(res.data))
  },
  get(id: string) {
    return api.get<Envelope<OrderRequest>>(`/order-requests/${id}`).then(res => unwrap(res.data))
  },
  create(data: OrderRequestCreateParam) {
    return api.post<Envelope<OrderRequest>>('/order-requests', data).then(res => unwrap(res.data))
  },
  resubmit(id: string) {
    return api.post<Envelope<OrderRequest>>(`/order-requests/${id}/resubmit`).then(res => unwrap(res.data))
  },
}

export const storeTransfers = {
  list(params?: { status?: string; limit?: number }) {
    return api.get<Envelope<ListEnvelope<StoreTransfer>>>('/store-transfers', { params }).then(res => unwrap(res.data))
  },
  get(id: string) {
    return api.get<Envelope<StoreTransfer>>(`/store-transfers/${id}`).then(res => unwrap(res.data))
  },
  create(data: StoreTransferCreateParam) {
    return api.post<Envelope<StoreTransfer>>('/store-transfers', data).then(res => unwrap(res.data))
  },
  resubmit(id: string) {
    return api.post<Envelope<StoreTransfer>>(`/store-transfers/${id}/resubmit`).then(res => unwrap(res.data))
  },
}

export const stockDamages = {
  list(params?: { status?: string; limit?: number }) {
    return api.get<Envelope<ListEnvelope<StockDamage>>>('/stock-damages', { params }).then(res => unwrap(res.data))
  },
  get(id: string) {
    return api.get<Envelope<StockDamage>>(`/stock-damages/${id}`).then(res => unwrap(res.data))
  },
  create(data: StockDamageCreateParam) {
    return api.post<Envelope<StockDamage>>('/stock-damages', data).then(res => unwrap(res.data))
  },
  resubmit(id: string) {
    return api.post<Envelope<StockDamage>>(`/stock-damages/${id}/resubmit`).then(res => unwrap(res.data))
  },
}

export const workflow = {
  listMyTasks() {
    return api.get<Envelope<ListEnvelope<WorkflowTask>>>('/workflow/tasks').then(res => unwrap(res.data))
  },
  approve(id: string, comment: string = '') {
    return api.post<Envelope<{ ok: boolean }>>(`/workflow/tasks/${id}/approve`, { comment }).then(res => unwrap(res.data))
  },
  reject(id: string, comment: string) {
    return api.post<Envelope<{ ok: boolean }>>(`/workflow/tasks/${id}/reject`, { comment }).then(res => unwrap(res.data))
  },
}
