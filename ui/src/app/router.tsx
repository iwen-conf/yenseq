import { lazy } from 'react'
import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  type ErrorComponentProps,
} from '@tanstack/react-router'

import { RouteErrorPage } from '@/app/pages/route-error'
import { RequireAuth, RequireRole } from '@/features/auth'
import { PORTAL_GATING, resolveLandingRoute } from '@/lib/rbac/portal-gating'
import { useAuthStore } from '@/lib/stores/auth-store'
import { Navigate } from '@/lib/router'
import { AppShell, AuthShell } from '@/shell/layouts'

const LoginPage = lazy(() => import('@/features/auth/pages/login-page'))
const RegisterPage = lazy(() => import('@/features/auth/pages/register-page'))
const OIDCCallbackPage = lazy(() => import('@/features/auth/pages/oidc-callback-page'))
const LazycatFileOpenPage = lazy(() => import('@/app/pages/lazycat-file-open-page'))

const DashboardPage = lazy(() => import('@/features/dashboard/pages/dashboard-page'))
const NotFoundPage = lazy(() => import('@/app/pages/not-found'))

const ChatPage = lazy(() => import('@/features/chat/pages/chat-page'))
const AIQueryPage = lazy(() => import('@/features/ai-query/pages/ai-query-page').then(m => ({ default: m.AIQueryPage })))

// -- Supply Chain --
const InboxPage = lazy(() => import('@/features/workflow/inbox/pages/inbox-page').then(m => ({ default: m.InboxPage })))
const WorkflowTracePage = lazy(() => import('@/features/workflow/pages/workflow-trace-page').then(m => ({ default: m.WorkflowTracePage })))
const OrderRequestsPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-requests-page').then(m => ({ default: m.OrderRequestsPage })))
const OrderRequestDraftPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-request-draft-page').then(m => ({ default: m.OrderRequestDraftPage })))
const OrderRequestDetailPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-request-detail-page').then(m => ({ default: m.OrderRequestDetailPage })))

const StoreTransfersPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfers-page').then(m => ({ default: m.StoreTransfersPage })))
const StoreTransferDraftPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfer-draft-page').then(m => ({ default: m.StoreTransferDraftPage })))
const StoreTransferDetailPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfer-detail-page').then(m => ({ default: m.StoreTransferDetailPage })))

const StockDamagesPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damages-page').then(m => ({ default: m.StockDamagesPage })))
const StockDamageDraftPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damage-draft-page').then(m => ({ default: m.StockDamageDraftPage })))
const StockDamageDetailPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damage-detail-page').then(m => ({ default: m.StockDamageDetailPage })))
const AdHocPurchasesPage = lazy(() => import('@/features/supply-chain/ad-hoc-purchases/pages/ad-hoc-purchases-page').then(m => ({ default: m.AdHocPurchasesPage })))
const AdHocPurchaseDraftPage = lazy(() => import('@/features/supply-chain/ad-hoc-purchases/pages/ad-hoc-purchase-draft-page').then(m => ({ default: m.AdHocPurchaseDraftPage })))
const AdHocPurchaseDetailPage = lazy(() => import('@/features/supply-chain/ad-hoc-purchases/pages/ad-hoc-purchase-detail-page').then(m => ({ default: m.AdHocPurchaseDetailPage })))

// -- Assets --
const AssetRegistryPage = lazy(() => import('@/features/assets/registry/pages/registry-page').then(m => ({ default: m.AssetRegistryPage })))
const AssetRegistryDetailPage = lazy(() => import('@/features/assets/registry/pages/registry-detail-page').then(m => ({ default: m.AssetRegistryDetailPage })))
const AssetRegistryDraftPage = lazy(() => import('@/features/assets/registry/pages/registry-draft-page').then(m => ({ default: m.AssetRegistryDraftPage })))

const AssetClaimsPage = lazy(() => import('@/features/assets/claims/pages/claims-page').then(m => ({ default: m.AssetClaimsPage })))
const AssetClaimDraftPage = lazy(() => import('@/features/assets/claims/pages/claim-draft-page').then(m => ({ default: m.AssetClaimDraftPage })))
const AssetClaimDetailPage = lazy(() => import('@/features/assets/claims/pages/claim-detail-page').then(m => ({ default: m.AssetClaimDetailPage })))

