import type { PermissionKey, UserRole, UserStatus } from '@/types/api'
import { formatStatusLabel } from '@/lib/format/business-labels'

export const ROLE_LABELS: Record<string, string> = {
  owner: '老板',
  admin: '管理员',
  buyer: '采购',
  seller: '销售',
  warehouse_clerk: '仓库',
  auditor: '审计',
  store_clerk: '店员',
  store_manager: '店长',
  product_lead: '产品负责人',
  operations_lead: '运营负责人',
  supply_chain_lead: '供应链负责人',
}

export const ROLE_OPTIONS: Array<{ value: UserRole; label: string }> = [
  { value: 'admin', label: '管理员' },
  { value: 'buyer', label: '采购' },
  { value: 'seller', label: '销售' },
  { value: 'warehouse_clerk', label: '仓库' },
  { value: 'auditor', label: '审计' },
  { value: 'store_clerk', label: '店员' },
  { value: 'store_manager', label: '店长' },
  { value: 'product_lead', label: '产品负责人' },
  { value: 'operations_lead', label: '运营负责人' },
  { value: 'supply_chain_lead', label: '供应链负责人' },
]

export const MATRIX_ROLE_OPTIONS: Array<{ value: UserRole; label: string }> = [
  { value: 'owner', label: '老板' },
  ...ROLE_OPTIONS,
]

export const USER_STATUS_LABELS: Record<string, string> = {
  active: '启用',
  inactive: '已停用',
}

export const USER_STATUS_OPTIONS: Array<{ value: UserStatus; label: string }> = [
  { value: 'active', label: '启用' },
  { value: 'inactive', label: '已停用' },
]

export const PERMISSION_GROUPS: Array<{
  title: string
  description: string
  permissions: Array<{ key: PermissionKey; label: string }>
}> = [
  {
    title: '单据录入',
    description: '控制不同角色是否能创建、提交和编辑业务单据。',
    permissions: [
      { key: 'create_documents', label: '创建单据' },
      { key: 'submit_documents', label: '提交单据' },
      { key: 'create_purchase_documents', label: '创建采购单据' },
      { key: 'submit_purchase_documents', label: '提交采购单据' },
      { key: 'create_sales_documents', label: '创建销售单据' },
      { key: 'submit_sales_documents', label: '提交销售单据' },
      { key: 'create_inventory_documents', label: '创建库存单据' },
      { key: 'submit_inventory_documents', label: '提交库存单据' },
    ],
  },
  {
    title: '细分单据',
    description: '按具体单据类型控制新增和提交流程。',
    permissions: [
      { key: 'create_purchase_inbound', label: '新增采购入库' },
      { key: 'submit_purchase_inbound', label: '提交采购入库' },
      { key: 'create_purchase_return', label: '新增采购退货' },
      { key: 'submit_purchase_return', label: '提交采购退货' },
      { key: 'create_sales_outbound', label: '新增销售出库' },
      { key: 'submit_sales_outbound', label: '提交销售出库' },
      { key: 'create_sales_return', label: '新增销售退货' },
      { key: 'submit_sales_return', label: '提交销售退货' },
      { key: 'create_stock_count', label: '新增盘点' },
      { key: 'submit_stock_count', label: '提交盘点' },
      { key: 'create_stock_adjust', label: '新增调整' },
      { key: 'submit_stock_adjust', label: '提交调整' },
    ],
  },
  {
    title: '审核与管控',
    description: '控制审批、作废、价格编辑和后台数据权限。',
    permissions: [
      { key: 'review_documents', label: '审核单据' },
      { key: 'review_purchase_inbound', label: '审核采购入库' },
      { key: 'cancel_purchase_inbound', label: '作废采购入库' },
      { key: 'review_purchase_return', label: '审核采购退货' },
      { key: 'cancel_purchase_return', label: '作废采购退货' },
      { key: 'review_sales_outbound', label: '审核销售出库' },
      { key: 'cancel_sales_outbound', label: '作废销售出库' },
      { key: 'review_sales_return', label: '审核销售退货' },
      { key: 'cancel_sales_return', label: '作废销售退货' },
      { key: 'review_stock_count', label: '审核盘点' },
      { key: 'cancel_stock_count', label: '作废盘点' },
      { key: 'review_stock_adjust', label: '审核调整' },
      { key: 'cancel_stock_adjust', label: '作废调整' },
      { key: 'cancel_documents', label: '作废所有单据' },
      { key: 'edit_purchase_price', label: '编辑采购价' },
      { key: 'edit_sales_price', label: '编辑销售价' },
    ],
  },
  {
    title: '后台能力',
    description: '控制主数据、结算、导出、审计和成员管理。',
    permissions: [
      { key: 'manage_master_data', label: '维护主数据' },
      { key: 'view_settlement', label: '查看结算' },
      { key: 'manage_settlement', label: '管理结算' },
      { key: 'export_reports', label: '导出报表' },
      { key: 'view_audit', label: '查看审计' },
      { key: 'manage_users', label: '管理成员' },
    ],
  },
]

export const AUDIT_ACTION_LABELS: Record<string, string> = {
  'user.created': '创建成员',
  'user.role_updated': '修改角色',
  'user.status_updated': '修改账号状态',
  'user.password_reset': '重置密码',
  'purchase_inbound.created': '创建采购入库',
  'purchase_inbound.approved': '审核采购入库',
  'purchase_inbound.canceled': '作废采购入库',
  'purchase_return.created': '创建采购退货',
  'purchase_return.approved': '审核采购退货',
  'purchase_return.canceled': '作废采购退货',
  'sales_outbound.created': '创建销售出库',
  'sales_outbound.approved': '审核销售出库',
  'sales_outbound.canceled': '作废销售出库',
  'sales_return.created': '创建销售退货',
  'sales_return.approved': '审核销售退货',
  'sales_return.canceled': '作废销售退货',
  'stock_count.created': '创建盘点',
  'stock_count.approved': '审核盘点',
  'stock_count.canceled': '作废盘点',
  'stock_adjust.created': '创建调整',
  'stock_adjust.approved': '审核调整',
  'stock_adjust.canceled': '作废调整',
  'settlement.receipt_registered': '登记收款',
  'settlement.payment_registered': '登记付款',
}

export function roleLabel(role: string | undefined): string {
  if (!role) return '-'
  return ROLE_LABELS[role] ?? '未知角色'
}

export function statusLabel(status: string | undefined): string {
  if (!status) return '-'
  return USER_STATUS_LABELS[status] ?? formatStatusLabel(status)
}
