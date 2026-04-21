import type { LucideIcon } from 'lucide-react'
import {
  DatabaseIcon,
  FileTextIcon,
  LayoutDashboardIcon,
  MessagesSquareIcon,
  PackageIcon,
  ShieldCheckIcon,
  WalletIcon,
} from 'lucide-react'
import type { PermissionKey, UserRole } from '@/types/api'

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
  { key: 'dashboard', label: '经营看板', to: '/dashboard', icon: LayoutDashboardIcon },
  { key: 'chat', label: '快速录单', to: '/chat', icon: MessagesSquareIcon },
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
    children: [
      { label: '商品', to: '/master-data/products' },
      { label: '供应商', to: '/master-data/suppliers' },
      { label: '客户', to: '/master-data/customers' },
      { label: '仓库', to: '/master-data/warehouses' },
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
      { label: '权限与参数', to: '/admin/console', roles: ['owner', 'admin'] },
      { label: '审计日志', to: '/admin/audit-logs', requires: ['view_audit'] },
    ],
  },
]