const AssetRepairsPage = lazy(() => import('@/features/assets/repairs/pages/repairs-page').then(m => ({ default: m.AssetRepairsPage })))
const AssetRepairDraftPage = lazy(() => import('@/features/assets/repairs/pages/repair-draft-page').then(m => ({ default: m.AssetRepairDraftPage })))
const AssetRepairDetailPage = lazy(() => import('@/features/assets/repairs/pages/repair-detail-page').then(m => ({ default: m.AssetRepairDetailPage })))

const AssetScrapsPage = lazy(() => import('@/features/assets/scraps/pages/scraps-page').then(m => ({ default: m.AssetScrapsPage })))
const AssetScrapDraftPage = lazy(() => import('@/features/assets/scraps/pages/scrap-draft-page').then(m => ({ default: m.AssetScrapDraftPage })))
const AssetScrapDetailPage = lazy(() => import('@/features/assets/scraps/pages/scrap-detail-page').then(m => ({ default: m.AssetScrapDetailPage })))

const AssetCategoriesPage = lazy(() => import('@/features/assets/categories/pages/categories-page').then(m => ({ default: m.AssetCategoriesPage })))

const InventoryPage = lazy(() => import('@/features/inventory/pages/inventory-page'))
const InventoryMovementsPage = lazy(() => import('@/features/inventory/pages/inventory-movements-page'))

const ProductsPage = lazy(() => import('@/features/master-data/products'))
const SuppliersPage = lazy(() => import('@/features/master-data/suppliers'))
const CustomersPage = lazy(() => import('@/features/master-data/customers'))
const WarehousesPage = lazy(() => import('@/features/master-data/warehouses'))
const StoresPage = lazy(() => import('@/features/master-data/stores'))

const PurchaseInboundPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.PurchaseInboundPage })))
const PurchaseInboundDetailPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.PurchaseInboundDetailPage })))
const PurchaseReturnPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.PurchaseReturnPage })))
const SalesOutboundPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.SalesOutboundPage })))
const SalesReturnPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.SalesReturnPage })))
const StockCountPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.StockCountPage })))
const StockAdjustPage = lazy(() => import('@/features/documents/pages/document-list-page').then(m => ({ default: m.StockAdjustPage })))

const ReceivablesPage = lazy(() => import('@/features/settlement/pages/ledger-list-page').then(m => ({ default: m.ReceivablesPage })))
const PayablesPage = lazy(() => import('@/features/settlement/pages/ledger-list-page').then(m => ({ default: m.PayablesPage })))
const CustomerReconPage = lazy(() => import('@/features/settlement/pages/reconciliation-page').then(m => ({ default: m.CustomerReconciliationPage })))
const SupplierReconPage = lazy(() => import('@/features/settlement/pages/reconciliation-page').then(m => ({ default: m.SupplierReconciliationPage })))

const UserAdminPage = lazy(() => import('@/features/admin/pages/user-admin-page').then(m => ({ default: m.UserAdminPage })))
const AdminConsolePage = lazy(() => import('@/features/admin/pages/admin-console-page').then(m => ({ default: m.AdminConsolePage })))
const AuditLogPage = lazy(() => import('@/features/admin/pages/audit-log-page').then(m => ({ default: m.AuditLogPage })))
const SettingsPage = lazy(() => import('@/features/settings/pages/settings-page').then(m => ({ default: m.SettingsPage })))

function RoleLandingRedirect() {
  const role = useAuthStore((s) => s.me?.role)
  return <Navigate to={resolveLandingRoute(role)} replace />
}

function ProtectedShell() {
  return (
    <RequireAuth>
      <AppShell />
    </RequireAuth>
  )
}

function AppRouteError(props: ErrorComponentProps) {
  return <RouteErrorPage error={props.error} />
}

const rootRoute = createRootRoute({
  component: Outlet,
  errorComponent: AppRouteError,
})

const authShellRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'auth-shell',
  component: AuthShell,
  errorComponent: AppRouteError,
})

const protectedRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'protected-shell',
  component: ProtectedShell,
  errorComponent: AppRouteError,
})

const loginRoute = createRoute({ getParentRoute: () => authShellRoute, path: '/login', component: LoginPage })
const registerRoute = createRoute({ getParentRoute: () => authShellRoute, path: '/register', component: RegisterPage })
const oidcCallbackRoute = createRoute({ getParentRoute: () => authShellRoute, path: '/auth/oidc/callback', component: OIDCCallbackPage })
const authCallbackRoute = createRoute({ getParentRoute: () => authShellRoute, path: '/auth/callback', component: OIDCCallbackPage })

