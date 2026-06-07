import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { adHocPurchases, orderRequests, storeTransfers, stockDamages, workflow, shipments } from '../api/resources/supply-chain'
import type { AdHocPurchaseCreateParam, OrderRequestCreateParam, StoreTransferCreateParam, StockDamageCreateParam, ShipmentUpdateParams, Shipment } from '../api/resources/supply-chain'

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

// -- Ad-hoc Purchases --

export function useAdHocPurchasesQuery(params?: { status?: string; limit?: number }) {
  return useQuery({
    queryKey: ['ad-hoc-purchases', params],
    queryFn: () => adHocPurchases.list(params),
  })
}

export function useAdHocPurchaseQuery(id: string | undefined) {
  return useQuery({
    queryKey: ['ad-hoc-purchases', id],
    queryFn: () => (id ? adHocPurchases.get(id) : Promise.reject(new Error('no id'))),
    enabled: !!id,
  })
}

export function useCreateAdHocPurchase() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: AdHocPurchaseCreateParam) => adHocPurchases.create(data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['ad-hoc-purchases'] }),
  })
}

export function useResubmitAdHocPurchase() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => adHocPurchases.resubmit(id),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: ['ad-hoc-purchases'] })
      qc.invalidateQueries({ queryKey: ['ad-hoc-purchases', id] })
    },
  })
}

// -- Workflow --

export function useMyTasksQuery(scope?: 'hq') {
  return useQuery({
    queryKey: ['workflow', 'my-tasks', scope ?? 'personal'],
    queryFn: () => workflow.listMyTasks(scope ? { scope } : undefined),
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
      qc.invalidateQueries({ queryKey: ['ad-hoc-purchases'] })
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
      qc.invalidateQueries({ queryKey: ['ad-hoc-purchases'] })
    },
  })
}

export function useWorkflowInstanceQuery(bizType: string, bizId: string) {
  return useQuery({
    queryKey: ['workflow', 'instances', bizType, bizId],
    queryFn: () => workflow.getInstanceByBiz(bizType, bizId),
    enabled: !!bizType && !!bizId,
  })
}

export function useWorkflowInstanceTasksQuery(bizType: string, bizId: string) {
  return useQuery({
    queryKey: ['workflow', 'instances', bizType, bizId, 'tasks'],
    queryFn: () => workflow.listInstanceTasksByBiz(bizType, bizId),
    enabled: !!bizType && !!bizId,
  })
}

export function useShipmentByBizQuery(bizType: string, bizId: string | undefined) {
  return useQuery({
  queryKey: ['shipments', 'by-biz', bizType, bizId],
  queryFn: async () => {
    if (!bizId) return null
    // Fallback: list top 500 and filter on client as backend does not support biz_id filter
    const all = await shipments.list({ limit: 500 })
    return all.items?.find((s: Shipment) => s.biz_type === bizType && s.biz_id === bizId) || null
  },
  enabled: !!bizId,
})
}

export function useAllocateShipment() {
const qc = useQueryClient()
return useMutation({
  mutationFn: ({ id, params }: { id: string; params: ShipmentUpdateParams }) => shipments.allocate(id, params),
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['shipments'] })
    qc.invalidateQueries({ queryKey: ['order-requests'] })
    qc.invalidateQueries({ queryKey: ['store-transfers'] })
  },
})
}

export function useShipShipment() {
const qc = useQueryClient()
return useMutation({
  mutationFn: ({ id, params }: { id: string; params: ShipmentUpdateParams }) => shipments.ship(id, params),
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['shipments'] })
    qc.invalidateQueries({ queryKey: ['order-requests'] })
    qc.invalidateQueries({ queryKey: ['store-transfers'] })
  },
})
}

export function useReceiveShipment() {
const qc = useQueryClient()
return useMutation({
  mutationFn: (id: string) => shipments.receive(id),
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['shipments'] })
    qc.invalidateQueries({ queryKey: ['order-requests'] })
    qc.invalidateQueries({ queryKey: ['store-transfers'] })
  },
})
}
