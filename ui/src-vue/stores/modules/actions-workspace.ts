// @ts-nocheck
import {
  cancelConversation,
  commitConversation,
  createConversation,
  createCustomer,
  createProduct,
  createSupplier,
  createUser,
  downloadCustomerImportTemplate,
  downloadProductImportTemplate,
  downloadSupplierImportTemplate,
  exportCustomerReconciliation,
  exportSupplierReconciliation,
  getAdminConsoleSettings,
  getErrorMessage,
  importCustomers,
  importProducts,
  importSuppliers,
  listCustomerReconciliation,
  listCustomers,
  listPayables,
  listProducts,
  listReceivables,
  listSettlementTransactions,
  listSupplierReconciliation,
  listSuppliers,
  listUsers,
  listWarehouses,
  openSettlementAttachment,
  registerPayment,
  registerReceipt,
  resetUserPassword,
  sendMessage,
  updateAdminConsoleSettings,
  updateCustomer,
  updateProduct,
  updateSupplier,
  updateUserRole,
  updateUserStatus,
  uploadSettlementAttachment,
} from '../../../src/api'
import { buildFailedImportCsv, detectRepairImportFile, emptyPartyForm, emptyProductForm, moneyToCents, statusLabel } from '../../../src/workspace/helpers'
import { useDocumentsStore } from '../documents'
import { useShellStore } from '../shell'

import { finishPageTask, runPageTask } from './action-runner'
import { buildImportNotice, buildSettlementNotice, mergeSettlementAttachments } from './shared'

const masterDataScopes = ['masterdata', 'inventory', 'dashboard', 'settlement']
const teamScopes = ['team', 'audit']

function buildPartyPayload(current) {
  return {
    name: current.name.trim(),
    contact_name: current.contact_name.trim(),
    phone: current.phone.trim(),
    email: current.email.trim(),
    address: current.address.trim(),
    tax_no: current.tax_no.trim(),
    payment_term_days: Number(current.payment_term_days || '0') || 0,
    status: current.status || 'active',
  }
}

const partyConfigs = {
  supplier: {
    formKey: 'supplierForm',
    label: '供应商',
    saveError: '暂时无法保存供应商',
    importError: '暂时无法导入供应商',
    createRecord: createSupplier,
    updateRecord: updateSupplier,
    importRecords: importSuppliers,
  },
  customer: {
    formKey: 'customerForm',
    label: '客户',
    saveError: '暂时无法保存客户',
    importError: '暂时无法导入客户',
    createRecord: createCustomer,
    updateRecord: updateCustomer,
    importRecords: importCustomers,
  },
}

const teamActionConfigs = {
  role: {
    errorMessage: '暂时无法更新角色',
    execute: updateUserRole,
    notice: () => '成员角色已更新',
  },
  status: {
    errorMessage: '暂时无法更新账号状态',
    execute: updateUserStatus,
    notice: (status) => status === 'inactive' ? '成员账号已停用' : '成员账号已启用',
  },
}

async function savePartyRecord(store, kind) {
  const config = partyConfigs[kind]
  const current = store[config.formKey]
  if (!current.name.trim()) {
    store.pageError = `请填写${config.label}名称`
    return
  }
  await runPageTask(store, config.saveError, async () => {
    const payload = buildPartyPayload(current)
    if (current.id) {
      await config.updateRecord(current.id, payload)
      store.pageNotice = `${config.label}已更新：${current.name.trim()}`
    } else {
      await config.createRecord(payload)
      store.pageNotice = `${config.label}已创建：${current.name.trim()}`
    }
    store[config.formKey] = emptyPartyForm()
    await store.loadMasterDataView()
    finishPageTask(store, store.pageNotice, masterDataScopes)
  })
}

async function importPartyRecord(store, kind, file, source) {
  const config = partyConfigs[kind]
  await runPageTask(store, config.importError, async () => {
    const summary = await config.importRecords(file)
    const report = await store.buildImportReport(`${kind}s`, file, summary, source)
    store.latestImportReport = report
    await store.loadMasterDataView()
    finishPageTask(store, buildImportNotice(config.label, report), masterDataScopes)
  })
}

async function runTeamAction(store, action, userId, value) {
  const config = teamActionConfigs[action]
  await runPageTask(store, config.errorMessage, async () => {
    await config.execute(userId, value)
    await store.loadUsers()
    finishPageTask(store, config.notice(value), teamScopes)
  })
}

