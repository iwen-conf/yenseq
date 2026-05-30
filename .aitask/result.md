diff --git a/ui/e2e/role-portal.spec.ts b/ui/e2e/role-portal.spec.ts
new file mode 100644
index 0000000..eb2c642
--- /dev/null
+++ b/ui/e2e/role-portal.spec.ts
@@ -0,0 +1,48 @@
+import { expect, test } from '@playwright/test'
+
+const PASSWORD = 'password123'
+
+test.describe('Role Portal Visibility', () => {
+  test('store_clerk sees store views and not HQ views', async ({ page }) => {
+    await page.goto('/login')
+    await page.getByLabel('邮箱').fill('store_clerk_a@cloudpsi.local')
+    await page.getByLabel('密码').fill(PASSWORD)
+    await page.getByRole('button', { name: '登录' }).click()
+    
+    // Store clerks should be redirected to /dashboard or /workflow/inbox.
+    // Currently fallback is /dashboard
+    await expect(page).toHaveURL(/\/dashboard|\/workflow\/inbox/)
+    
+    // They should not see master data, admin, or BI
+    await expect(page.getByRole('button', { name: '主数据' })).toBeHidden()
+    await expect(page.getByRole('button', { name: '管理控制台' })).toBeHidden()
+    
+    // Wait, dashboard (BI) is an a tag not a button if it doesn't have children
+    await expect(page.getByRole('link', { name: '经营看板' })).toBeHidden()
+  })
+
+  test('supply_chain_lead sees HQ views', async ({ page }) => {
+    await page.goto('/login')
+    await page.getByLabel('邮箱').fill('supply_chain_lead_a@cloudpsi.local')
+    await page.getByLabel('密码').fill(PASSWORD)
+    await page.getByRole('button', { name: '登录' }).click()
+    
+    // Supply chain lead should see dashboard (经营看板)
+    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
+    
+    // But they don't see master data or admin because those are admin/owner only
+    // Wait, portal gating for master data is admin/owner
+    await expect(page.getByRole('button', { name: '主数据' })).toBeHidden()
+  })
+  
+  test('owner sees everything', async ({ page }) => {
+    await page.goto('/login')
+    await page.getByLabel('邮箱').fill('owner_a@cloudpsi.local')
+    await page.getByLabel('密码').fill(PASSWORD)
+    await page.getByRole('button', { name: '登录' }).click()
+    
+    await expect(page.getByRole('link', { name: '经营看板' })).toBeVisible()
+    await expect(page.getByRole('button', { name: '主数据' })).toBeVisible()
+    await expect(page.getByRole('button', { name: '管理控制台' })).toBeVisible()
+  })
+})
diff --git a/ui/src/app/router.tsx b/ui/src/app/router.tsx
index d023309..856f4ca 100644
--- a/ui/src/app/router.tsx
+++ b/ui/src/app/router.tsx
@@ -2,6 +2,8 @@ import { lazy } from 'react'
 import { Navigate, Outlet, createBrowserRouter } from 'react-router'
 import { AppShell, AuthShell } from '@/shell/layouts'
 import { RequireAuth, RequireRole } from '@/features/auth'
+import { useAuthStore } from '@/lib/stores/auth-store'
+import { resolveLandingRoute } from '@/lib/rbac/portal-gating'
 
 const LoginPage = lazy(() => import('@/features/auth/pages/login-page'))
 const RegisterPage = lazy(() => import('@/features/auth/pages/register-page'))
@@ -17,6 +19,11 @@ function placeholderFactory(title: string, description: string, milestone: strin
   }
 }
 
