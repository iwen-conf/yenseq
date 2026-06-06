import { useQuery } from '@tanstack/react-query'

import {
  settlementApi,
  type SettlementLedgerQuery,
  type SettlementReconciliationQuery,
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
