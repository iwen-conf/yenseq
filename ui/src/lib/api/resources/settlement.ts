import type { AxiosRequestConfig } from 'axios'

import { api } from '../client'
import { downloadWorkbook } from '../download'
import { unwrap, type Envelope } from '../envelope'
import type {
  ListEnvelope,
  SettlementCounterpartySummary,
  SettlementLedger,
  SettlementTransaction,
} from '@/types/api'

export interface SettlementLedgerQuery {
  status?: string
  counterparty_name?: string
  limit?: number
}

export interface SettlementReconciliationQuery {
  keyword?: string
  limit?: number
}

function config(params?: object, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  if (params) {
    const filtered = Object.fromEntries(
      Object.entries(params).filter(([, value]) => value !== undefined && value !== ''),
    )
    if (Object.keys(filtered).length > 0) cfg.params = filtered
  }
  return cfg
}

export const settlementApi = {
  listReceivables: async (query?: SettlementLedgerQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<SettlementLedger>>>(
      '/settlements/receivables',
      config(query, signal),
    )
    return unwrap(res.data).items
  },
  listPayables: async (query?: SettlementLedgerQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<SettlementLedger>>>(
      '/settlements/payables',
      config(query, signal),
    )
    return unwrap(res.data).items
  },
  listTransactions: async (ledgerId: string, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<SettlementTransaction>>>(
      '/settlements/transactions',
      config({ ledger_id: ledgerId, limit: 200 }, signal),
    )
    return unwrap(res.data).items
  },
  listCustomerReconciliation: async (
    query?: SettlementReconciliationQuery,
    signal?: AbortSignal,
  ) => {
    const res = await api.get<Envelope<ListEnvelope<SettlementCounterpartySummary>>>(
      '/settlements/reconciliations/customers',
      config(query, signal),
    )
    return unwrap(res.data).items
  },
  listSupplierReconciliation: async (
    query?: SettlementReconciliationQuery,
    signal?: AbortSignal,
  ) => {
    const res = await api.get<Envelope<ListEnvelope<SettlementCounterpartySummary>>>(
      '/settlements/reconciliations/suppliers',
      config(query, signal),
    )
    return unwrap(res.data).items
  },
  exportCustomerReconciliation: (query?: SettlementReconciliationQuery) =>
    downloadWorkbook(
      '/settlements/reconciliations/customers/export',
      query as Record<string, unknown> | undefined,
      'cloudpsi-customer-reconciliation.xlsx',
    ),
  exportSupplierReconciliation: (query?: SettlementReconciliationQuery) =>
    downloadWorkbook(
      '/settlements/reconciliations/suppliers/export',
      query as Record<string, unknown> | undefined,
      'cloudpsi-supplier-reconciliation.xlsx',
    ),
}