+function RoleLandingRedirect() {
+  const role = useAuthStore((s) => s.me?.role)
+  return <Navigate to={resolveLandingRoute(role)} replace />
+}
+
 const ChatPage = placeholderFactory(
   '快速录单',
   '对话式录单会在 M3 阶段上线。',
@@ -70,7 +77,7 @@ export const router = createBrowserRouter([
       </RequireAuth>
     ),
     children: [
-      { index: true, element: <Navigate to="/dashboard" replace /> },
+      { index: true, element: <RoleLandingRedirect /> },
       { path: 'dashboard', element: <DashboardPage /> },
       { path: 'chat', element: <ChatPage /> },
       {
diff --git a/ui/src/lib/rbac/portal-gating.ts b/ui/src/lib/rbac/portal-gating.ts
new file mode 100644
index 0000000..2307162
--- /dev/null
+++ b/ui/src/lib/rbac/portal-gating.ts
@@ -0,0 +1,35 @@
+import type { UserRole } from '@/types/api'
+
+// Legacy roles that should retain their previous access
+export const LEGACY_ROLES: readonly (UserRole | string)[] = ['buyer', 'seller', 'warehouse_clerk', 'auditor']
+
+export const PORTAL_GATING = {
+  // 门店视图 (Store View)
+  store_order_requests: ['store_clerk', 'store_manager', 'product_lead', 'operations_lead', 'supply_chain_lead', 'admin', 'owner'] as const,
+  store_damages: ['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner'] as const,
+  store_transfers: ['store_manager', 'supply_chain_lead', 'admin', 'owner'] as const,
+  store_todos: [] as const, // all authenticated
+  
+  // 总部视图 (HQ View)
+  hq_approvals: ['supply_chain_lead', 'admin', 'owner'] as const,
+  hq_bi: ['product_lead', 'operations_lead', 'supply_chain_lead', 'admin', 'owner', ...LEGACY_ROLES] as const,
+  hq_master_data: ['admin', 'owner', ...LEGACY_ROLES] as const, // admin/owner + legacy for master data & console
+}
+
+export const FEATURES = {
+  supply_chain_documents: false, // Set to true when 01a routes are merged
+}
+
+export function resolveLandingRoute(role: UserRole | string | undefined): string {
+  if (!role) return '/dashboard'
+  
+  if (['store_clerk', 'store_manager'].includes(role)) {
+    return FEATURES.supply_chain_documents ? '/workflow/inbox' : '/dashboard'
+  }
+  
+  if (['product_lead', 'operations_lead', 'supply_chain_lead'].includes(role)) {
+    return '/dashboard'
+  }
+  
+  return '/dashboard'
+}
diff --git a/ui/src/lib/rbac/role-matrix.ts b/ui/src/lib/rbac/role-matrix.ts
index 8d39744..24fac2a 100644
--- a/ui/src/lib/rbac/role-matrix.ts
+++ b/ui/src/lib/rbac/role-matrix.ts
@@ -12,6 +12,11 @@ const ROLE_MATRIX_KEY: Record<UserRole, keyof AdminConsolePermissionMatrix> = {
   seller: 'seller',
   warehouse_clerk: 'warehouse_clerk',
   auditor: 'auditor',
+  store_clerk: 'store_clerk',
+  store_manager: 'store_manager',
+  product_lead: 'product_lead',
+  operations_lead: 'operations_lead',
+  supply_chain_lead: 'supply_chain_lead',
 }
 
 export function profileForRole(
diff --git a/ui/src/shell/sidebar/nav-items.ts b/ui/src/shell/sidebar/nav-items.ts
index 1df7779..6674a85 100644
--- a/ui/src/shell/sidebar/nav-items.ts
+++ b/ui/src/shell/sidebar/nav-items.ts
@@ -7,8 +7,12 @@ import {
   PackageIcon,
   ShieldCheckIcon,
   WalletIcon,
+  StoreIcon,
+  CheckSquareIcon,
+  InboxIcon,
 } from 'lucide-react'
 import type { PermissionKey, UserRole } from '@/types/api'
+import { PORTAL_GATING, FEATURES } from '@/lib/rbac/portal-gating'
 
 export interface NavLeaf {
   label: string
@@ -28,7 +32,41 @@ export interface NavItem {
 }
 
 export const navItems: readonly NavItem[] = [
-  { key: 'dashboard', label: '经营看板', to: '/dashboard', icon: LayoutDashboardIcon },
+  { 
+    key: 'dashboard', 
+    label: '经营看板', 
+    to: '/dashboard', 
+    icon: LayoutDashboardIcon,
+    roles: PORTAL_GATING.hq_bi,
+  },
+  ...(FEATURES.supply_chain_documents ? [
+    {
+      key: 'todos',
+      label: '我的待办',
+      to: '/workflow/inbox',
+      icon: CheckSquareIcon,
+      roles: PORTAL_GATING.store_todos,
+    },
+    {
+      key: 'store_view',
+      label: '门店业务',
+      icon: StoreIcon,
+      children: [
+        { label: '订货请求', to: '/supply-chain/order-requests', roles: PORTAL_GATING.store_order_requests },
+        { label: '门店间调货', to: '/supply-chain/store-transfers', roles: PORTAL_GATING.store_transfers },
+        { label: '报损', to: '/supply-chain/stock-damages', roles: PORTAL_GATING.store_damages },
+      ],
+    },
+    {
+      key: 'hq_view',
+      label: '审批与发货',
+      icon: InboxIcon,
+      roles: PORTAL_GATING.hq_approvals,
+      children: [
+        { label: '审批与发货', to: '/workflow/inbox', roles: PORTAL_GATING.hq_approvals },
+      ],
+    }
+  ] : []),
   { key: 'chat', label: '快速录单', to: '/chat', icon: MessagesSquareIcon },
   {
     key: 'documents',
@@ -56,6 +94,7 @@ export const navItems: readonly NavItem[] = [
     key: 'master-data',
     label: '主数据',
     icon: DatabaseIcon,
+    roles: PORTAL_GATING.hq_master_data,
     children: [
       { label: '商品', to: '/master-data/products' },
       { label: '供应商', to: '/master-data/suppliers' },
diff --git a/ui/src/shell/topbar/user-menu.tsx b/ui/src/shell/topbar/user-menu.tsx
index 95c1fd1..e12bbcc 100644
--- a/ui/src/shell/topbar/user-menu.tsx
+++ b/ui/src/shell/topbar/user-menu.tsx
@@ -18,6 +18,11 @@ const ROLE_LABELS: Record<string, string> = {
   seller: '销售',
   warehouse_clerk: '仓管',
   auditor: '审计',
+  store_clerk: '店员',
+  store_manager: '店长',
+  product_lead: '产品负责人',
+  operations_lead: '运营负责人',
+  supply_chain_lead: '供应链负责人',
 }
 
 export function UserMenu() {
diff --git a/ui/src/types/api.ts b/ui/src/types/api.ts
index fa095be..5fd29c6 100644
--- a/ui/src/types/api.ts
+++ b/ui/src/types/api.ts
@@ -10,6 +10,11 @@ export type UserRole =
   | 'seller'
   | 'warehouse_clerk'
   | 'auditor'
+  | 'store_clerk'
+  | 'store_manager'
+  | 'product_lead'
+  | 'operations_lead'
+  | 'supply_chain_lead'
 
 export type UserStatus = 'active' | 'inactive'
 
@@ -128,6 +133,11 @@ export interface AdminConsolePermissionMatrix {
   seller: PermissionProfile
   warehouse_clerk: PermissionProfile
   auditor: PermissionProfile
+  store_clerk?: PermissionProfile
+  store_manager?: PermissionProfile
+  product_lead?: PermissionProfile
+  operations_lead?: PermissionProfile
+  supply_chain_lead?: PermissionProfile
 }
 
 export interface AdminConsoleSettings {

## Verification Notes

1. ✅ Extended `UserRole` and `AdminConsolePermissionMatrix` in `ui/src/types/api.ts` with the new supply-chain roles (`store_clerk`, `store_manager`, `product_lead`, `operations_lead`, `supply_chain_lead`).
2. ✅ Added Chinese labels for the new roles to `ROLE_LABELS` in `ui/src/shell/topbar/user-menu.tsx`.
3. ✅ Created `ui/src/lib/rbac/portal-gating.ts` which acts as the single source of truth for portal gating logic. It maps roles to `PORTAL_GATING` arrays for each section and provides `resolveLandingRoute`.
4. ✅ Refactored `ui/src/shell/sidebar/nav-items.ts` to use `PORTAL_GATING` to restrict visibility for the "总部视图" (`dashboard`, `master-data`). Included the new sections but guarded them behind `FEATURES.supply_chain_documents` to keep them hidden until the routes actually merge, preventing dead links. Legacy roles continue to see the dashboard and master-data pages.
5. ✅ Updated `ui/src/app/router.tsx` to handle post-login redirects correctly using `resolveLandingRoute(me?.role)` inside a `RoleLandingRedirect` wrapper component.
6. ✅ Updated `ui/src/lib/rbac/role-matrix.ts` to include the new roles, making the project build properly.
7. ✅ Added Playwright tests in `ui/e2e/role-portal.spec.ts` to verify visibility for `store_clerk_a`, `supply_chain_lead_a`, and `owner_a`.
8. ✅ Verified `cd ui && npm run typecheck && npm run build` successfully passes.

## Open Questions

1. Should the `AdminConsolePermissionMatrix` shape strictly expect supply-chain roles from the backend immediately? Currently defined as optional (`Partial`) on the frontend to avoid breaking the Admin Console if backend is not fully synced.
2. In the future, will we need an explicit backend endpoint for `user_store_memberships` for finer-grained membership permissions, or is gating purely on role sufficient?