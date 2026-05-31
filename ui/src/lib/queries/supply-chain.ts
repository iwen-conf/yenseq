import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { orderRequests, storeTransfers, stockDamages, workflow } from '../api/resources/supply-chain'
import type { OrderRequestCreateParam, StoreTransferCreateParam, StockDamageCreateParam } from '../api/resources/supply-chain'

// -- Order Requests --

export function useOrderRequestsQuery(params?: { status?: string; limit?: number }) {
  return useQuery({
    queryKey: ['order-requests', params],
    queryFn: () => orderRequests.list(params),
  })
}

export function useOrderRequestQuery(id: string | undefined) {
  return useQuery({
    queryKey: ['order-requests', id],
    queryFn: () => (id ? orderRequests.get(id) : Promise.reject(new Error('no id'))),
    enabled: !!id,
  })
}

export function useCreateOrderRequest() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: OrderRequestCreateParam) => orderRequests.create(data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['order-requests'] }),
  })
}

export function useResubmitOrderRequest() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => orderRequests.resubmit(id),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: ['order-requests'] })
      qc.invalidateQueries({ queryKey: ['order-requests', id] })
    },
  })
}

// -- Store Transfers --

export function useStoreTransfersQuery(params?: { status?: string; limit?: number }) {
  return useQuery({
    queryKey: ['store-transfers', params],
    queryFn: () => storeTransfers.list(params),
  })
}

export function useStoreTransferQuery(id: string | undefined) {
  return useQuery({
    queryKey: ['store-transfers', id],
    queryFn: () => (id ? storeTransfers.get(id) : Promise.reject(new Error('no id'))),
    enabled: !!id,
  })
}

export function useCreateStoreTransfer() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: StoreTransferCreateParam) => storeTransfers.create(data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['store-transfers'] }),
  })
}

export function useResubmitStoreTransfer() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => storeTransfers.resubmit(id),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: ['store-transfers'] })
      qc.invalidateQueries({ queryKey: ['store-transfers', id] })
    },
  })
}

// -- Stock Damages --

export function useStockDamagesQuery(params?: { status?: string; limit?: number }) {
  return useQuery({
    queryKey: ['stock-damages', params],
    queryFn: () => stockDamages.list(params),
  })
}

export function useStockDamageQuery(id: string | undefined) {
  return useQuery({
    queryKey: ['stock-damages', id],
    queryFn: () => (id ? stockDamages.get(id) : Promise.reject(new Error('no id'))),
    enabled: !!id,
  })
}

export function useCreateStockDamage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: StockDamageCreateParam) => stockDamages.create(data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['stock-damages'] }),
  })
}

export function useResubmitStockDamage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => stockDamages.resubmit(id),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: ['stock-damages'] })
      qc.invalidateQueries({ queryKey: ['stock-damages', id] })
    },
  })
}

// -- Workflow --

export function useMyTasksQuery() {
  return useQuery({
    queryKey: ['workflow', 'my-tasks'],
    queryFn: () => workflow.listMyTasks(),
    refetchInterval: 30_000, // polls every 30s
    refetchIntervalInBackground: false, // pause on blur
  })
}

export function useApproveTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, comment }: { id: string; comment?: string }) => workflow.approve(id, comment),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['workflow', 'my-tasks'] })
      // also invalidate documents since status changed
      qc.invalidateQueries({ queryKey: ['order-requests'] })
      qc.invalidateQueries({ queryKey: ['store-transfers'] })
      qc.invalidateQueries({ queryKey: ['stock-damages'] })
    },
  })
}

export function useRejectTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, comment }: { id: string; comment: string }) => workflow.reject(id, comment),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['workflow', 'my-tasks'] })
      qc.invalidateQueries({ queryKey: ['order-requests'] })
      qc.invalidateQueries({ queryKey: ['store-transfers'] })
      qc.invalidateQueries({ queryKey: ['stock-damages'] })
    },
  })
}
