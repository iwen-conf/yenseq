import { useMutation, useQuery, useQueryClient, type UseQueryOptions } from '@tanstack/react-query'

import {
  documentsApi,
  type DocumentAction,
  type DocumentKind,
  type DocumentListQuery,
} from '@/lib/api/resources/documents'
import type { BusinessDocument, BusinessDocumentCreatePayload } from '@/types/api'

export const documentQueryKeys = {
  all: ['documents'] as const,
  lists: () => ['documents', 'list'] as const,
  list: (kind: DocumentKind, query: DocumentListQuery = {}) =>
    ['documents', 'list', kind, query.status ?? '', query.limit ?? 100] as const,
  detail: (kind: DocumentKind, id: string) => ['documents', 'detail', kind, id] as const,
}

export function useDocumentsQuery(
  kind: DocumentKind,
  query?: DocumentListQuery,
  options?: Omit<UseQueryOptions<BusinessDocument[], Error, BusinessDocument[], readonly unknown[]>, 'queryKey' | 'queryFn'>,
) {
  return useQuery({
    queryKey: documentQueryKeys.list(kind, query),
    queryFn: ({ signal }) => documentsApi.list(kind, query, signal),
    ...options,
  })
}

export function useDocumentQuery(kind: DocumentKind, id: string | null) {
  return useQuery({
    queryKey: documentQueryKeys.detail(kind, id ?? ''),
    queryFn: ({ signal }) =>
      id ? documentsApi.get(kind, id, signal) : Promise.reject(new Error('missing document id')),
    enabled: Boolean(id),
  })
}

export function useCreateDocumentMutation(kind: DocumentKind) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: BusinessDocumentCreatePayload) => documentsApi.create(kind, payload),
    onSuccess: (document) => {
      queryClient.invalidateQueries({ queryKey: documentQueryKeys.all })
      queryClient.setQueryData(
        documentQueryKeys.detail(kind, (document as BusinessDocument).id),
        document,
      )
    },
  })
}

export function useDocumentActionMutation(kind: DocumentKind, action: DocumentAction) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => documentsApi.action(kind, id, action),
    onSuccess: (document) => {
      queryClient.invalidateQueries({ queryKey: documentQueryKeys.all })
      queryClient.setQueryData(
        documentQueryKeys.detail(kind, (document as BusinessDocument).id),
        document,
      )
    },
  })
}
