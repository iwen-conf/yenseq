import { api } from '@/lib/api/client'
import { unwrap, type Envelope } from '@/lib/api/envelope'
import type { 
  BISeriesResponse, 
  BIDimension, 
  BIBucket, 
  UserScopeResponse,
  DashboardMetrics,
  DashboardHotProduct,
  DashboardAlert,
  FreightSummaryRow,
} from './types'

export const dashboardApi = {
  getSales: async (params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) => {
    const res = await api.get<Envelope<BISeriesResponse>>('/bi/sales', { params })
    return unwrap(res.data)
  },
  getPurchase: async (params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) => {
    const res = await api.get<Envelope<BISeriesResponse>>('/bi/purchase', { params })
    return unwrap(res.data)
  },
  getInventory: async (params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) => {
    const res = await api.get<Envelope<BISeriesResponse>>('/bi/inventory', { params })
    return unwrap(res.data)
  },
  getMeScope: async () => {
    const res = await api.get<Envelope<UserScopeResponse>>('/me/scope')
    return unwrap(res.data)
  },
  getOverview: async () => {
    const res = await api.get<Envelope<{ metrics: DashboardMetrics; hot_products: DashboardHotProduct[]; recent_documents: unknown[] }>>('/dashboard/overview')
    return unwrap(res.data)
  },
  getTrends: async (params: { days?: number }) => {
    const res = await api.get<Envelope<{ items: unknown[] }>>('/dashboard/trends', { params })
    return unwrap(res.data)
  },
  getAlerts: async (params: { limit?: number }) => {
    const res = await api.get<Envelope<{ items: DashboardAlert[] }>>('/dashboard/alerts', { params })
    return unwrap(res.data)
  },
  getFreightSummary: async () => {
    const res = await api.get<Envelope<{ items: FreightSummaryRow[] }>>('/freight-records/summary')
    return unwrap(res.data)
  }
}
