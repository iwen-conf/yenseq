import { fireEvent, render, screen } from '@solidjs/testing-library'
import { createSignal } from 'solid-js'
import { describe, expect, it, vi } from 'vitest'

import type { CounterpartySummary, DashboardOverview, DashboardTrendPoint, InventoryItem, StockMovement } from '../api'
import { AdminConsolePage, AuditPage, ChatPage, DashboardPage, InventoryPage, MasterDataPage, PurchasePage, PurchaseReturnPage, SettlementPage, TeamPage } from './pages'
import { defaultAdminConsoleSettings } from './hooks/useAdminConsoleWorkspace'

describe('workspace pages', () => {
  it('renders dashboard data and triggers refresh', async () => {
    const onRefresh = vi.fn()
    const onExportReport = vi.fn()
    const overview: DashboardOverview = {
      metrics: {
        pending_review_count: 2,
        completed_document_count: 9,
        inventory_sku_count: 5,
        inventory_qty_total: 88,
        purchase_amount_30d_cents: 120000,
        sales_amount_30d_cents: 188000,
        gross_profit_30d_cents: 32000,
        receivable_outstanding_cents: 45000,
        payable_outstanding_cents: 12000,
        low_stock_count: 1,
      },
      hot_products: [
        {
          product_id: 'p-1',
          product_name: '可乐',
          sold_qty: 12,
          sales_amount_cents: 5600,
          gross_profit_cents: 1800,
        },
      ],
      recent_documents: [
        {
          doc_type: 'sales_outbound',
          doc_id: 'so-1',
          doc_no: 'SO-20260323-ABCD',
          status: 'COMPLETED',
          counterparty_name: '零售客户',
          occurred_at: '2026-03-23T00:00:00Z',
        },
      ],
    }
    const trends: DashboardTrendPoint[] = [
      {
        date: '2026-03-23',
        purchase_amount_cents: 12000,
        sales_amount_cents: 18800,
        gross_profit_cents: 3200,
        purchase_doc_count: 2,
        sales_doc_count: 3,
      },
    ]

    render(() => (
      <DashboardPage
        stats={[
          { label: '待审核', value: 2, copy: '当前仍在等待审核的单据数量' },
          { label: '近30天毛利', value: '¥320.00', copy: '最近 30 天销售毛利净额' },
        ]}
        trends={trends}
        alerts={[
          {
            type: 'LOW_STOCK',
            severity: 'warning',
            title: '可乐 库存偏低',
            message: '当前库存 1，预警线 5。',
            entity_type: 'Product',
            entity_id: 'p-1',
            occurred_at: '2026-03-23T00:00:00Z',
          },
        ]}
        overview={overview}
        canExportReport
        onExportReport={onExportReport}
        onRefresh={onRefresh}
      />
    ))

    expect(screen.getByText('可乐')).toBeInTheDocument()
    expect(screen.getByText('SO-20260323-ABCD')).toBeInTheDocument()
    expect(screen.getByText(/近30天毛利/)).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: '导出经营报表' }))
    await fireEvent.click(screen.getByRole('button', { name: '刷新' }))
    expect(onExportReport).toHaveBeenCalledTimes(1)
    expect(onRefresh).toHaveBeenCalledTimes(1)
  })

  it('renders chat page and wires interactions', async () => {
    const onEnsureConversation = vi.fn()
    const onCancelConversation = vi.fn()
    const onChatInput = vi.fn()
    const onSend = vi.fn()
    const onCommit = vi.fn()

    render(() => (
      <ChatPage
        chat={[
          { role: 'user', text: '查库存 可乐' },
          { role: 'assistant', text: '和“可乐”相关的库存：可乐：12。' },
        ]}
        conversationId="conv-1"
        draftSummary={{
          intent: 'sales_outbound.create',
          slots: [['customer_name', '零售客户']],
          lines: [{ product_name: '可乐', qty: 2, unit_price_cents: 500 }],
        }}
        chatInput="建商品 燕麦奶"
        onEnsureConversation={onEnsureConversation}
        onCancelConversation={onCancelConversation}
        onChatInput={onChatInput}
        onSend={onSend}
        onCommit={onCommit}
        canCommit
      />
    ))

    expect(screen.getByText('查库存 可乐')).toBeInTheDocument()
    expect(screen.getByText('sales_outbound.create')).toBeInTheDocument()
    expect(screen.getByDisplayValue('建商品 燕麦奶')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: '新建会话' }))
    await fireEvent.click(screen.getByRole('button', { name: '结束会话' }))
    await fireEvent.input(screen.getByDisplayValue('建商品 燕麦奶'), { target: { value: '查单据 采购 待审核' } })
    await fireEvent.click(screen.getByRole('button', { name: '发送' }))
    await fireEvent.click(screen.getByRole('button', { name: '确认提交' }))

    expect(onEnsureConversation).toHaveBeenCalledTimes(1)
    expect(onCancelConversation).toHaveBeenCalledTimes(1)
    expect(onChatInput).toHaveBeenCalled()
    expect(onSend).toHaveBeenCalledTimes(1)
    expect(onCommit).toHaveBeenCalledTimes(1)
  })

  it('renders settlement exports and triggers callbacks', async () => {
    const onExportReconciliation = vi.fn()
    const onOpenSettlementAttachment = vi.fn()
    const customerSummary: CounterpartySummary[] = [
      {
        counterparty_id: 'cust-1',
        counterparty_name: '零售客户',
        open_ledger_count: 2,
        receivable_open_ledger_count: 1,
        payable_open_ledger_count: 1,
        amount_due_cents: 10000,
        amount_settled_cents: 3000,
        amount_outstanding_cents: 7000,
        receivable_due_cents: 8000,
        receivable_settled_cents: 2000,
        receivable_outstanding_cents: 6000,
        payable_due_cents: 2000,
        payable_settled_cents: 1000,
        payable_outstanding_cents: 1000,
        net_outstanding_cents: 5000,
      },
    ]

    render(() => (
      <SettlementPage
        receivables={[{
          id: 'ledger-1',
          direction: 'RECEIVABLE',
          counterparty_type: 'CUSTOMER',
          counterparty_id: 'cust-1',
          counterparty_name: '零售客户',
          source_doc_type: 'SalesOutbound',
          source_doc_id: 'so-1',
          source_doc_no: 'SO-001',
          currency: 'CNY',
          amount_due_cents: 10000,
          amount_settled_cents: 3000,
          amount_outstanding_cents: 7000,
          status: 'PARTIAL',
          due_at: '2026-03-23T00:00:00Z',
          occurred_at: '2026-03-23T00:00:00Z',
          last_settled_at: '2026-03-23T00:00:00Z',
          created_by: 'owner-1',
          created_at: '2026-03-23T00:00:00Z',
          updated_at: '2026-03-23T00:00:00Z',
        }]}
        payables={[]}
        selectedLedgerId="ledger-1"
        onSelectLedger={vi.fn()}
        selectedLedger={{
          id: 'ledger-1',
          direction: 'RECEIVABLE',
          counterparty_type: 'CUSTOMER',
          counterparty_id: 'cust-1',
          counterparty_name: '零售客户',
          source_doc_type: 'SalesOutbound',
          source_doc_id: 'so-1',
          source_doc_no: 'SO-001',
          currency: 'CNY',
          amount_due_cents: 10000,
          amount_settled_cents: 3000,
          amount_outstanding_cents: 7000,
          status: 'PARTIAL',
          due_at: '2026-03-23T00:00:00Z',
          occurred_at: '2026-03-23T00:00:00Z',
          last_settled_at: '2026-03-23T00:00:00Z',
          created_by: 'owner-1',
          created_at: '2026-03-23T00:00:00Z',
          updated_at: '2026-03-23T00:00:00Z',
        }}
        settlementAmount=""
        settlementRemark=""
        settlementAttachments=""
        uploadedSettlementAttachments={[]}
        settlementAttachmentUploading={false}
        onSettlementAmount={vi.fn()}
        onSettlementRemark={vi.fn()}
        onSettlementAttachments={vi.fn()}
        onUploadSettlementAttachment={vi.fn()}
        onRemoveUploadedSettlementAttachment={vi.fn()}
        onOpenSettlementAttachment={onOpenSettlementAttachment}
        canManageSettlement
        onSaveSettlement={vi.fn()}
        onExportReconciliation={onExportReconciliation}
        ledgerTransactions={[
          {
            id: 'tx-1',
            ledger_id: 'ledger-1',
            direction: 'RECEIPT',
            amount_cents: 1200,
            occurred_at: '2026-03-23T00:00:00Z',
            remark: '首笔收款',
            attachments: ['/api/v1/settlements/attachments/voucher-1.pdf?name=proof.pdf'],
            created_by: 'owner-1',
            created_at: '2026-03-23T00:00:00Z',
          },
        ]}
        customerSummary={customerSummary}
        supplierSummary={[]}
      />
    ))

    expect(screen.getByText('应收未结 ¥60.00 · 应付未结 ¥10.00')).toBeInTheDocument()
    expect(screen.getByText('净未结 ¥50.00 · 待处理 2 笔 · 已结 ¥30.00')).toBeInTheDocument()
    expect(screen.getByText('导出客户对账单')).toBeInTheDocument()
    expect(screen.getByText('proof.pdf')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: '导出客户对账单' }))
    await fireEvent.click(screen.getByRole('button', { name: '导出供应商对账单' }))
    await fireEvent.click(screen.getByRole('button', { name: 'proof.pdf' }))

    expect(onExportReconciliation).toHaveBeenNthCalledWith(1, 'customers')
    expect(onExportReconciliation).toHaveBeenNthCalledWith(2, 'suppliers')
    expect(onOpenSettlementAttachment).toHaveBeenCalledWith('/api/v1/settlements/attachments/voucher-1.pdf?name=proof.pdf')
  })

  it('renders inventory exports and triggers callbacks', async () => {
    const onRefresh = vi.fn()
    const onExportInventory = vi.fn()
    const onExportMovements = vi.fn()
    const inventory: InventoryItem[] = [
      { warehouse_id: 'wh_default', product_id: 'p-1', product_name: '可乐', on_hand_qty: 12 },
    ]
    const movements: StockMovement[] = [
      {
        id: 'mv-1',
        movement_type: 'INBOUND_PURCHASE',
        warehouse_id: 'wh_default',
        product_id: 'p-1',
        qty_delta: 12,
        unit_cost_cents: 320,
        doc_type: 'PurchaseInbound',
        doc_id: 'pi-1',
        doc_no: 'PI-001',
        occurred_at: '2026-03-23T00:00:00Z',
        created_by: 'owner-1',
        created_at: '2026-03-23T00:00:00Z',
      },
    ]

    render(() => (
      <InventoryPage
        inventory={inventory}
        movements={movements}
        onRefresh={onRefresh}
        onExportInventory={onExportInventory}
        onExportMovements={onExportMovements}
        movementLabel={() => '采购入库'}
      />
    ))

    expect(screen.getAllByText('可乐').length).toBeGreaterThan(0)
    expect(screen.getByText('采购入库', { exact: true })).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: '导出库存汇总' }))
    await fireEvent.click(screen.getByRole('button', { name: '导出库存流水' }))
    for (const button of screen.getAllByRole('button', { name: '刷新' })) {
      await fireEvent.click(button)
    }

    expect(onExportInventory).toHaveBeenCalledTimes(1)
    expect(onExportMovements).toHaveBeenCalledTimes(1)
    expect(onRefresh).toHaveBeenCalledTimes(2)
  })

  it('renders product import action and triggers callback', async () => {
    const onImportProducts = vi.fn()
    const onImportSuppliers = vi.fn()
    const onImportCustomers = vi.fn()
    const onDownloadProductTemplate = vi.fn()
    const onDownloadSupplierTemplate = vi.fn()
    const onDownloadCustomerTemplate = vi.fn()
    const repairedFile = new File(['fixed'], 'repaired.csv', { type: 'text/csv' })
    const file = new File(['name,sku_code\n燕麦奶,OAT-001\n'], 'products.csv', { type: 'text/csv' })
    const supplierFile = new File(['name,contact_name\n杭州供应商,老王\n'], 'suppliers.csv', { type: 'text/csv' })
    const customerFile = new File(['name,contact_name\n零售客户,小李\n'], 'customers.csv', { type: 'text/csv' })

    render(() => {
      const [masterTab, setMasterTab] = createSignal<'products' | 'suppliers' | 'customers'>('products')
      return (
        <MasterDataPage
          masterTab={masterTab()}
          onMasterTab={setMasterTab}
          warehouses={[]}
          products={[]}
          suppliers={[]}
          customers={[]}
          latestImportReport={{
            kind: 'products',
            mode: 'initial',
            sourceFileName: 'products.csv',
            previousFailedCount: 0,
            repairRound: 0,
            summary: {
              created_count: 1,
              updated_count: 1,
              failed_count: 1,
              skipped_count: 0,
              total_rows: 3,
              items: [
                { row_no: 2, action: 'CREATED', name: '燕麦奶', message: '新增成功' },
                { row_no: 3, action: 'UPDATED', name: '经典可乐', message: '按 SKU 更新' },
                { row_no: 4, action: 'FAILED', name: '坏数据', message: '默认采购价格式错误' },
              ],
            },
          }}
          onDownloadImportFailures={vi.fn()}
          canManageMasterData
          productForm={{
            id: '',
            name: '',
            sku_code: '',
            barcode: '',
            category_name: '',
            unit_name: '件',
            default_purchase_price: '',
            default_sale_price: '',
            default_tax_rate: '0',
            low_stock_threshold: '',
            status: 'active',
          }}
          onProductForm={vi.fn()}
          onSaveProduct={vi.fn()}
          onImportProducts={onImportProducts}
          onDownloadProductTemplate={onDownloadProductTemplate}
          onResetProduct={vi.fn()}
          onEditProduct={vi.fn()}
          supplierForm={{ id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }}
          onSupplierForm={vi.fn()}
          onSaveSupplier={vi.fn()}
          onImportSuppliers={onImportSuppliers}
          onDownloadSupplierTemplate={onDownloadSupplierTemplate}
          onResetSupplier={vi.fn()}
          onEditSupplier={vi.fn()}
          customerForm={{ id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }}
          onCustomerForm={vi.fn()}
          onSaveCustomer={vi.fn()}
          onImportCustomers={onImportCustomers}
          onDownloadCustomerTemplate={onDownloadCustomerTemplate}
          onResetCustomer={vi.fn()}
          onEditCustomer={vi.fn()}
        />
      )
    })

    const productInput = screen.getByLabelText('导入商品文件') as HTMLInputElement
    await fireEvent.change(productInput, { target: { files: [file] } })
    await fireEvent.click(screen.getByRole('button', { name: '下载商品模板' }))
    expect(screen.getByText('最近导入结果')).toBeInTheDocument()
    expect(screen.getByText('下载修复模板后，可直接从这里继续导入，系统会自动识别修复轮次。')).toBeInTheDocument()
    expect(screen.getByText('新增 1 条 · 更新 1 条 · 失败 1 条 · 跳过 0 条')).toBeInTheDocument()
    expect(screen.getByText('第 2 行 · 新增 · 燕麦奶')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '下载修复模板' })).toBeInTheDocument()
    expect(screen.getByText('第 4 行 · 失败 · 坏数据')).toBeInTheDocument()
    const repairInput = screen.getByLabelText('重新导入修复文件') as HTMLInputElement
    await fireEvent.change(repairInput, { target: { files: [repairedFile] } })
    await fireEvent.click(screen.getByRole('button', { name: '供应商' }))
    const supplierInput = screen.getByLabelText('导入供应商文件') as HTMLInputElement
    await fireEvent.change(supplierInput, { target: { files: [supplierFile] } })
    await fireEvent.click(screen.getByRole('button', { name: '下载供应商模板' }))
    await fireEvent.click(screen.getByRole('button', { name: '客户' }))
    const customerInput = screen.getByLabelText('导入客户文件') as HTMLInputElement
    await fireEvent.change(customerInput, { target: { files: [customerFile] } })
    await fireEvent.click(screen.getByRole('button', { name: '下载客户模板' }))

    expect(onImportProducts).toHaveBeenCalledTimes(2)
    expect(onImportProducts).toHaveBeenCalledWith(file, 'standard')
    expect(onDownloadProductTemplate).toHaveBeenCalledTimes(1)
    expect(onImportSuppliers).toHaveBeenCalledTimes(1)
    expect(onImportSuppliers).toHaveBeenCalledWith(supplierFile, 'standard')
    expect(onDownloadSupplierTemplate).toHaveBeenCalledTimes(1)
    expect(onImportCustomers).toHaveBeenCalledTimes(1)
    expect(onImportCustomers).toHaveBeenCalledWith(customerFile, 'standard')
    expect(onDownloadCustomerTemplate).toHaveBeenCalledTimes(1)
    expect(onImportProducts).toHaveBeenNthCalledWith(2, repairedFile, 'repair-input')
  })

  it('renders repair import assistant context', () => {
    render(() => (
      <MasterDataPage
        masterTab="products"
        onMasterTab={vi.fn()}
        warehouses={[]}
        products={[]}
        suppliers={[]}
        customers={[]}
        latestImportReport={{
          kind: 'products',
          mode: 'repair',
          sourceFileName: 'cloudpsi-products-import-failures.csv',
          previousFailedCount: 2,
          repairRound: 1,
          summary: {
            created_count: 0,
            updated_count: 1,
            failed_count: 1,
            skipped_count: 0,
            total_rows: 1,
            items: [{ row_no: 2, action: 'FAILED', name: '坏数据', message: '默认采购价格式错误' }],
          },
        }}
        onDownloadImportFailures={vi.fn()}
        canManageMasterData
        productForm={{
          id: '',
          name: '',
          sku_code: '',
          barcode: '',
          category_name: '',
          unit_name: '件',
          default_purchase_price: '',
          default_sale_price: '',
          default_tax_rate: '0',
          low_stock_threshold: '',
          status: 'active',
        }}
        onProductForm={vi.fn()}
        onSaveProduct={vi.fn()}
        onImportProducts={vi.fn()}
        onDownloadProductTemplate={vi.fn()}
        onResetProduct={vi.fn()}
        onEditProduct={vi.fn()}
        supplierForm={{ id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }}
        onSupplierForm={vi.fn()}
        onSaveSupplier={vi.fn()}
        onImportSuppliers={vi.fn()}
        onDownloadSupplierTemplate={vi.fn()}
        onResetSupplier={vi.fn()}
        onEditSupplier={vi.fn()}
        customerForm={{ id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }}
        onCustomerForm={vi.fn()}
        onSaveCustomer={vi.fn()}
        onImportCustomers={vi.fn()}
        onDownloadCustomerTemplate={vi.fn()}
        onResetCustomer={vi.fn()}
        onEditCustomer={vi.fn()}
      />
    ))

    expect(screen.getByText('修复导入助手')).toBeInTheDocument()
    expect(screen.getByText('第 1 轮修复导入 · 来源 cloudpsi-products-import-failures.csv')).toBeInTheDocument()
    expect(screen.getByText('上一轮失败 2 条，本轮仍失败 1 条。')).toBeInTheDocument()
  })

  it('renders team status action and triggers callbacks', async () => {
    const onSaveUserRole = vi.fn()
    const onSaveUserStatus = vi.fn()
    const onInviteUser = vi.fn()
    const onResetUserPassword = vi.fn()

    render(() => (
      <TeamPage
        users={[
          { id: 'u-1', status: 'active', email: 'owner@example.com', nickname: '所有者', role: 'owner', created_at: '2026-03-23T00:00:00Z' },
          { id: 'u-2', status: 'inactive', email: 'staff@example.com', nickname: '停用成员', role: 'seller', created_at: '2026-03-23T00:00:00Z' },
        ]}
        currentUserId="u-1"
        canManageUsers
        inviteEmail="new@example.com"
        inviteNickname="新成员"
        invitePassword="password123"
        inviteRole="buyer"
        onInviteEmail={vi.fn()}
        onInviteNickname={vi.fn()}
        onInvitePassword={vi.fn()}
        onInviteRole={vi.fn()}
        onInviteUser={onInviteUser}
        passwordDrafts={{ 'u-2': 'nextpass123' }}
        onPasswordDraft={vi.fn()}
        onRefresh={vi.fn()}
        onSaveUserRole={onSaveUserRole}
        onSaveUserStatus={onSaveUserStatus}
        onResetUserPassword={onResetUserPassword}
      />
    ))

    expect(screen.getByText('启用中')).toBeInTheDocument()
    expect(screen.getByText('已停用')).toBeInTheDocument()
    expect(screen.getByLabelText('owner@example.com 停用账号')).toBeDisabled()
    expect(screen.getByDisplayValue('new@example.com')).toBeInTheDocument()
    expect(screen.getByDisplayValue('新成员')).toBeInTheDocument()
    expect(screen.getByDisplayValue('nextpass123')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: '邀请成员' }))
    await fireEvent.change(screen.getByLabelText('staff@example.com 角色'), { target: { value: 'buyer' } })
    await fireEvent.click(screen.getByLabelText('staff@example.com 重置密码'))
    await fireEvent.click(screen.getByLabelText('staff@example.com 启用账号'))

    expect(onInviteUser).toHaveBeenCalledTimes(1)
    expect(onSaveUserRole).toHaveBeenCalledWith('u-2', 'buyer')
    expect(onResetUserPassword).toHaveBeenCalledWith('u-2')
    expect(onSaveUserStatus).toHaveBeenCalledWith('u-2', 'active')
  })

  it('renders audit logs with human-readable labels', () => {
    render(() => (
      <AuditPage
        auditLogs={[
          {
            id: 'log-1',
            action: 'user.created',
            doc_type: 'User',
            doc_id: 'user-1',
            doc_no: 'member@example.com',
            actor_id: 'owner-1',
            detail_json: '{"email":"member@example.com","role":"seller","status":"active"}',
            created_at: '2026-03-23T00:00:00Z',
          },
          {
            id: 'log-2',
            action: 'settlement.receipt_registered',
            doc_type: 'SettlementLedger',
            doc_id: 'ledger-1',
            doc_no: 'SO-001',
            actor_id: 'owner-1',
            detail_json: '{"amount_cents":1000,"amount_outstanding_cents":500,"status":"PARTIAL"}',
            created_at: '2026-03-23T00:00:00Z',
          },
        ]}
        onRefresh={vi.fn()}
      />
    ))

    expect(screen.getByText('创建成员')).toBeInTheDocument()
    expect(screen.getByText('成员账号 · member@example.com')).toBeInTheDocument()
    expect(screen.getByText('member@example.com · 角色 销售 · 状态 启用中')).toBeInTheDocument()
    expect(screen.getAllByText('登记收款').length).toBeGreaterThan(0)
    expect(screen.getByText('金额 ¥10.00 · 未结 ¥5.00 · 状态 部分结清')).toBeInTheDocument()
  })

  it('renders admin console and triggers permission updates', async () => {
    const onTogglePermission = vi.fn()
    const onAlertToggle = vi.fn()
    const onSave = vi.fn()
    const onReset = vi.fn()
    const draft = defaultAdminConsoleSettings()
    draft.updated_by = 'owner-1'
    draft.updated_at = '2026-03-23T00:00:00Z'
    draft.alerts.settlement_overdue_grace_days = 3

    render(() => (
      <AdminConsolePage
        draft={draft}
        onTogglePermission={onTogglePermission}
        onAlertToggle={onAlertToggle}
        onSave={onSave}
        onReset={onReset}
      />
    ))

    expect(screen.getByText('高级管理控制台')).toBeInTheDocument()
    expect(screen.getByText('角色权限矩阵')).toBeInTheDocument()
    expect(screen.getByDisplayValue('3')).toBeInTheDocument()
    expect(screen.getByText('录采入')).toBeInTheDocument()
    expect(screen.getByText('改采价')).toBeInTheDocument()
    expect(screen.getByText('审销出')).toBeInTheDocument()
    expect(screen.getByText('改售价')).toBeInTheDocument()
    expect(screen.getByText('废调整')).toBeInTheDocument()

    await fireEvent.click(screen.getByLabelText('buyer-manage_master_data'))
    await fireEvent.click(screen.getByLabelText('admin-cancel_purchase_inbound'))
    await fireEvent.click(screen.getByLabelText('warehouse_clerk-create_stock_count'))
    await fireEvent.click(screen.getByLabelText('seller-submit_sales_outbound'))
    await fireEvent.click(screen.getByLabelText('pending_review_enabled'))
    await fireEvent.input(screen.getByLabelText('settlement_overdue_grace_days'), { target: { value: '5' } })
    await fireEvent.click(screen.getByRole('button', { name: '保存控制台' }))
    await fireEvent.click(screen.getByRole('button', { name: '重置草稿' }))

    expect(onTogglePermission).toHaveBeenCalled()
    expect(onTogglePermission).toHaveBeenCalledWith('admin', 'cancel_purchase_inbound', false)
    expect(onTogglePermission).toHaveBeenCalledWith('warehouse_clerk', 'create_stock_count', false)
    expect(onTogglePermission).toHaveBeenCalledWith('seller', 'submit_sales_outbound', false)
    expect(onAlertToggle).toHaveBeenCalledWith('pending_review_enabled', false)
    expect(onAlertToggle).toHaveBeenCalledWith('settlement_overdue_grace_days', 5)
    expect(onSave).toHaveBeenCalledTimes(1)
    expect(onReset).toHaveBeenCalledTimes(1)
  })
})
  it('hides cancel button when canCancel is false', () => {
    render(() => (
      <PurchasePage
        purchaseLines={[{ product_name: '可乐', qty: '1', unit_price: '3.2' }]}
        onPurchaseLines={vi.fn()}
        updatePricedLine={vi.fn()}
        purchaseSupplier="供应商"
        onPurchaseSupplier={vi.fn()}
        purchaseRemark=""
        onPurchaseRemark={vi.fn()}
        onCreatePurchaseDraft={vi.fn()}
        canCreate
        canEditPrice
        canSubmit
        purchaseDocs={[{
          id: 'pi-1',
          no: 'PI-001',
          status: 'PENDING_REVIEW',
          supplier_id: 'sup-1',
          supplier_name: '供应商',
          warehouse_id: 'wh-1',
          warehouse_name: '默认仓',
          amount_excl_tax_cents: 320,
          amount_tax_cents: 41,
          amount_total_cents: 361,
          due_at: '2026-03-23T00:00:00Z',
          occurred_at: '2026-03-23T00:00:00Z',
          remark: '',
          created_by: 'owner-1',
          created_at: '2026-03-23T00:00:00Z',
          submitted_by: 'owner-1',
          submitted_at: '2026-03-23T00:00:00Z',
          approved_by: '',
          approved_at: '',
          canceled_by: '',
          canceled_at: '',
          completed_at: '',
          lines: [{ id: 'line-1', purchase_inbound_id: 'pi-1', product_id: 'p-1', product_name: '可乐', qty: 1, unit_price_cents: 320, tax_mode: 'EXCLUSIVE', tax_rate_bps: 1300, line_subtotal_cents: 320, line_tax_cents: 41, line_total_cents: 361, created_at: '2026-03-23T00:00:00Z' }],
        }]}
        selectedPurchaseId="pi-1"
        selectedPurchase={{
          id: 'pi-1',
          no: 'PI-001',
          status: 'PENDING_REVIEW',
          supplier_id: 'sup-1',
          supplier_name: '供应商',
          warehouse_id: 'wh-1',
          warehouse_name: '默认仓',
          amount_excl_tax_cents: 320,
          amount_tax_cents: 41,
          amount_total_cents: 361,
          due_at: '2026-03-23T00:00:00Z',
          occurred_at: '2026-03-23T00:00:00Z',
          remark: '',
          created_by: 'owner-1',
          created_at: '2026-03-23T00:00:00Z',
          submitted_by: 'owner-1',
          submitted_at: '2026-03-23T00:00:00Z',
          approved_by: '',
          approved_at: '',
          canceled_by: '',
          canceled_at: '',
          completed_at: '',
          lines: [{ id: 'line-1', purchase_inbound_id: 'pi-1', product_id: 'p-1', product_name: '可乐', qty: 1, unit_price_cents: 320, tax_mode: 'EXCLUSIVE', tax_rate_bps: 1300, line_subtotal_cents: 320, line_tax_cents: 41, line_total_cents: 361, created_at: '2026-03-23T00:00:00Z' }],
        }}
        onSelectPurchase={vi.fn()}
        onExportPurchase={vi.fn()}
        onGenerateReturn={vi.fn()}
        onTakeDocumentAction={vi.fn()}
        canReview
        canCancel={false}
      />
    ))

    expect(screen.queryByRole('button', { name: '作废' })).not.toBeInTheDocument()
  })

  it('disables purchase price input when price edit permission is missing', () => {
    render(() => (
      <PurchasePage
        purchaseLines={[{ product_name: '可乐', qty: '1', unit_price: '' }]}
        onPurchaseLines={vi.fn()}
        updatePricedLine={vi.fn()}
        purchaseSupplier="供应商"
        onPurchaseSupplier={vi.fn()}
        purchaseRemark=""
        onPurchaseRemark={vi.fn()}
        onCreatePurchaseDraft={vi.fn()}
        canCreate
        canEditPrice={false}
        canSubmit
        purchaseDocs={[]}
        selectedPurchaseId=""
        selectedPurchase={null}
        onSelectPurchase={vi.fn()}
        onExportPurchase={vi.fn()}
        onGenerateReturn={vi.fn()}
        onTakeDocumentAction={vi.fn()}
        canReview={false}
        canCancel={false}
      />
    ))

    expect(screen.getByPlaceholderText('按默认采购价')).toBeDisabled()
    expect(screen.getByText('当前角色没有采购改价权限，保存时会按商品默认采购价入单。')).toBeInTheDocument()
  })

  it('keeps purchase product input node stable while typing', async () => {
    const view = render(() => {
      const [purchaseLines, setPurchaseLines] = createSignal([{ product_name: '', qty: '', unit_price: '' }])
      return (
        <PurchasePage
          purchaseLines={purchaseLines()}
          onPurchaseLines={setPurchaseLines}
          updatePricedLine={(setter, items, index, key, value) => {
            const next = items.slice()
            if (!next[index]) return
            next[index][key] = value
            setter(next)
          }}
          purchaseSupplier=""
          onPurchaseSupplier={vi.fn()}
          purchaseRemark=""
          onPurchaseRemark={vi.fn()}
          onCreatePurchaseDraft={vi.fn()}
          canCreate
          canEditPrice
          canSubmit
          purchaseDocs={[]}
          selectedPurchaseId=""
          selectedPurchase={null}
          onSelectPurchase={vi.fn()}
          onExportPurchase={vi.fn()}
          onGenerateReturn={vi.fn()}
          onTakeDocumentAction={vi.fn()}
          canReview={false}
          canCancel={false}
        />
      )
    })

    const productInput = view.container.querySelector('input[placeholder="商品名称"]') as HTMLInputElement
    await fireEvent.input(productInput, { target: { value: '可' } })
    const currentInput = view.container.querySelector('input[placeholder="商品名称"]') as HTMLInputElement

    expect(currentInput).toBe(productInput)
    expect(currentInput.value).toBe('可')
  })

  it('keeps purchase return qty input node stable while typing', async () => {
    const view = render(() => {
      const [draftLines, setDraftLines] = createSignal([{ source_line_id: 'line-1', product_name: '可乐', max_qty: 9, qty: '' }])
      return (
        <PurchaseReturnPage
          purchaseDocs={[{
            id: 'pi-1',
            no: 'PI-001',
            status: 'COMPLETED',
            supplier_id: 'sup-1',
            supplier_name: '供应商',
            warehouse_id: 'wh-1',
            warehouse_name: '默认仓',
            amount_excl_tax_cents: 320,
            amount_tax_cents: 0,
            amount_total_cents: 320,
            due_at: '2026-03-23T00:00:00Z',
            occurred_at: '2026-03-23T00:00:00Z',
            remark: '',
            created_by: 'owner-1',
            created_at: '2026-03-23T00:00:00Z',
            submitted_by: 'owner-1',
            submitted_at: '2026-03-23T00:00:00Z',
            approved_by: 'owner-1',
            approved_at: '2026-03-23T00:00:00Z',
            canceled_by: '',
            canceled_at: '',
            completed_at: '2026-03-23T00:00:00Z',
            lines: [],
          }]}
          selectedPurchaseId="pi-1"
          onSelectSource={vi.fn()}
          purchaseReturnLines={draftLines()}
          onDraftQtyChange={(lineId, value) => {
            setDraftLines((items) => items.map((item) => (item.source_line_id === lineId ? { ...item, qty: value } : item)))
          }}
          purchaseReturnRemark=""
          onDraftRemarkChange={vi.fn()}
          canCreate
          canSubmit
          onCreateDraft={vi.fn()}
          purchaseReturnDocs={[]}
          selectedPurchaseReturnId=""
          selectedPurchaseReturn={null}
          onSelectReturn={vi.fn()}
          onExportReturn={vi.fn()}
          onTakeReturnAction={vi.fn()}
          canReview={false}
          canCancel={false}
        />
      )
    })

    const qtyInput = view.container.querySelector('input.input') as HTMLInputElement
    await fireEvent.input(qtyInput, { target: { value: '2' } })
    const currentInput = view.container.querySelector('input.input') as HTMLInputElement

    expect(currentInput).toBe(qtyInput)
    expect(currentInput.value).toBe('2')
  })
