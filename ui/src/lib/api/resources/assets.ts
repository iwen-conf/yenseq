/* eslint-disable @typescript-eslint/no-explicit-any */
import { api } from '../client'
import type { AxiosRequestConfig } from 'axios'
import type { ListEnvelope } from '@/types/api'

export interface AssetCategory {
  id: string
  parent_id: string | null
  code: string
  name: string
  path: string
  depth: number
  status: string
  created_at: string
  updated_at: string
  children?: AssetCategory[]
}

export interface Asset {
  id: string
  code: string
  name: string
  status: string
  category_id: string
  category: { id: string; path: string; name: string }
  holder?: { user_id: string; name: string }
  store?: { id: string; name: string }
  org_node_id: string
  purchase_date?: string
  purchase_cost_cents?: number
  supplier_id?: string
  warranty_until?: string
  spec_json?: Record<string, any>
  remark?: string
  created_at: string
  updated_at: string
}

export interface AssetEvent {
  id: string
  event_type: string
  from_status?: string
  to_status: string
  actor: { user_id: string; name: string }
  biz_ref_type?: string
  biz_ref_id?: string
  payload_json?: Record<string, any>
  occurred_at: string
}

export interface AssetDetailResponse {
  asset: Asset
  events: AssetEvent[]
}

export interface AssetClaim {
  id: string
  no: string
  asset_id: string
  asset?: Asset
  requester_id: string
  org_node_id: string
  expected_return_date?: string
  purpose?: string
  status: string
  created_at: string
  updated_at: string
}

export interface AssetRepair {
  id: string
  no: string
  asset_id: string
  asset?: Asset
  requester_id: string
  org_node_id: string
  problem: string
  vendor?: string
  estimated_cost_cents?: number
  actual_cost_cents?: number
  status: string
  prior_asset_status?: string
  created_at: string
  updated_at: string
}

export interface AssetScrap {
  id: string
  no: string
  asset_id: string
  asset?: Asset
  requester_id: string
  org_node_id: string
  reason: string
  residual_value_cents?: number
  status: string
  created_at: string
  updated_at: string
}

export const assetsApi = {
  // Categories
  listCategories(config?: AxiosRequestConfig) {
    return api.get<ListEnvelope<AssetCategory>>('/asset-categories', config).then(res => res.data)
  },
  createCategory(payload: Partial<AssetCategory>, config?: AxiosRequestConfig) {
    return api.post<AssetCategory>('/asset-categories', payload, config).then(res => res.data)
  },
  updateCategory(id: string, payload: Partial<AssetCategory>, config?: AxiosRequestConfig) {
    return api.patch<AssetCategory>(`/asset-categories/${id}`, payload, config).then(res => res.data)
  },
  reparentCategory(id: string, payload: { parent_id: string | null }, config?: AxiosRequestConfig) {
    return api.post(`/asset-categories/${id}/reparent`, payload, config).then(res => res.data)
  },
  inactivateCategory(id: string, config?: AxiosRequestConfig) {
    return api.post(`/asset-categories/${id}/inactivate`, {}, config).then(res => res.data)
  },

  // Assets
  listAssets(params?: Record<string, any>, config?: AxiosRequestConfig) {
    return api.get<ListEnvelope<Asset>>('/assets', { ...config, params }).then(res => res.data)
  },
  createAsset(payload: Partial<Asset>, config?: AxiosRequestConfig) {
    return api.post<Asset>('/assets', payload, config).then(res => res.data)
  },
  getAsset(id: string, config?: AxiosRequestConfig) {
    return api.get<AssetDetailResponse>(`/assets/${id}`, config).then(res => res.data)
  },
  getAssetByCode(code: string, config?: AxiosRequestConfig) {
    return api.get<AssetDetailResponse>(`/assets/by-code/${code}`, config).then(res => res.data)
  },
  updateAsset(id: string, payload: Partial<Asset>, config?: AxiosRequestConfig) {
    return api.patch<AssetDetailResponse>(`/assets/${id}`, payload, config).then(res => res.data)
  },

  // Claims
  listClaims(params?: Record<string, any>, config?: AxiosRequestConfig) {
    return api.get<ListEnvelope<AssetClaim>>('/asset-claims', { ...config, params }).then(res => res.data)
  },
  createClaim(payload: Partial<AssetClaim>, config?: AxiosRequestConfig) {
    return api.post<AssetClaim>('/asset-claims', payload, config).then(res => res.data)
  },
  getClaim(id: string, config?: AxiosRequestConfig) {
    return api.get<AssetClaim>(`/asset-claims/${id}`, config).then(res => res.data)
  },
  resubmitClaim(id: string, payload: Partial<AssetClaim>, config?: AxiosRequestConfig) {
    return api.post<AssetClaim>(`/asset-claims/${id}/resubmit`, payload, config).then(res => res.data)
  },
  returnClaim(id: string, payload?: any, config?: AxiosRequestConfig) {
    return api.post(`/asset-claims/${id}/return`, payload, config).then(res => res.data)
  },

  // Repairs
  listRepairs(params?: Record<string, any>, config?: AxiosRequestConfig) {
    return api.get<ListEnvelope<AssetRepair>>('/asset-repairs', { ...config, params }).then(res => res.data)
  },
  createRepair(payload: Partial<AssetRepair>, config?: AxiosRequestConfig) {
    return api.post<AssetRepair>('/asset-repairs', payload, config).then(res => res.data)
  },
  getRepair(id: string, config?: AxiosRequestConfig) {
    return api.get<AssetRepair>(`/asset-repairs/${id}`, config).then(res => res.data)
  },
  resubmitRepair(id: string, payload: Partial<AssetRepair>, config?: AxiosRequestConfig) {
    return api.post<AssetRepair>(`/asset-repairs/${id}/resubmit`, payload, config).then(res => res.data)
  },
  completeRepair(id: string, payload?: { actual_cost_cents?: number }, config?: AxiosRequestConfig) {
    return api.post(`/asset-repairs/${id}/complete`, payload, config).then(res => res.data)
  },

  // Scraps
  listScraps(params?: Record<string, any>, config?: AxiosRequestConfig) {
    return api.get<ListEnvelope<AssetScrap>>('/asset-scraps', { ...config, params }).then(res => res.data)
  },
  createScrap(payload: Partial<AssetScrap>, config?: AxiosRequestConfig) {
    return api.post<AssetScrap>('/asset-scraps', payload, config).then(res => res.data)
  },
  getScrap(id: string, config?: AxiosRequestConfig) {
    return api.get<AssetScrap>(`/asset-scraps/${id}`, config).then(res => res.data)
  },
  resubmitScrap(id: string, payload: Partial<AssetScrap>, config?: AxiosRequestConfig) {
    return api.post<AssetScrap>(`/asset-scraps/${id}/resubmit`, payload, config).then(res => res.data)
  },
}
