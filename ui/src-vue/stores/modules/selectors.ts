// @ts-nocheck
import { computed } from 'vue'

import { resolveCurrentRole, resolveRolePermissions } from './getters'

function permissionValue(currentUser, consoleSettings, key) {
  return Boolean(resolveRolePermissions(currentUser, consoleSettings)?.[key])
}

export function bindStoreActions(store) {
  return Object.fromEntries(
    Object.entries(store)
      .filter(([, value]) => typeof value === 'function')
      .map(([key, value]) => [key, value.bind(store)]),
  )
}

export function splitFeedbackRefs(storeRefs) {
  const { pageBusy, pageNotice, pageError, ...rest } = storeRefs
  return {
    pageBusy,
    pageNotice,
    pageError,
    rest,
  }
}

export function createFacadeDerived(shellRefs, documentRefs, workspaceRefs) {
  return {
    pageBusy: computed(() => shellRefs.pageBusy.value || documentRefs.pageBusy.value || workspaceRefs.pageBusy.value),
    pageNotice: computed(() => workspaceRefs.pageNotice.value || documentRefs.pageNotice.value || shellRefs.pageNotice.value || ''),
    pageError: computed(() => workspaceRefs.pageError.value || documentRefs.pageError.value || shellRefs.pageError.value || ''),
    canManageSettlement: computed(() => ['owner', 'admin'].includes(resolveCurrentRole(shellRefs.currentUser.value))),
    canManageUsers: computed(() => ['owner', 'admin'].includes(resolveCurrentRole(shellRefs.currentUser.value))),
    canManageMasterData: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'manage_master_data')),
    canAccessConsole: computed(() => ['owner', 'admin'].includes(resolveCurrentRole(shellRefs.currentUser.value))),
    canViewSettlement: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'view_settlement')),
    canViewAudit: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'view_audit')),
    canExportReports: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'export_reports')),
    canCreatePurchaseInbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_purchase_inbound')),
    canSubmitPurchaseInbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_purchase_inbound')),
    canReviewPurchaseInbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_purchase_inbound')),
    canCancelPurchaseInbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_purchase_inbound')),
    canEditPurchasePrice: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'edit_purchase_price')),
    canCreatePurchaseReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_purchase_return')),
    canSubmitPurchaseReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_purchase_return')),
    canReviewPurchaseReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_purchase_return')),
    canCancelPurchaseReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_purchase_return')),
    canCreateSalesOutbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_sales_outbound')),
    canSubmitSalesOutbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_sales_outbound')),
    canReviewSalesOutbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_sales_outbound')),
    canCancelSalesOutbound: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_sales_outbound')),
    canEditSalesPrice: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'edit_sales_price')),
    canCreateSalesReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_sales_return')),
    canSubmitSalesReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_sales_return')),
    canReviewSalesReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_sales_return')),
    canCancelSalesReturn: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_sales_return')),
    canCreateStockCount: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_stock_count')),
    canSubmitStockCount: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_stock_count')),
    canReviewStockCount: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_stock_count')),
    canCancelStockCount: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_stock_count')),
    canCreateStockAdjust: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'create_stock_adjust')),
    canSubmitStockAdjust: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'submit_stock_adjust')),
    canReviewStockAdjust: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'review_stock_adjust')),
    canCancelStockAdjust: computed(() => permissionValue(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value, 'cancel_stock_adjust')),
    currentRole: computed(() => resolveCurrentRole(shellRefs.currentUser.value)),
    currentRolePermissions: computed(() => resolveRolePermissions(shellRefs.currentUser.value, workspaceRefs.consoleSettings.value)),
  }
}