const homeRoute = createRoute({ getParentRoute: () => protectedRoute, path: '/', component: RoleLandingRedirect })
const lazycatFileOpenRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'open', component: LazycatFileOpenPage })
const dashboardRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'dashboard', component: DashboardPage })
const chatRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'chat', component: ChatPage })
const aiQueryRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'ai-query', component: AIQueryPage })

const workflowRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'workflow', component: Outlet })
const workflowIndexRoute = createRoute({ getParentRoute: () => workflowRoute, path: '/', component: () => <Navigate to="/workflow/inbox" replace /> })
const workflowInboxRoute = createRoute({ getParentRoute: () => workflowRoute, path: 'inbox', component: InboxPage })
const workflowTraceRoute = createRoute({ getParentRoute: () => workflowRoute, path: 'instances/$bizType/$bizId', component: WorkflowTracePage })

const supplyChainRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'supply-chain', component: Outlet })
const orderRequestsRoute = createRoute({
  getParentRoute: () => supplyChainRoute,
  path: 'order-requests',
  component: () => <RequireRole roles={PORTAL_GATING.store_order_requests}><Outlet /></RequireRole>,
})
const orderRequestsIndexRoute = createRoute({ getParentRoute: () => orderRequestsRoute, path: '/', component: OrderRequestsPage })
const orderRequestNewRoute = createRoute({ getParentRoute: () => orderRequestsRoute, path: 'new', component: OrderRequestDraftPage })
const orderRequestDetailRoute = createRoute({ getParentRoute: () => orderRequestsRoute, path: '$id', component: OrderRequestDetailPage })

const storeTransfersRoute = createRoute({
  getParentRoute: () => supplyChainRoute,
  path: 'store-transfers',
  component: () => <RequireRole roles={PORTAL_GATING.store_transfers}><Outlet /></RequireRole>,
})
const storeTransfersIndexRoute = createRoute({ getParentRoute: () => storeTransfersRoute, path: '/', component: StoreTransfersPage })
const storeTransferNewRoute = createRoute({ getParentRoute: () => storeTransfersRoute, path: 'new', component: StoreTransferDraftPage })
const storeTransferDetailRoute = createRoute({ getParentRoute: () => storeTransfersRoute, path: '$id', component: StoreTransferDetailPage })

const stockDamagesRoute = createRoute({
  getParentRoute: () => supplyChainRoute,
  path: 'stock-damages',
  component: () => <RequireRole roles={PORTAL_GATING.store_damages}><Outlet /></RequireRole>,
})
const stockDamagesIndexRoute = createRoute({ getParentRoute: () => stockDamagesRoute, path: '/', component: StockDamagesPage })
const stockDamageNewRoute = createRoute({ getParentRoute: () => stockDamagesRoute, path: 'new', component: StockDamageDraftPage })
const stockDamageDetailRoute = createRoute({ getParentRoute: () => stockDamagesRoute, path: '$id', component: StockDamageDetailPage })

const adHocPurchasesRoute = createRoute({
  getParentRoute: () => supplyChainRoute,
  path: 'ad-hoc-purchases',
  component: () => (
    <RequireRole roles={['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner']}>
      <Outlet />
    </RequireRole>
  ),
})
const adHocPurchasesIndexRoute = createRoute({ getParentRoute: () => adHocPurchasesRoute, path: '/', component: AdHocPurchasesPage })
const adHocPurchaseNewRoute = createRoute({ getParentRoute: () => adHocPurchasesRoute, path: 'new', component: AdHocPurchaseDraftPage })
const adHocPurchaseDetailRoute = createRoute({ getParentRoute: () => adHocPurchasesRoute, path: '$id', component: AdHocPurchaseDetailPage })

const assetsRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'assets', component: Outlet })
const assetsIndexRoute = createRoute({ getParentRoute: () => assetsRoute, path: '/', component: () => <Navigate to="/assets/registry" replace /> })
const assetRegistryRoute = createRoute({ getParentRoute: () => assetsRoute, path: 'registry', component: Outlet })
const assetRegistryIndexRoute = createRoute({ getParentRoute: () => assetRegistryRoute, path: '/', component: AssetRegistryPage })
const assetRegistryNewRoute = createRoute({ getParentRoute: () => assetRegistryRoute, path: 'new', component: AssetRegistryDraftPage })
const assetRegistryDetailRoute = createRoute({ getParentRoute: () => assetRegistryRoute, path: '$id', component: AssetRegistryDetailPage })

