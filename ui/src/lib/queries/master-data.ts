import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryOptions,
} from '@tanstack/react-query'

import {
  customersApi,
  productsApi,
  suppliersApi,
  warehousesApi,
} from '@/lib/api/resources/master-data'
import { queryKeys } from '@/lib/queries/keys'
import type {
  Customer,
  ImportSummary,
  PartyWritePayload,
  Product,
  ProductWritePayload,
  Supplier,
  Warehouse,
} from '@/types/api'

interface MasterDataListQuery {
  keyword?: string
  limit?: number
}

function buildListQuery(input: { keyword: string; limit: number | undefined }): MasterDataListQuery {
  const next: MasterDataListQuery = {}
  if (input.keyword) next.keyword = input.keyword
  if (input.limit !== undefined) next.limit = input.limit
  return next
}

type ListQueryOptions<T> = Omit<UseQueryOptions<T[], Error, T[], readonly unknown[]>, 'queryKey' | 'queryFn'>

type DetailQueryOptions<T> = Omit<UseQueryOptions<T, Error, T, readonly unknown[]>, 'queryKey' | 'queryFn'>

const NORMAL_STALE = 30_000

/* ----------------------------- products ----------------------------- */

export function useProductsQuery(query: MasterDataListQuery = {}, options?: ListQueryOptions<Product>) {
  const keyword = query.keyword?.trim() ?? ''
  return useQuery<Product[], Error, Product[], readonly unknown[]>({
    queryKey: queryKeys.products.list(keyword),
    queryFn: ({ signal }) => productsApi.list(buildListQuery({ keyword, limit: query.limit }), signal),
    staleTime: NORMAL_STALE,
    ...options,
  })
}

export function useProductQuery(id: string | undefined, options?: DetailQueryOptions<Product>) {
  return useQuery<Product, Error, Product, readonly unknown[]>({
    queryKey: queryKeys.products.detail(id ?? ''),
    queryFn: ({ signal }) => productsApi.get(id as string, signal),
    enabled: Boolean(id),
    staleTime: NORMAL_STALE,
    ...options,
  })
}

export function useProductSaveMutation() {
  const qc = useQueryClient()
  return useMutation<Product, Error, { id?: string; payload: ProductWritePayload }>({
    mutationFn: ({ id, payload }) =>
      id ? productsApi.update(id, payload) : productsApi.create(payload),
    onSuccess: (product) => {
      qc.invalidateQueries({ queryKey: queryKeys.products.all })
      qc.invalidateQueries({ queryKey: queryKeys.inventory.all })
      qc.setQueryData(queryKeys.products.detail(product.id), product)
    },
  })
}

export function useProductImportMutation() {
  const qc = useQueryClient()
  return useMutation<ImportSummary, Error, File>({
    mutationFn: (file) => productsApi.import(file),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.products.all })
      qc.invalidateQueries({ queryKey: queryKeys.inventory.all })
    },
  })
}

/* ----------------------------- suppliers ----------------------------- */

export function useSuppliersQuery(query: MasterDataListQuery = {}, options?: ListQueryOptions<Supplier>) {
  const keyword = query.keyword?.trim() ?? ''
  return useQuery<Supplier[], Error, Supplier[], readonly unknown[]>({
    queryKey: queryKeys.suppliers.list(keyword),
    queryFn: ({ signal }) => suppliersApi.list(buildListQuery({ keyword, limit: query.limit }), signal),
    staleTime: NORMAL_STALE,
    ...options,
  })
}

export function useSupplierSaveMutation() {
  const qc = useQueryClient()
  return useMutation<Supplier, Error, { id?: string; payload: PartyWritePayload }>({
    mutationFn: ({ id, payload }) =>
      id ? suppliersApi.update(id, payload) : suppliersApi.create(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.all })
    },
  })
}

export function useSupplierImportMutation() {
  const qc = useQueryClient()
  return useMutation<ImportSummary, Error, File>({
    mutationFn: (file) => suppliersApi.import(file),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.all })
    },
  })
}

/* ----------------------------- customers ----------------------------- */

export function useCustomersQuery(query: MasterDataListQuery = {}, options?: ListQueryOptions<Customer>) {
  const keyword = query.keyword?.trim() ?? ''
  return useQuery<Customer[], Error, Customer[], readonly unknown[]>({
    queryKey: queryKeys.customers.list(keyword),
    queryFn: ({ signal }) => customersApi.list(buildListQuery({ keyword, limit: query.limit }), signal),
    staleTime: NORMAL_STALE,
    ...options,
  })
}

export function useCustomerSaveMutation() {
  const qc = useQueryClient()
  return useMutation<Customer, Error, { id?: string; payload: PartyWritePayload }>({
    mutationFn: ({ id, payload }) =>
      id ? customersApi.update(id, payload) : customersApi.create(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.customers.all })
    },
  })
}

export function useCustomerImportMutation() {
  const qc = useQueryClient()
  return useMutation<ImportSummary, Error, File>({
    mutationFn: (file) => customersApi.import(file),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.customers.all })
    },
  })
}

/* ---------------------------- warehouses ----------------------------- */

export function useWarehousesQuery(options?: ListQueryOptions<Warehouse>) {
  return useQuery<Warehouse[], Error, Warehouse[], readonly unknown[]>({
    queryKey: queryKeys.warehouses.all,
    queryFn: ({ signal }) => warehousesApi.list(undefined, signal),
    staleTime: 5 * 60_000,
    ...options,
  })
}
