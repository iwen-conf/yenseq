import { useMutation, useQuery, useQueryClient, type UseQueryOptions } from '@tanstack/react-query'

import { inventoryApi, stockMovementsApi } from '@/lib/api/resources/inventory'
import type { WorkbookSaveOptions } from '@/lib/api/download'
import { queryKeys } from '@/lib/queries/keys'
import type { InventoryQuery, StockMovement } from '@/types/api'

interface InventoryListQuery {
  keyword?: string
}

interface StockMovementsListQuery {
  product_id?: string
  limit?: number
}

type InventoryQueryOptions = Omit<
  UseQueryOptions<InventoryQuery, Error, InventoryQuery, readonly unknown[]>,
  'queryKey' | 'queryFn'
>

type StockMovementsQueryOptions = Omit<
  UseQueryOptions<StockMovement[], Error, StockMovement[], readonly unknown[]>,
  'queryKey' | 'queryFn'
>

export function useInventoryQuery(query: InventoryListQuery = {}, options?: InventoryQueryOptions) {
  const keyword = query.keyword?.trim() ?? ''
  return useQuery<InventoryQuery, Error, InventoryQuery, readonly unknown[]>({
    queryKey: queryKeys.inventory.list(keyword),
    queryFn: ({ signal }) => inventoryApi.get({ keyword }, signal),
    staleTime: 30_000,
    ...options,
  })
}

export function useStockMovementsQuery(
  query: StockMovementsListQuery = {},
  options?: StockMovementsQueryOptions,
) {
  return useQuery<StockMovement[], Error, StockMovement[], readonly unknown[]>({
    queryKey: queryKeys.inventory.movements(query as Record<string, unknown>),
    queryFn: ({ signal }) => stockMovementsApi.list(query, signal),
    staleTime: 15_000,
    ...options,
  })
}

export function useInventoryExportMutation() {
  return useMutation<void, Error, WorkbookSaveOptions | undefined>({
    mutationFn: (options) => inventoryApi.export(options),
  })
}

export function useStockMovementsExportMutation() {
  return useMutation<void, Error, { query?: StockMovementsListQuery; options?: WorkbookSaveOptions } | undefined>({
    mutationFn: (payload) => stockMovementsApi.export(payload?.query, payload?.options),
  })
}

/** 拒绝刷新陈旧库存数据：单据写操作后调用 */
export function useInvalidateInventory() {
  const qc = useQueryClient()
  return () => {
    qc.invalidateQueries({ queryKey: queryKeys.inventory.all })
  }
}