const assetClaimsRoute = createRoute({ getParentRoute: () => assetsRoute, path: 'claims', component: Outlet })
const assetClaimsIndexRoute = createRoute({ getParentRoute: () => assetClaimsRoute, path: '/', component: AssetClaimsPage })
const assetClaimNewRoute = createRoute({ getParentRoute: () => assetClaimsRoute, path: 'new', component: AssetClaimDraftPage })
const assetClaimDetailRoute = createRoute({ getParentRoute: () => assetClaimsRoute, path: '$id', component: AssetClaimDetailPage })

const assetRepairsRoute = createRoute({ getParentRoute: () => assetsRoute, path: 'repairs', component: Outlet })
const assetRepairsIndexRoute = createRoute({ getParentRoute: () => assetRepairsRoute, path: '/', component: AssetRepairsPage })
const assetRepairNewRoute = createRoute({ getParentRoute: () => assetRepairsRoute, path: 'new', component: AssetRepairDraftPage })
const assetRepairDetailRoute = createRoute({ getParentRoute: () => assetRepairsRoute, path: '$id', component: AssetRepairDetailPage })

const assetScrapsRoute = createRoute({ getParentRoute: () => assetsRoute, path: 'scraps', component: Outlet })
const assetScrapsIndexRoute = createRoute({ getParentRoute: () => assetScrapsRoute, path: '/', component: AssetScrapsPage })
const assetScrapNewRoute = createRoute({ getParentRoute: () => assetScrapsRoute, path: 'new', component: AssetScrapDraftPage })
const assetScrapDetailRoute = createRoute({ getParentRoute: () => assetScrapsRoute, path: '$id', component: AssetScrapDetailPage })
const assetCategoriesRoute = createRoute({ getParentRoute: () => assetsRoute, path: 'categories', component: AssetCategoriesPage })

const documentsRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'documents', component: Outlet })
const documentsIndexRoute = createRoute({ getParentRoute: () => documentsRoute, path: '/', component: () => <Navigate to="/documents/purchase-inbounds" replace /> })
const purchaseInboundsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'purchase-inbounds', component: PurchaseInboundPage })
const purchaseInboundDetailRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'purchase-inbounds/$id', component: PurchaseInboundDetailPage })
const purchaseReturnsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'purchase-returns', component: PurchaseReturnPage })
const salesOutboundsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'sales-outbounds', component: SalesOutboundPage })
const salesReturnsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'sales-returns', component: SalesReturnPage })
const stockCountsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'stock-counts', component: StockCountPage })
const stockAdjustsRoute = createRoute({ getParentRoute: () => documentsRoute, path: 'stock-adjusts', component: StockAdjustPage })

const inventoryRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'inventory', component: Outlet })
const inventoryIndexRoute = createRoute({ getParentRoute: () => inventoryRoute, path: '/', component: InventoryPage })
const inventoryMovementsRoute = createRoute({ getParentRoute: () => inventoryRoute, path: 'movements', component: InventoryMovementsPage })

const masterDataRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'master-data', component: Outlet })
const masterDataIndexRoute = createRoute({ getParentRoute: () => masterDataRoute, path: '/', component: () => <Navigate to="/master-data/products" replace /> })
const productsRoute = createRoute({ getParentRoute: () => masterDataRoute, path: 'products', component: ProductsPage })
const suppliersRoute = createRoute({ getParentRoute: () => masterDataRoute, path: 'suppliers', component: SuppliersPage })
const customersRoute = createRoute({ getParentRoute: () => masterDataRoute, path: 'customers', component: CustomersPage })
const warehousesRoute = createRoute({ getParentRoute: () => masterDataRoute, path: 'warehouses', component: WarehousesPage })
const storesRoute = createRoute({ getParentRoute: () => masterDataRoute, path: 'stores', component: StoresPage })

const settlementRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'settlement', component: Outlet })
const settlementIndexRoute = createRoute({ getParentRoute: () => settlementRoute, path: '/', component: () => <Navigate to="/settlement/receivables" replace /> })
const receivablesRoute = createRoute({ getParentRoute: () => settlementRoute, path: 'receivables', component: ReceivablesPage })
const payablesRoute = createRoute({ getParentRoute: () => settlementRoute, path: 'payables', component: PayablesPage })
const reconciliationsRoute = createRoute({ getParentRoute: () => settlementRoute, path: 'reconciliations', component: Outlet })
const customerReconRoute = createRoute({ getParentRoute: () => reconciliationsRoute, path: 'customers', component: CustomerReconPage })
const supplierReconRoute = createRoute({ getParentRoute: () => reconciliationsRoute, path: 'suppliers', component: SupplierReconPage })

