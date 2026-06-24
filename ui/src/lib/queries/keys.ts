/** TanStack Query key 工厂：唯一入口，避免散落字符串。 */

export const queryKeys = {
  authOptions: ['auth', 'options'] as const,
  me: ['auth', 'me'] as const,
  adminConsole: ['admin-console'] as const,

  products: {
    all: ['products'] as const,
    list: (keyword = '') => ['products', 'list', keyword] as const,
    detail: (id: string) => ['products', 'detail', id] as const,
  },
  suppliers: {
    all: ['suppliers'] as const,
    list: (keyword = '') => ['suppliers', 'list', keyword] as const,
    products: (id = '') => ['suppliers', 'products', id] as const,
    quote: (id = '', productId = '') => ['suppliers', 'quote', id, productId] as const,
  },
  customers: {
    all: ['customers'] as const,
    list: (keyword = '') => ['customers', 'list', keyword] as const,
  },
  warehouses: { all: ['warehouses'] as const },
  stores: {
    all: ['stores'] as const,
    list: (keyword = '') => ['stores', 'list', keyword] as const,
    detail: (id: string) => ['stores', 'detail', id] as const,
  },

  inventory: {
    all: ['inventory'] as const,
    list: (keyword = '') => ['inventory', 'list', keyword] as const,
    movements: (filters: Record<string, unknown> = {}) =>
      ['inventory', 'movements', filters] as const,
  },

  purchaseInbound: {
    all: ['purchase-inbound'] as const,
    list: (status = '') => ['purchase-inbound', 'list', status] as const,
    detail: (id: string) => ['purchase-inbound', 'detail', id] as const,
  },
  purchaseReturn: {
    all: ['purchase-return'] as const,
    list: (status = '') => ['purchase-return', 'list', status] as const,
    detail: (id: string) => ['purchase-return', 'detail', id] as const,
  },
  salesOutbound: {
    all: ['sales-outbound'] as const,
    list: (status = '') => ['sales-outbound', 'list', status] as const,
    detail: (id: string) => ['sales-outbound', 'detail', id] as const,
  },
  salesReturn: {
    all: ['sales-return'] as const,
    list: (status = '') => ['sales-return', 'list', status] as const,
    detail: (id: string) => ['sales-return', 'detail', id] as const,
  },
  stockCount: {
    all: ['stock-count'] as const,
    list: (status = '') => ['stock-count', 'list', status] as const,
    detail: (id: string) => ['stock-count', 'detail', id] as const,
  },
  stockAdjust: {
    all: ['stock-adjust'] as const,
    list: (status = '') => ['stock-adjust', 'list', status] as const,
    detail: (id: string) => ['stock-adjust', 'detail', id] as const,
  },

  dashboard: {
    overview: ['dashboard', 'overview'] as const,
    trends: (days = 30) => ['dashboard', 'trends', days] as const,
    alerts: (limit = 20) => ['dashboard', 'alerts', limit] as const,
  },

  conversations: {
    root: ['conversation'] as const,
    session: (id: string) => ['conversation', 'session', id] as const,
  },

  settlement: {
    receivables: (status = '') => ['settlement', 'receivables', status] as const,
    payables: (status = '') => ['settlement', 'payables', status] as const,
    transactions: (ledgerId = '') => ['settlement', 'transactions', ledgerId] as const,
    reconciliation: (kind: 'customers' | 'suppliers', keyword = '') =>
      ['settlement', 'reconciliation', kind, keyword] as const,
  },

  auditLogs: (docType = '') => ['audit-logs', docType] as const,
  users: (keyword = '') => ['users', keyword] as const,
} as const
