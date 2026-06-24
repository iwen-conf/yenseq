import type { LucideIcon } from 'lucide-react'
import {
  DatabaseIcon,
  FileTextIcon,
  LayoutDashboardIcon,
  MessagesSquareIcon,
  SparklesIcon,
  PackageIcon,
  ShieldCheckIcon,
  WalletIcon,
  StoreIcon,
  CheckSquareIcon,
  InboxIcon,
  MonitorSmartphoneIcon,
  SettingsIcon,
} from 'lucide-react'
import type { PermissionKey, UserRole } from '@/types/api'
import { PORTAL_GATING, FEATURES } from '@/lib/rbac/portal-gating'

export interface NavLeaf {
  label: string
  to: string
  requires?: readonly PermissionKey[]
  roles?: readonly (UserRole | string)[]
}

export interface NavItem {
  key: string
  label: string
  icon: LucideIcon
  to?: string
  children?: readonly NavLeaf[]
  requires?: readonly PermissionKey[]
  roles?: readonly (UserRole | string)[]
}

export const navItems: readonly NavItem[] = [
  { 
    key: 'dashboard', 
    label: '经营看板', 
    to: '/dashboard', 
    icon: LayoutDashboardIcon,
    roles: PORTAL_GATING.hq_bi,
  },
  ...(FEATURES.supply_chain_documents ? [
    {
      key: 'todos',
      label: '我的待办',
      to: '/workflow/inbox',
      icon: CheckSquareIcon,
      roles: PORTAL_GATING.store_todos,
    },
    {
      key: 'store_view',
      label: '门店业务',
      icon: StoreIcon,
      children: [
        { label: '订货请求', to: '/supply-chain/order-requests', roles: PORTAL_GATING.store_order_requests },
        { label: '门店间调货', to: '/supply-chain/store-transfers', roles: PORTAL_GATING.store_transfers },
        { label: '报损', to: '/supply-chain/stock-damages', roles: PORTAL_GATING.store_damages },
        { label: '临时采购/物品登记', to: '/supply-chain/ad-hoc-purchases', roles: ['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner'] },
      ],
    },
    {
      key: 'hq_view',
      label: '审批与发货',
      to: '/workflow/inbox?scope=hq',
      icon: InboxIcon,
      roles: PORTAL_GATING.hq_approvals,
    }
  ] : []),
  { key: 'chat', label: '快速录单', to: '/chat', icon: MessagesSquareIcon },
  { key: 'ai-query', label: '数据问答', to: '/ai-query', icon: SparklesIcon },
  {
    key: 'assets',
    label: '固定资产',
    icon: MonitorSmartphoneIcon,
    children: [
      { label: '资产台账', to: '/assets/registry' },
      { label: '领用申请', to: '/assets/claims' },
      { label: '维修单', to: '/assets/repairs' },
      { label: '报废单', to: '/assets/scraps' },
      { label: '资产类目', to: '/assets/categories', roles: ['admin', 'owner'] },
    ],
  },
  {
    key: 'documents',
    label: '单据中心',
    icon: FileTextIcon,
    children: [
      { label: '采购入库', to: '/documents/purchase-inbounds' },
      { label: '采购退货', to: '/documents/purchase-returns' },
      { label: '销售出库', to: '/documents/sales-outbounds' },
      { label: '销售退货', to: '/documents/sales-returns' },
      { label: '盘点单', to: '/documents/stock-counts' },
      { label: '调整单', to: '/documents/stock-adjusts' },
    ],
  },
  {
    key: 'inventory',
    label: '库存与流水',
    icon: PackageIcon,
    children: [
      { label: '实时库存', to: '/inventory' },
      { label: '库存流水', to: '/inventory/movements' },
    ],
  },
  {
    key: 'master-data',
    label: '主数据',
    icon: DatabaseIcon,
    roles: PORTAL_GATING.hq_master_data,
    children: [
      { label: '商品', to: '/master-data/products' },
      { label: '供应商', to: '/master-data/suppliers' },
      { label: '客户', to: '/master-data/customers' },
      { label: '仓库', to: '/master-data/warehouses' },
      { label: '门店', to: '/master-data/stores' },
    ],
  },
  {
    key: 'settlement',
    label: '结算与对账',
    icon: WalletIcon,
    requires: ['view_settlement'],
    children: [
      { label: '应收', to: '/settlement/receivables' },
      { label: '应付', to: '/settlement/payables' },
      { label: '客户对账', to: '/settlement/reconciliations/customers' },
      { label: '供应商对账', to: '/settlement/reconciliations/suppliers' },
    ],
  },
  {
    key: 'admin',
    label: '管理控制台',
    icon: ShieldCheckIcon,
    roles: ['owner', 'admin', 'auditor'],
    children: [
      { label: '成员与角色', to: '/admin/users', roles: ['owner', 'admin'] },
      { label: 'AI 配置', to: '/admin/console?section=ai', roles: ['owner', 'admin'] },
      { label: '安全', to: '/admin/console?section=security', roles: ['owner', 'admin'] },
      { label: '角色与权限', to: '/admin/console', roles: ['owner', 'admin'] },
      { label: '许可证', to: '/admin/console?section=license', roles: ['owner', 'admin'] },
      { label: '审计日志', to: '/admin/audit-logs', requires: ['view_audit'] },
    ],
  },
  { key: 'settings', label: '偏好设置', to: '/settings', icon: SettingsIcon },
]
