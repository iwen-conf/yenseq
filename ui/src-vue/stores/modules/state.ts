// @ts-nocheck
import { emptyAdjustLine, emptyCountLine, emptyPartyForm, emptyPricedLine, emptyProductForm } from '../../../src/workspace/helpers'

import { defaultAdminConsoleSettings } from '../../admin-defaults'
import { normalizeClientPath, readStoredUser } from './shared'

export function createShellState() {
  return {
    currentPath: typeof window !== 'undefined' ? normalizeClientPath(window.location.pathname) : '/',
    shellMode: readStoredUser() ? 'workspace' : 'auth',
    pageError: '',
    pageNotice: '',
    pageBusy: false,

    email: 'demo@example.com',
    password: 'password123',
    nickname: '演示账号',
    authMode: 'login',
    authError: '',
    authBusy: false,
    oidcEnabled: false,
    oidcBusy: false,
    oidcCallbackBusy: false,
    oidcCallbackError: '',
    currentUser: readStoredUser(),

    dashboardOverview: null,
    dashboardTrends: [],
    dashboardAlerts: [],

    _liveSyncStarted: false,
    _stopRemoteLiveSync: null,
    _stopLocalLiveSync: null,
  }
}

export function createDocumentsState() {
  return {
    pageError: '',
    pageNotice: '',
    pageBusy: false,

    purchaseDocs: [],
    selectedPurchaseId: '',
    selectedPurchase: null,
    purchaseSupplier: '',
    purchaseRemark: '',
    purchaseLines: [emptyPricedLine()],

    salesDocs: [],
    selectedSalesId: '',
    selectedSales: null,
    salesCustomer: '',
    salesRemark: '',
    salesLines: [emptyPricedLine()],

    purchaseReturnDocs: [],
    selectedPurchaseReturnId: '',
    selectedPurchaseReturn: null,
    purchaseReturnRemark: '',
    purchaseReturnLines: [],

    salesReturnDocs: [],
    selectedSalesReturnId: '',
    selectedSalesReturn: null,
    salesReturnRemark: '',
    salesReturnLines: [],

    inventory: [],
    movements: [],

    countDocs: [],
    selectedCountId: '',
    selectedCount: null,
    countRemark: '',
    countLines: [emptyCountLine()],

    adjustDocs: [],
    selectedAdjustId: '',
    selectedAdjust: null,
    adjustReason: '',
    adjustRemark: '',
    adjustLines: [emptyAdjustLine()],

    auditLogs: [],

    _purchaseSelectionVersion: 0,
    _salesSelectionVersion: 0,
    _purchaseReturnSelectionVersion: 0,
    _salesReturnSelectionVersion: 0,
    _countSelectionVersion: 0,
    _adjustSelectionVersion: 0,
  }
}

export function createWorkspaceState() {
  return {
    pageError: '',
    pageNotice: '',
    pageBusy: false,

    conversationId: '',
    chat: [],
    chatInput: '入库',
    conversationDraft: null,

    masterTab: 'products',
    warehouses: [],
    products: [],
    suppliers: [],
    customers: [],
    latestImportReport: null,
    productForm: emptyProductForm(),
    supplierForm: emptyPartyForm(),
    customerForm: emptyPartyForm(),

    consoleSettings: defaultAdminConsoleSettings(),
    consoleDraft: defaultAdminConsoleSettings(),

    receivables: [],
    payables: [],
    selectedLedgerId: '',
    ledgerTransactions: [],
    settlementAmount: '',
    settlementRemark: '',
    settlementAttachments: '',
    uploadedSettlementAttachments: [],
    settlementAttachmentUploading: false,
    customerSummary: [],
    supplierSummary: [],

    users: [],
    inviteEmail: '',
    inviteNickname: '',
    invitePassword: '',
    inviteRole: 'warehouse_clerk',
    passwordDrafts: {},
  }
}
