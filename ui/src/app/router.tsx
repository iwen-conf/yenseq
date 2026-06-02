import { lazy } from 'react'
import { Navigate, Outlet, createBrowserRouter } from 'react-router'
import { AppShell, AuthShell } from '@/shell/layouts'
import { RequireAuth, RequireRole } from '@/features/auth'
import { useAuthStore } from '@/lib/stores/auth-store'
import { resolveLandingRoute, PORTAL_GATING } from '@/lib/rbac/portal-gating'

const LoginPage = lazy(() => import('@/features/auth/pages/login-page'))
const RegisterPage = lazy(() => import('@/features/auth/pages/register-page'))
const OIDCCallbackPage = lazy(() => import('@/features/auth/pages/oidc-callback-page'))

const DashboardPage = lazy(() => import('@/features/dashboard/pages/dashboard-page'))
const NotFoundPage = lazy(() => import('@/app/pages/not-found'))
const ModulePlaceholder = lazy(() => import('@/app/pages/module-placeholder'))

function placeholderFactory(title: string, description: string, milestone: string) {
  return function PlaceholderRoute() {
    return <ModulePlaceholder title={title} description={description} milestone={milestone} />
  }
}

function RoleLandingRedirect() {
  const role = useAuthStore((s) => s.me?.role)
  return <Navigate to={resolveLandingRoute(role)} replace />
}

const ChatPage = placeholderFactory(
  '快速录单',
  '对话式录单会在 M3 阶段上线。',
  'M3',
)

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
const PurchaseInboundPage = placeholderFactory('采购入库', '采购入库单；M2 阶段上线。', 'M2')
const PurchaseReturnPage = placeholderFactory('采购退货', '采购退货单；M2 阶段上线。', 'M2')
const SalesOutboundPage = placeholderFactory('销售出库', '销售出库单；M2 阶段上线。', 'M2')
const SalesReturnPage = placeholderFactory('销售退货', '销售退货单；M2 阶段上线。', 'M2')
const StockCountPage = placeholderFactory('盘点单', '盘点单；M2 阶段上线。', 'M2')
const StockAdjustPage = placeholderFactory('调整单', '调整单；M2 阶段上线。', 'M2')
const ReceivablesPage = placeholderFactory('应收', '应收与收款；M4 阶段上线。', 'M4')
const PayablesPage = placeholderFactory('应付', '应付与付款；M4 阶段上线。', 'M4')
const CustomerReconPage = placeholderFactory('客户对账', '客户对账汇总；M4 阶段上线。', 'M4')
const SupplierReconPage = placeholderFactory(
  '供应商对账',
  '供应商对账汇总；M4 阶段上线。',
  'M4',
)
const UserAdminPage = placeholderFactory('成员与角色', '成员管理；M4 阶段上线。', 'M4')
const AdminConsolePage = placeholderFactory(
  '权限与参数',
  'RBAC 矩阵与告警阈值；M4 阶段上线。',
  'M4',
)
const AuditLogPage = placeholderFactory('审计日志', '审计与导出；M4 阶段上线。', 'M4')
const SettingsPage = placeholderFactory('偏好设置', '主题、语言、动效；M5 阶段上线。', 'M5')
const devRoutes = import.meta.env.DEV 
  ? (() => {
      const Sandbox = lazy(() => import('@/app/pages/dev-sandbox'))
      return [{ path: '/dev/sandbox', element: <Sandbox /> }]
    })()
  : []

