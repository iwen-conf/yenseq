import { useQuery } from '@tanstack/react-query'
import { dashboardApi } from '../api'
import type { BIDimension, BIBucket } from '../types'

export function useBISales(params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) {
  return useQuery({
    queryKey: ['bi', 'sales', params],
    queryFn: () => dashboardApi.getSales(params),
    enabled: !!params.from && !!params.to,
  })
}

export function useBIPurchase(params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) {
  return useQuery({
    queryKey: ['bi', 'purchase', params],
    queryFn: () => dashboardApi.getPurchase(params),
    enabled: !!params.from && !!params.to,
  })
}

export function useBIInventory(params: { group_by?: BIDimension; bucket?: BIBucket; from?: string; to?: string }) {
  return useQuery({
    queryKey: ['bi', 'inventory', params],
    queryFn: () => dashboardApi.getInventory(params),
    enabled: !!params.from && !!params.to,
  })
}

export function useUserScope() {
  return useQuery({
    queryKey: ['me', 'scope'],
    queryFn: () => dashboardApi.getMeScope(),
  })
}

export function useDashboardOverview() {
  return useQuery({
    queryKey: ['dashboard', 'overview'],
    queryFn: () => dashboardApi.getOverview(),
  })
}

export function useDashboardTrends(days: number = 14) {
  return useQuery({
    queryKey: ['dashboard', 'trends', days],
    queryFn: () => dashboardApi.getTrends({ days }),
  })
}

export function useDashboardAlerts(limit: number = 12) {
  return useQuery({
    queryKey: ['dashboard', 'alerts', limit],
    queryFn: () => dashboardApi.getAlerts({ limit }),
  })
}

export function useDashboardFreightSummary() {
  return useQuery({
    queryKey: ['dashboard', 'freight-summary'],
    queryFn: () => dashboardApi.getFreightSummary(),
  })
}
