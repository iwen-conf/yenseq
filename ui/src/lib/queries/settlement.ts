import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  settlementApi,
  type SettlementLedgerQuery,
  type SettlementReconciliationQuery,
  type SettlementRegisterTxPayload,
} from '@/lib/api/resources/settlement'

export function useReceivablesQuery(query?: SettlementLedgerQuery, enabled = true) {
  return useQuery({
    queryKey: ['settlement', 'receivables', query],
    queryFn: ({ signal }) => settlementApi.listReceivables(query, signal),
    enabled,
  })
}

export function usePayablesQuery(query?: SettlementLedgerQuery, enabled = true) {
  return useQuery({
    queryKey: ['settlement', 'payables', query],
    queryFn: ({ signal }) => settlementApi.listPayables(query, signal),
    enabled,
  })
}

export function useSettlementTransactionsQuery(ledgerId: string | null) {
  return useQuery({
    queryKey: ['settlement', 'transactions', ledgerId],
    queryFn: ({ signal }) => (ledgerId ? settlementApi.listTransactions(ledgerId, signal) : Promise.resolve([])),
    enabled: !!ledgerId,
  })
}

export function useRegisterSettlementTxMutation(mode: 'receivable' | 'payable') {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ ledgerId, payload }: { ledgerId: string; payload: SettlementRegisterTxPayload }) =>
      mode === 'receivable'
        ? settlementApi.registerReceipt(ledgerId, payload)
        : settlementApi.registerPayment(ledgerId, payload),
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: ['settlement', mode === 'receivable' ? 'receivables' : 'payables'] })
      void queryClient.invalidateQueries({ queryKey: ['settlement', 'transactions', variables.ledgerId] })
      void queryClient.invalidateQueries({ queryKey: ['settlement', 'reconciliation'] })
    },
  })
}

export function useCustomerReconciliationQuery(query?: SettlementReconciliationQuery, enabled = true) {
  return useQuery({
    queryKey: ['settlement', 'reconciliation', 'customers', query],
    queryFn: ({ signal }) => settlementApi.listCustomerReconciliation(query, signal),
    enabled,
  })
}

export function useSupplierReconciliationQuery(query?: SettlementReconciliationQuery, enabled = true) {
  return useQuery({
    queryKey: ['settlement', 'reconciliation', 'suppliers', query],
    queryFn: ({ signal }) => settlementApi.listSupplierReconciliation(query, signal),
    enabled,
  })
}
