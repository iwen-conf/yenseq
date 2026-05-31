import { lazy } from 'react'
import { Navigate, Outlet, createBrowserRouter } from 'react-router'
import { AppShell, AuthShell } from '@/shell/layouts'
import { RequireAuth, RequireRole } from '@/features/auth'
import { useAuthStore } from '@/lib/stores/auth-store'
import { resolveLandingRoute, PORTAL_GATING } from '@/lib/rbac/portal-gating'

const LoginPage = lazy(() => import('@/features/auth/pages/login-page'))
const RegisterPage = lazy(() => import('@/features/auth/pages/register-page'))
const OIDCCallbackPage = lazy(() => import('@/features/auth/pages/oidc-callback-page'))

const DashboardPage = lazy(() => import('@/app/pages/dashboard-placeholder'))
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
const OrderRequestsPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-requests-page').then(m => ({ default: m.OrderRequestsPage })))
const OrderRequestDraftPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-request-draft-page').then(m => ({ default: m.OrderRequestDraftPage })))
const OrderRequestDetailPage = lazy(() => import('@/features/supply-chain/order-requests/pages/order-request-detail-page').then(m => ({ default: m.OrderRequestDetailPage })))

const StoreTransfersPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfers-page').then(m => ({ default: m.StoreTransfersPage })))
const StoreTransferDraftPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfer-draft-page').then(m => ({ default: m.StoreTransferDraftPage })))
const StoreTransferDetailPage = lazy(() => import('@/features/supply-chain/store-transfers/pages/store-transfer-detail-page').then(m => ({ default: m.StoreTransferDetailPage })))

const StockDamagesPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damages-page').then(m => ({ default: m.StockDamagesPage })))
const StockDamageDraftPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damage-draft-page').then(m => ({ default: m.StockDamageDraftPage })))
const StockDamageDetailPage = lazy(() => import('@/features/supply-chain/stock-damages/pages/stock-damage-detail-page').then(m => ({ default: m.StockDamageDetailPage })))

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
          }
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