export const workspaceActions = {
  async loadMasterDataView() {
    const [warehouses, products, suppliers, customers] = await Promise.all([
      listWarehouses(),
      listProducts(),
      listSuppliers(),
      listCustomers(),
    ])
    this.warehouses = warehouses
    this.products = products
    this.suppliers = suppliers
    this.customers = customers
  },
  editProduct(item) {
    this.productForm = {
      id: item.id,
      name: item.name,
      sku_code: item.sku_code || '',
      barcode: item.barcode || '',
      category_name: item.category_name || '',
      unit_name: item.unit_name || '',
      default_purchase_price: item.default_purchase_price_cents ? String(item.default_purchase_price_cents / 100) : '',
      default_sale_price: item.default_sale_price_cents ? String(item.default_sale_price_cents / 100) : '',
      default_tax_rate: String((item.default_tax_rate_bps || 0) / 100),
      low_stock_threshold: item.low_stock_threshold ? String(item.low_stock_threshold) : '',
      status: item.status || 'active',
    }
  },
  editParty(kind, item) {
    const next = {
      id: item.id,
      name: item.name,
      contact_name: item.contact_name || '',
      phone: item.phone || '',
      email: item.email || '',
      address: item.address || '',
      tax_no: item.tax_no || '',
      payment_term_days: String(item.payment_term_days || 0),
      status: item.status || 'active',
    }
    if (kind === 'supplier') {
      this.supplierForm = next
    } else {
      this.customerForm = next
    }
  },
  async saveProduct() {
    const current = this.productForm
    if (!current.name.trim()) {
      this.pageError = '请填写商品名称'
      return
    }
    await runPageTask(this, '暂时无法保存商品', async () => {
      const payload = {
        name: current.name.trim(),
        sku_code: current.sku_code.trim(),
        barcode: current.barcode.trim(),
        category_name: current.category_name.trim(),
        unit_name: current.unit_name.trim(),
        default_purchase_price_cents: moneyToCents(current.default_purchase_price),
        default_sale_price_cents: moneyToCents(current.default_sale_price),
        default_tax_rate_bps: Math.round((Number(current.default_tax_rate || '0') || 0) * 100),
        low_stock_threshold: Number(current.low_stock_threshold || '0') || 0,
        tax_mode: 'EXCLUSIVE',
        status: current.status || 'active',
      }
      if (current.id) {
        await updateProduct(current.id, payload)
        this.pageNotice = `商品已更新：${current.name.trim()}`
      } else {
        await createProduct(payload)
        this.pageNotice = `商品已创建：${current.name.trim()}`
      }
      this.productForm = emptyProductForm()
      await this.loadMasterDataView()
      finishPageTask(this, this.pageNotice, ['masterdata', 'inventory', 'dashboard', 'settlement'])
    })
  },
  async saveParty(kind) {
    await savePartyRecord(this, kind)
  },
  async buildImportReport(kind, file, summary, source) {
    const previous = this.latestImportReport
    const mode = source === 'repair-input' || await detectRepairImportFile(file, kind) ? 'repair' : 'initial'
    const previousFailedCount = previous?.kind === kind ? previous.summary.failed_count : 0
    const repairRound = mode === 'repair'
      ? previous?.kind === kind && previous.mode === 'repair'
        ? previous.repairRound + 1
        : 1
      : 0
    return {
      kind,
      summary,
      mode,
      sourceFileName: file.name,
      previousFailedCount,
      repairRound,
    }
  },
  async importProductsFile(file, source = 'standard') {
    await runPageTask(this, '暂时无法导入商品', async () => {
      const summary = await importProducts(file)
      const report = await this.buildImportReport('products', file, summary, source)
      this.latestImportReport = report
      await this.loadMasterDataView()
      finishPageTask(this, buildImportNotice('商品', report), masterDataScopes)
    })
  },
  async importPartyFile(kind, file, source = 'standard') {
    await importPartyRecord(this, kind, file, source)
  },
  downloadFailedImportRows() {
    const report = this.latestImportReport
    if (!report) {
      this.pageError = '当前没有可导出的导入结果'
      return
    }
    const failedRows = report.summary.items.filter((item) => item.action === 'FAILED')
    if (failedRows.length === 0) {
      this.pageError = '最近一次导入没有失败行'
      return
    }
    const content = buildFailedImportCsv(report.kind, failedRows)
    const blob = new Blob([content], { type: 'text/csv;charset=utf-8' })
    const url = window.URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `cloudpsi-${report.kind}-import-failures.csv`
    document.body.append(anchor)
    anchor.click()
    anchor.remove()
    window.URL.revokeObjectURL(url)
    this.pageNotice = '失败行修复模板已下载'
  },
  async downloadMasterDataTemplate(kind) {
    await runPageTask(this, '暂时无法下载导入模板', async () => {
      if (kind === 'product') {
        await downloadProductImportTemplate()
        this.pageNotice = '商品导入模板已下载'
      } else if (kind === 'supplier') {
        await downloadSupplierImportTemplate()
        this.pageNotice = '供应商导入模板已下载'
      } else {
        await downloadCustomerImportTemplate()
        this.pageNotice = '客户导入模板已下载'
      }
    })
  },
  async loadAdminConsoleSettings() {
    this.consoleSettings = await getAdminConsoleSettings()
    this.consoleDraft = JSON.parse(JSON.stringify(this.consoleSettings))
  },
  updatePermission(role, key, value) {
    if (!this.consoleDraft) return
    this.consoleDraft = {
      ...this.consoleDraft,
      permissions: {
        ...this.consoleDraft.permissions,
        [role]: {
          ...this.consoleDraft.permissions[role],
          [key]: value,
        },
      },
    }
  },
  updateAlert(key, value) {
    if (!this.consoleDraft) return
    this.consoleDraft = {
      ...this.consoleDraft,
      alerts: {
        ...this.consoleDraft.alerts,
        [key]: value,
      },
    }
  },
  resetAdminConsoleDraft() {
    if (!this.consoleSettings) return
    this.consoleDraft = JSON.parse(JSON.stringify(this.consoleSettings))
  },
  async saveAdminConsoleSettings() {
    if (!this.consoleDraft) return
    await runPageTask(this, '暂时无法保存控制台配置', async () => {
      const saved = await updateAdminConsoleSettings(this.consoleDraft)
      this.consoleSettings = saved
      this.consoleDraft = JSON.parse(JSON.stringify(saved))
      finishPageTask(this, '控制台配置已保存', ['console', 'dashboard'])
    })
  },
  async ensureConversation() {
    if (this.conversationId) return this.conversationId
    const data = await createConversation()
    this.conversationId = data.conversation_id
    this.chat = []
    this.conversationDraft = null
    return data.conversation_id
  },
  async sendChatMessage() {
    const text = this.chatInput.trim()
    if (!text) return
    const id = await this.ensureConversation()
    this.chat = [...this.chat, { role: 'user', text }]
    this.chatInput = ''
    await runPageTask(this, '暂时无法发送消息', async () => {
      const data = await sendMessage(id, text)
      this.conversationDraft = data.draft
      this.chat = [...this.chat, { role: 'assistant', text: data.reply.text }]
    })
  },
  async commitChat() {
    const shell = useShellStore()
    const docs = useDocumentsStore()
    if (!this.conversationId) return
    await runPageTask(this, '暂时无法提交当前会话', async () => {
      const result = await commitConversation(this.conversationId)
      this.chat = [...this.chat, { role: 'assistant', text: `已提交：${result.doc_no}（${statusLabel(result.status)}）` }]
      if (result.doc_type === 'purchase_inbound') {
        await docs.loadPurchaseDocs()
        shell.navigateToTab('purchase')
      } else if (result.doc_type === 'purchase_return') {
        await docs.loadPurchaseReturnDocs()
        shell.navigateToTab('purchaseReturns')
      } else if (result.doc_type === 'sales_outbound') {
        await docs.loadSalesDocs()
        shell.navigateToTab('sales')
      } else if (result.doc_type === 'sales_return') {
        await docs.loadSalesReturnDocs()
        shell.navigateToTab('salesReturns')
      } else if (result.doc_type === 'stock_count') {
        await docs.loadCountDocs()
        shell.navigateToTab('counts')
      } else if (result.doc_type === 'stock_adjust') {
        await docs.loadAdjustDocs()
        shell.navigateToTab('adjusts')
      }
      await Promise.all([shell.loadDashboardView(), docs.loadInventoryView(), docs.loadAuditLogs()])
      finishPageTask(this, `问答录单已提交：${result.doc_no}`)
    })
  },
  async cancelChatConversation() {
    if (!this.conversationId) return
    await cancelConversation(this.conversationId)
    this.resetConversation()
  },
  resetConversation() {
    this.conversationId = ''
    this.chat = []
    this.conversationDraft = null
  },
  async loadReceivablesView() {
    this.receivables = await listReceivables()
  },
  async loadPayablesView() {
    this.payables = await listPayables()
  },
  async loadReconciliation() {
    const [customers, suppliers] = await Promise.all([
      listCustomerReconciliation(),
      listSupplierReconciliation(),
    ])
    this.customerSummary = customers
    this.supplierSummary = suppliers
  },
  async loadLedgerTransactions(ledgerId) {
    this.selectedLedgerId = ledgerId
    this.ledgerTransactions = await listSettlementTransactions(ledgerId)
  },
  async loadSettlementView() {
    await Promise.all([this.loadReceivablesView(), this.loadPayablesView(), this.loadReconciliation()])
    const available = [...this.receivables, ...this.payables]
    const nextLedgerId = available.some((item) => item.id === this.selectedLedgerId)
      ? this.selectedLedgerId
      : available[0]?.id || ''
    if (nextLedgerId) {
      await this.loadLedgerTransactions(nextLedgerId)
    } else {
      this.selectedLedgerId = ''
      this.ledgerTransactions = []
    }
  },
  async exportReconciliation(kind) {
    await runPageTask(this, '暂时无法导出对账单', async () => {
      if (kind === 'customers') {
        await exportCustomerReconciliation()
        this.pageNotice = '客户对账单已下载'
      } else {
        await exportSupplierReconciliation()
        this.pageNotice = '供应商对账单已下载'
      }
    })
  },
  async uploadSettlementVoucher(file) {
    this.settlementAttachmentUploading = true
    try {
      const uploaded = await uploadSettlementAttachment(file)
      if (this.uploadedSettlementAttachments.some((item) => item.url === uploaded.url)) return
      this.uploadedSettlementAttachments = [...this.uploadedSettlementAttachments, uploaded]
      this.pageNotice = `凭证已上传：${uploaded.name}`
    } catch (error) {
      this.pageError = getErrorMessage(error, '暂时无法上传凭证')
    } finally {
      this.settlementAttachmentUploading = false
    }
  },
  removeUploadedSettlementVoucher(url) {
    this.uploadedSettlementAttachments = this.uploadedSettlementAttachments.filter((item) => item.url !== url)
  },
  async openSettlementVoucher(attachment) {
    try {
      await openSettlementAttachment(attachment)
    } catch (error) {
      this.pageError = getErrorMessage(error, '暂时无法打开凭证')
    }
  },
  async saveSettlement(kind) {
    const ledger = this.selectedLedger
    if (!ledger) return
    const amount = moneyToCents(this.settlementAmount)
    const attachments = mergeSettlementAttachments(this.settlementAttachments, this.uploadedSettlementAttachments)
    if (amount <= 0) {
      this.pageError = '请填写有效金额'
      return
    }
    await runPageTask(this, '暂时无法登记结算', async () => {
      if (kind === 'receipt') {
        await registerReceipt(ledger.id, amount, this.settlementRemark.trim(), attachments)
        finishPageTask(this, buildSettlementNotice('收款已登记', attachments.length))
      } else {
        await registerPayment(ledger.id, amount, this.settlementRemark.trim(), attachments)
        finishPageTask(this, buildSettlementNotice('付款已登记', attachments.length))
      }
      this.settlementAmount = ''
      this.settlementRemark = ''
      this.settlementAttachments = ''
      this.uploadedSettlementAttachments = []
      await Promise.all([this.loadReceivablesView(), this.loadPayablesView(), this.loadReconciliation(), this.loadLedgerTransactions(ledger.id)])
      finishPageTask(this, this.pageNotice, ['settlement', 'dashboard', 'audit'])
    })
  },
  async loadUsers() {
    this.users = await listUsers()
  },
  async inviteUser() {
    if (!this.inviteEmail.trim()) {
      this.pageError = '请填写成员邮箱'
      return
    }
    if (!this.invitePassword.trim()) {
      this.pageError = '请填写临时密码'
      return
    }
    await runPageTask(this, '暂时无法邀请成员', async () => {
      await createUser({
        email: this.inviteEmail.trim(),
        nickname: this.inviteNickname.trim(),
        password: this.invitePassword,
        role: this.inviteRole,
      })
      const invitedEmail = this.inviteEmail.trim()
      this.inviteEmail = ''
      this.inviteNickname = ''
      this.invitePassword = ''
      this.inviteRole = 'warehouse_clerk'
      await this.loadUsers()
      finishPageTask(this, `成员已创建：${invitedEmail}`, teamScopes)
    })
  },
  async saveUserRole(userId, role) {
    await runTeamAction(this, 'role', userId, role)
  },
  async saveUserStatus(userId, status) {
    await runTeamAction(this, 'status', userId, status)
  },
  async resetPassword(userId) {
    const nextPassword = (this.passwordDrafts[userId] || '').trim()
    if (!nextPassword) {
      this.pageError = '请填写新密码'
      return
    }
    await runPageTask(this, '暂时无法重置密码', async () => {
      await resetUserPassword(userId, nextPassword)
      const nextDrafts = { ...this.passwordDrafts }
      delete nextDrafts[userId]
      this.passwordDrafts = nextDrafts
      finishPageTask(this, '成员密码已重置，新密码立即生效', teamScopes)
    })
  },
}