const adminRoute = createRoute({
  getParentRoute: () => protectedRoute,
  path: 'admin',
  component: () => <RequireRole roles={['owner', 'admin', 'auditor']}><Outlet /></RequireRole>,
})
const adminIndexRoute = createRoute({ getParentRoute: () => adminRoute, path: '/', component: () => <Navigate to="/admin/users" replace /> })
const adminUsersRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'users',
  component: () => <RequireRole roles={['owner', 'admin']}><UserAdminPage /></RequireRole>,
})
const adminConsoleRoute = createRoute({
  getParentRoute: () => adminRoute,
  path: 'console',
  component: () => <RequireRole roles={['owner', 'admin']}><AdminConsolePage /></RequireRole>,
})
const adminAuditLogsRoute = createRoute({ getParentRoute: () => adminRoute, path: 'audit-logs', component: AuditLogPage })
const settingsRoute = createRoute({ getParentRoute: () => protectedRoute, path: 'settings', component: SettingsPage })
const notFoundRoute = createRoute({ getParentRoute: () => protectedRoute, path: '$', component: NotFoundPage })

const devSandboxRoute = import.meta.env.DEV
  ? createRoute({
      getParentRoute: () => rootRoute,
      path: '/dev/sandbox',
      component: lazy(() => import('@/app/pages/dev-sandbox')),
    })
  : null

const routeTree = rootRoute.addChildren([
  authShellRoute.addChildren([
    loginRoute,
    registerRoute,
    oidcCallbackRoute,
    authCallbackRoute,
  ]),
  protectedRoute.addChildren([
    homeRoute,
    lazycatFileOpenRoute,
    dashboardRoute,
    chatRoute,
    aiQueryRoute,
    workflowRoute.addChildren([
      workflowIndexRoute,
      workflowInboxRoute,
      workflowTraceRoute,
    ]),
    supplyChainRoute.addChildren([
      orderRequestsRoute.addChildren([
        orderRequestsIndexRoute,
        orderRequestNewRoute,
        orderRequestDetailRoute,
      ]),
      storeTransfersRoute.addChildren([
        storeTransfersIndexRoute,
        storeTransferNewRoute,
        storeTransferDetailRoute,
      ]),
      stockDamagesRoute.addChildren([
        stockDamagesIndexRoute,
        stockDamageNewRoute,
        stockDamageDetailRoute,
      ]),
      adHocPurchasesRoute.addChildren([
        adHocPurchasesIndexRoute,
        adHocPurchaseNewRoute,
        adHocPurchaseDetailRoute,
      ]),
    ]),
    assetsRoute.addChildren([
      assetsIndexRoute,
      assetRegistryRoute.addChildren([
        assetRegistryIndexRoute,
        assetRegistryNewRoute,
        assetRegistryDetailRoute,
      ]),
      assetClaimsRoute.addChildren([
        assetClaimsIndexRoute,
        assetClaimNewRoute,
        assetClaimDetailRoute,
      ]),
      assetRepairsRoute.addChildren([
        assetRepairsIndexRoute,
        assetRepairNewRoute,
        assetRepairDetailRoute,
      ]),
      assetScrapsRoute.addChildren([
        assetScrapsIndexRoute,
        assetScrapNewRoute,
        assetScrapDetailRoute,
      ]),
      assetCategoriesRoute,
    ]),
    documentsRoute.addChildren([
      documentsIndexRoute,
      purchaseInboundsRoute,
      purchaseInboundDetailRoute,
      purchaseReturnsRoute,
      salesOutboundsRoute,
      salesReturnsRoute,
      stockCountsRoute,
      stockAdjustsRoute,
    ]),
    inventoryRoute.addChildren([
      inventoryIndexRoute,
      inventoryMovementsRoute,
    ]),
    masterDataRoute.addChildren([
      masterDataIndexRoute,
      productsRoute,
      suppliersRoute,
      customersRoute,
      warehousesRoute,
      storesRoute,
    ]),
    settlementRoute.addChildren([
      settlementIndexRoute,
      receivablesRoute,
      payablesRoute,
      reconciliationsRoute.addChildren([
        customerReconRoute,
        supplierReconRoute,
      ]),
    ]),
    adminRoute.addChildren([
      adminIndexRoute,
      adminUsersRoute,
      adminConsoleRoute,
      adminAuditLogsRoute,
    ]),
    settingsRoute,
    notFoundRoute,
  ]),
  ...(devSandboxRoute ? [devSandboxRoute] : []),
])

export const router = createRouter({ routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
