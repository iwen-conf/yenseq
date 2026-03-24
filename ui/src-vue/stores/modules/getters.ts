// @ts-nocheck
import { formatMoney, roleOptions } from '../../../src/workspace/helpers'
import { tabFromPath } from '../../../src/workspace/navigation'

import { defaultAdminConsoleSettings } from '../../admin-defaults'

export function resolveCurrentRole(currentUser) {
  return currentUser?.role || ''
}

export function resolveRolePermissions(currentUser, consoleSettings) {
  const role = resolveCurrentRole(currentUser)
  return consoleSettings?.permissions?.[role] || defaultAdminConsoleSettings().permissions.warehouse_clerk
}

export const shellGetters = {
  activeTab(state) {
    return tabFromPath(state.currentPath)
  },
  tokenReady(state) {
    return Boolean(state.currentUser)
  },
  isOIDCCallback(state) {
    return state.currentPath === '/auth/oidc/callback'
  },
  dashboardStats(state) {
    const metrics = state.dashboardOverview?.metrics
    return [
      { label: '待审核', value: metrics?.pending_review_count ?? 0, copy: '当前仍在等待审核的单据数量' },
      { label: '已完成单据', value: metrics?.completed_document_count ?? 0, copy: '已完成并落账的单据总数' },
      { label: '库存商品', value: metrics?.inventory_sku_count ?? 0, copy: '当前仍有库存余额的商品数量' },
      { label: '库存总量', value: metrics?.inventory_qty_total ?? 0, copy: '所有商品当前账面库存总量' },
      { label: '近30天采购', value: formatMoney(metrics?.purchase_amount_30d_cents ?? 0), copy: '最近 30 天采购金额汇总' },
      { label: '近30天销售', value: formatMoney(metrics?.sales_amount_30d_cents ?? 0), copy: '最近 30 天销售金额汇总' },
      { label: '近30天毛利', value: formatMoney(metrics?.gross_profit_30d_cents ?? 0), copy: '最近 30 天销售毛利净额' },
      { label: '应收未结', value: formatMoney(metrics?.receivable_outstanding_cents ?? 0), copy: '当前应收账款未结金额' },
      { label: '低库存预警', value: metrics?.low_stock_count ?? 0, copy: '已经触发库存预警的商品数' },
    ]
  },
}

export const workspaceGetters = {
  selectedLedger(state) {
    const id = state.selectedLedgerId
    return state.receivables.find((item) => item.id === id) || state.payables.find((item) => item.id === id) || null
  },
  roleOptions() {
    return roleOptions
  },
  draftSummary(state) {
    const current = state.conversationDraft
    if (!current) return null
    return {
      intent: current.intent,
      slots: Object.entries(current.slots || {}),
      lines: current.lines || [],
    }
  },
  canCommitConversation(state) {
    return Boolean(state.conversationDraft)
  },
}
