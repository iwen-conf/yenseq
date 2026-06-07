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
  SupplierProduct,
  SupplierProductWritePayload,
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

export function useSupplierProductsQuery(supplierId: string | undefined, options?: ListQueryOptions<SupplierProduct>) {
  return useQuery<SupplierProduct[], Error, SupplierProduct[], readonly unknown[]>({
    queryKey: queryKeys.suppliers.products(supplierId ?? ''),
    queryFn: ({ signal }) => suppliersApi.listProducts(supplierId as string, signal),
    enabled: Boolean(supplierId),
    staleTime: NORMAL_STALE,
    ...options,
  })
}

export function useSupplierProductSaveMutation() {
  const qc = useQueryClient()
  return useMutation<SupplierProduct, Error, { supplierId: string; payload: SupplierProductWritePayload }>({
    mutationFn: ({ supplierId, payload }) => suppliersApi.saveProduct(supplierId, payload),
    onSuccess: (item) => {
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.products(item.supplier_id) })
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.all })
      qc.invalidateQueries({ queryKey: queryKeys.products.all })
    },
  })
}

export function useSupplierProductDeleteMutation() {
  const qc = useQueryClient()
  return useMutation<{ deleted: boolean }, Error, { supplierId: string; relationId: string }>({
    mutationFn: ({ supplierId, relationId }) => suppliersApi.deleteProduct(supplierId, relationId),
    onSuccess: (_result, variables) => {
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.products(variables.supplierId) })
      qc.invalidateQueries({ queryKey: queryKeys.suppliers.all })
    },
  })
}

export function useSupplierProductQuoteQuery(
  supplierId: string | undefined,
  productId: string | undefined,
  options?: DetailQueryOptions<SupplierProduct>,
) {
  return useQuery<SupplierProduct, Error, SupplierProduct, readonly unknown[]>({
    queryKey: queryKeys.suppliers.quote(supplierId ?? '', productId ?? ''),
    queryFn: ({ signal }) => suppliersApi.quoteProduct(supplierId as string, productId as string, signal),
    enabled: Boolean(supplierId && productId),
    staleTime: NORMAL_STALE,
    retry: false,
    ...options,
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