export const router = createBrowserRouter([
  ...devRoutes,
  {
    element: <AuthShell />,
    children: [
      { path: '/login', element: <LoginPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/auth/oidc/callback', element: <OIDCCallbackPage /> },
      { path: '/auth/callback', element: <OIDCCallbackPage /> },
    ],
  },
  {
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <RoleLandingRedirect /> },
      { path: 'dashboard', element: <DashboardPage /> },
      { path: 'chat', element: <ChatPage /> },
      { path: 'ai-query', element: <AIQueryPage /> },
      {
        path: 'workflow',
        children: [
          { index: true, element: <Navigate to="inbox" replace /> },
          { path: 'inbox', element: <InboxPage /> },
          { path: 'instances/:bizType/:bizId', element: <WorkflowTracePage /> },
        ]
      },
      {
        path: 'supply-chain',
        children: [
          {
            path: 'order-requests',
            element: <RequireRole roles={PORTAL_GATING.store_order_requests}><Outlet /></RequireRole>,
            children: [
              { index: true, element: <OrderRequestsPage /> },
              { path: 'new', element: <OrderRequestDraftPage /> },
              { path: ':id', element: <OrderRequestDetailPage /> }
            ]
          },
          {
            path: 'store-transfers',
            element: <RequireRole roles={PORTAL_GATING.store_transfers}><Outlet /></RequireRole>,
            children: [
              { index: true, element: <StoreTransfersPage /> },
              { path: 'new', element: <StoreTransferDraftPage /> },
              { path: ':id', element: <StoreTransferDetailPage /> }
            ]
          },
          {
            path: 'stock-damages',
            element: <RequireRole roles={PORTAL_GATING.store_damages}><Outlet /></RequireRole>,
            children: [
              { index: true, element: <StockDamagesPage /> },
              { path: 'new', element: <StockDamageDraftPage /> },
              { path: ':id', element: <StockDamageDetailPage /> }
            ]
          },
          {
            path: 'ad-hoc-purchases',
            element: <RequireRole roles={['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner']}><Outlet /></RequireRole>,
            children: [
              { index: true, element: <AdHocPurchasesPage /> },
              { path: 'new', element: <AdHocPurchaseDraftPage /> },
              { path: ':id', element: <AdHocPurchaseDetailPage /> }
            ]
          }
        ]
      },
      {
        path: 'assets',
        children: [
          { index: true, element: <Navigate to="registry" replace /> },
          {
            path: 'registry',
            children: [
              { index: true, element: <AssetRegistryPage /> },
              { path: 'new', element: <AssetRegistryDraftPage /> },
              { path: ':id', element: <AssetRegistryDetailPage /> },
            ]
          },
          {
            path: 'claims',
            children: [
              { index: true, element: <AssetClaimsPage /> },
              { path: 'new', element: <AssetClaimDraftPage /> },
              { path: ':id', element: <AssetClaimDetailPage /> },
            ]
          },
          {
            path: 'repairs',
            children: [
              { index: true, element: <AssetRepairsPage /> },
              { path: 'new', element: <AssetRepairDraftPage /> },
              { path: ':id', element: <AssetRepairDetailPage /> },
            ]
          },
          {
            path: 'scraps',
            children: [
              { index: true, element: <AssetScrapsPage /> },
              { path: 'new', element: <AssetScrapDraftPage /> },
              { path: ':id', element: <AssetScrapDetailPage /> },
            ]
          },
          { path: 'categories', element: <AssetCategoriesPage /> },
        ]
      },
      {
        path: 'documents',
        children: [
          { index: true, element: <Navigate to="purchase-inbounds" replace /> },
          { path: 'purchase-inbounds', element: <PurchaseInboundPage /> },
          { path: 'purchase-returns', element: <PurchaseReturnPage /> },
          { path: 'sales-outbounds', element: <SalesOutboundPage /> },
          { path: 'sales-returns', element: <SalesReturnPage /> },
          { path: 'stock-counts', element: <StockCountPage /> },
          { path: 'stock-adjusts', element: <StockAdjustPage /> },
        ],
      },
      {
        path: 'inventory',
        children: [
          { index: true, element: <InventoryPage /> },
          { path: 'movements', element: <InventoryMovementsPage /> },
        ],
      },
      {
        path: 'master-data',
        children: [
          { index: true, element: <Navigate to="products" replace /> },
          { path: 'products', element: <ProductsPage /> },
          { path: 'suppliers', element: <SuppliersPage /> },
          { path: 'customers', element: <CustomersPage /> },
          { path: 'warehouses', element: <WarehousesPage /> },
        ],
      },
      {
        path: 'settlement',
        children: [
          { index: true, element: <Navigate to="receivables" replace /> },
          { path: 'receivables', element: <ReceivablesPage /> },
          { path: 'payables', element: <PayablesPage /> },
          { path: 'reconciliations/customers', element: <CustomerReconPage /> },
          { path: 'reconciliations/suppliers', element: <SupplierReconPage /> },
        ],
      },
      {
        path: 'admin',
        element: (
          <RequireRole roles={['owner', 'admin', 'auditor']}>
            <Outlet />
          </RequireRole>
        ),
        children: [
          { index: true, element: <Navigate to="users" replace /> },
          {
            path: 'users',
            element: (
              <RequireRole roles={['owner', 'admin']}>
                <UserAdminPage />
              </RequireRole>
            ),
          },
          {
            path: 'console',
            element: (
              <RequireRole roles={['owner', 'admin']}>
                <AdminConsolePage />
              </RequireRole>
            ),
          },
          { path: 'audit-logs', element: <AuditLogPage /> },
        ],
      },
      { path: 'settings', element: <SettingsPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])
