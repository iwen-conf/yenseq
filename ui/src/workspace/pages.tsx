import { For, Show } from 'solid-js'

import type {
  PurchaseInbound,
  PurchaseInboundLine,
  PurchaseReturn,
  PurchaseReturnLine,
  SalesOutbound,
  SalesOutboundLine,
  SalesReturn,
  SalesReturnLine,
  StockAdjust,
  StockAdjustLine,
  StockCount,
  StockCountLine,
  CounterpartySummary,
  DashboardAlert,
  DashboardOverview,
  DashboardTrendPoint,
  AuditLog,
  AdminConsoleSettings,
  InventoryItem,
  PartyRecord,
  ProductRecord,
  SettlementLedger,
  SettlementTransaction,
  StockMovement,
  User,
  WarehouseRecord,
} from '../api'
import { AdjustLineEditor, CountLineEditor, DocumentDetail, DocumentSection, LabeledField, MasterDataPanel, PartyFormFields, PricedLineEditor, ReturnSection, SummaryList, TrendBars } from './components'
import { accountStatusBadgeColor, accountStatusLabel, auditActionLabel, auditSummary, auditTargetLabel, badgeColor, emptyAdjustLine, emptyCountLine, emptyPricedLine, formatDate, formatMoney, formatPercentFromBps, isInternalSettlementAttachment, roleOptions, settlementAttachmentLabel, statusLabel } from './helpers'
import { openDocumentPrintPreview } from './print'
import type { AdjustLineDraft, CountLineDraft, ImportTriggerSource, LatestImportReport, MasterTabKey, PartyForm, PricedLineDraft, ProductForm, ReturnLineDraft } from './types'

const consolePermissionColumns = [
  { key: 'create_purchase_inbound', label: '录采入' },
  { key: 'submit_purchase_inbound', label: '提采入' },
  { key: 'edit_purchase_price', label: '改采价' },
  { key: 'review_purchase_inbound', label: '审采入' },
  { key: 'cancel_purchase_inbound', label: '废采入' },
  { key: 'create_purchase_return', label: '录采退' },
  { key: 'submit_purchase_return', label: '提采退' },
  { key: 'review_purchase_return', label: '审采退' },
  { key: 'cancel_purchase_return', label: '废采退' },
  { key: 'create_sales_outbound', label: '录销出' },
  { key: 'submit_sales_outbound', label: '提销出' },
  { key: 'edit_sales_price', label: '改售价' },
  { key: 'review_sales_outbound', label: '审销出' },
  { key: 'cancel_sales_outbound', label: '废销出' },
  { key: 'create_sales_return', label: '录销退' },
  { key: 'submit_sales_return', label: '提销退' },
  { key: 'review_sales_return', label: '审销退' },
  { key: 'cancel_sales_return', label: '废销退' },
  { key: 'create_stock_count', label: '录盘点' },
  { key: 'submit_stock_count', label: '提盘点' },
  { key: 'review_stock_count', label: '审盘点' },
  { key: 'cancel_stock_count', label: '废盘点' },
  { key: 'create_stock_adjust', label: '录调整' },
  { key: 'submit_stock_adjust', label: '提调整' },
  { key: 'review_stock_adjust', label: '审调整' },
  { key: 'cancel_stock_adjust', label: '废调整' },
  { key: 'manage_master_data', label: '主数据' },
  { key: 'export_reports', label: '导出' },
  { key: 'view_settlement', label: '看结算' },
  { key: 'manage_settlement', label: '管结算' },
  { key: 'view_audit', label: '看审计' },
  { key: 'manage_users', label: '管成员' },
] as const

export function DashboardPage(props: {
  stats: Array<{ label: string; value: string | number; copy: string }>
  trends: DashboardTrendPoint[]
  alerts: DashboardAlert[]
  overview: DashboardOverview | null
  onRefresh: () => void
  canExportReport?: boolean
  onExportReport?: () => void
}) {
  return (
    <section class="space-y-4">
      <div class="grid gap-4 xl:grid-cols-4">
        <For each={props.stats}>
          {(item) => (
            <article class="rounded-2xl border border-white/10 bg-white/5 p-5">
              <div class="text-sm text-white/60">{item.label}</div>
              <div class="mt-3 text-3xl font-semibold">{item.value}</div>
              <p class="mt-3 text-sm leading-6 text-white/60">{item.copy}</p>
            </article>
          )}
        </For>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1.35fr)_420px]">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="text-lg font-semibold">经营趋势</div>
              <div class="text-sm text-white/60">近 14 天净采购、净销售和毛利变化。</div>
            </div>
            <div class="flex flex-wrap gap-2">
              <Show when={props.canExportReport}>
                <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onExportReport}>
                  导出经营报表
                </button>
              </Show>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onRefresh}>
                刷新
              </button>
            </div>
          </div>
          <TrendBars points={props.trends} />
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">预警与待办</div>
          <div class="space-y-2">
            <For each={props.alerts}>
              {(item) => (
                <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                  <div class="flex items-center justify-between gap-2">
                    <div class="font-medium">{item.title}</div>
                    <span class={`rounded-full border px-2 py-1 text-xs ${item.severity === 'warning' ? 'border-amber-400/30 bg-amber-500/15 text-amber-100' : 'border-sky-400/30 bg-sky-500/15 text-sky-100'}`}>
                      {item.type}
                    </span>
                  </div>
                  <div class="mt-1 text-sm text-white/60">{item.message}</div>
                  <div class="mt-2 text-xs text-white/40">{formatDate(item.occurred_at)}</div>
                </div>
              )}
            </For>
            <Show when={props.alerts.length === 0}>
              <div class="text-sm text-white/50">当前没有预警。</div>
            </Show>
          </div>
        </article>
      </div>

      <div class="grid gap-4 xl:grid-cols-2">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">热销商品</div>
          <div class="space-y-2">
            <For each={props.overview?.hot_products || []}>
              {(item) => (
                <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                  <div class="flex items-center justify-between gap-2">
                    <div class="font-medium">{item.product_name}</div>
                    <div class="text-sm text-white/70">销量 {item.sold_qty}</div>
                  </div>
                  <div class="mt-1 text-sm text-white/60">销售额 {formatMoney(item.sales_amount_cents)} · 毛利 {formatMoney(item.gross_profit_cents)}</div>
                </div>
              )}
            </For>
            <Show when={(props.overview?.hot_products || []).length === 0}>
              <div class="text-sm text-white/50">还没有销售数据。</div>
            </Show>
          </div>
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">最近单据</div>
          <div class="space-y-2">
            <For each={props.overview?.recent_documents || []}>
              {(item) => (
                <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                  <div class="flex items-center justify-between gap-2">
                    <div class="font-medium">{item.doc_no}</div>
                    <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(item.status)}`}>{statusLabel(item.status)}</span>
                  </div>
                  <div class="mt-1 text-sm text-white/60">
                    {item.doc_type} · {item.counterparty_name || '未命名对象'}
                  </div>
                  <div class="mt-1 text-xs text-white/40">{formatDate(item.occurred_at)}</div>
                </div>
              )}
            </For>
            <Show when={(props.overview?.recent_documents || []).length === 0}>
              <div class="text-sm text-white/50">还没有单据记录。</div>
            </Show>
          </div>
        </article>
      </div>
    </section>
  )
}

export function ChatPage(props: {
  chat: Array<{ role: 'user' | 'assistant'; text: string }>
  conversationId: string
  draftSummary: { intent: string; slots: Array<[string, unknown]>; lines: Record<string, unknown>[] } | null
  chatInput: string
  onEnsureConversation: () => void
  onCancelConversation: () => void
  onChatInput: (value: string) => void
  onSend: () => void
  onCommit: () => void
  canCommit: boolean
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1.4fr)_420px]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div>
            <div class="text-lg font-semibold">问答录单</div>
            <div class="text-sm text-white/60">支持录单、退货、查库存、查单据和聊天建档。</div>
          </div>
          <div class="flex gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onEnsureConversation}>
              新建会话
            </button>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.conversationId} onClick={props.onCancelConversation}>
              结束会话
            </button>
          </div>
        </div>

        <div class="min-h-[320px] space-y-3 rounded-2xl border border-white/10 bg-black/20 p-4">
          <For each={props.chat}>
            {(item) => (
              <div class={item.role === 'user' ? 'text-right' : 'text-left'}>
                <div class={`inline-block max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-6 ${
                  item.role === 'user'
                    ? 'bg-sky-500/20 text-sky-50'
                    : 'border border-white/10 bg-white/5 text-white'
                }`}>
                  {item.text}
                </div>
              </div>
            )}
          </For>
          <Show when={props.chat.length === 0}>
            <div class="text-sm text-white/50">可以输入“入库 / 出库 / 采购退货 / 销售退货 / 查库存 / 查单据 / 建商品”。</div>
          </Show>
        </div>

        <div class="mt-3 flex gap-2">
          <input
            class="flex-1 rounded-xl border border-white/10 bg-black/20 px-3 py-3 outline-none"
            value={props.chatInput}
            onInput={(e) => props.onChatInput(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') props.onSend()
            }}
            placeholder="例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶"
          />
          <button class="rounded-xl bg-sky-500 px-4 py-3 font-medium text-slate-950" onClick={props.onSend}>
            发送
          </button>
          <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm disabled:opacity-50" disabled={!props.draftSummary || !props.canCommit} onClick={props.onCommit}>
            确认提交
          </button>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="text-lg font-semibold">当前草稿</div>
        <Show
          when={props.draftSummary}
          fallback={<div class="mt-3 text-sm text-white/50">这里会显示当前会话已经补齐的单据信息。</div>}
        >
          {(summary) => (
            <div class="mt-4 space-y-4">
              <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                <div class="text-white/50">意图</div>
                <div class="mt-1 font-medium">{summary().intent || '未识别'}</div>
              </div>
              <Show when={summary().slots.length}>
                <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                  <div class="mb-2 text-white/50">已补齐字段</div>
                  <For each={summary().slots}>
                    {(item) => (
                      <div class="flex items-center justify-between border-t border-white/10 py-2 first:border-0 first:pt-0">
                        <span class="text-white/60">{item[0]}</span>
                        <span>{String(item[1])}</span>
                      </div>
                    )}
                  </For>
                </div>
              </Show>
              <Show when={summary().lines.length}>
                <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                  <div class="mb-2 text-white/50">明细行</div>
                  <For each={summary().lines}>
                    {(line) => (
                      <div class="mb-2 rounded-lg border border-white/10 bg-white/5 p-3 last:mb-0">
                        <div>{String(line.product_name || '-')}</div>
                        <div class="mt-1 text-xs text-white/60">
                          数量：{String(line.qty ?? line.count_qty ?? line.qty_delta ?? '-')}
                          <Show when={line.unit_price_cents != null}>
                            <> · 单价：{formatMoney(Number(line.unit_price_cents || 0))}</>
                          </Show>
                        </div>
                      </div>
                    )}
                  </For>
                </div>
              </Show>
            </div>
          )}
        </Show>
      </article>
    </section>
  )
}

export function PurchasePage(props: {
  purchaseLines: PricedLineDraft[]
  onPurchaseLines: (updater: (items: PricedLineDraft[]) => PricedLineDraft[]) => void
  updatePricedLine: (setter: (value: PricedLineDraft[]) => void, items: PricedLineDraft[], index: number, key: keyof PricedLineDraft, value: string) => void
  purchaseSupplier: string
  onPurchaseSupplier: (value: string) => void
  purchaseRemark: string
  onPurchaseRemark: (value: string) => void
  onCreatePurchaseDraft: () => void
  canCreate: boolean
  canEditPrice: boolean
  canSubmit: boolean
  purchaseDocs: PurchaseInbound[]
  selectedPurchaseId: string
  selectedPurchase: PurchaseInbound | null
  onSelectPurchase: (id: string) => void
  onExportPurchase: (id: string) => void
  onGenerateReturn: (id: string) => void
  onTakeDocumentAction: (kind: 'purchase', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <DocumentSection
      title="采购入库"
      subtitle="先录入采购草稿，再提交审核或直接完成。"
      createLabel="新建采购单"
      canCreate={props.canCreate}
      lines={props.purchaseLines}
      onAddLine={() => props.onPurchaseLines((items) => [...items, emptyPricedLine()])}
      onRemoveLine={(index) => props.onPurchaseLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
      lineEditor={(line, index) => (
        <PricedLineEditor
          line={line}
          unitPriceDisabled={!props.canEditPrice}
          unitPricePlaceholder={props.canEditPrice ? '单价（元）' : '按默认采购价'}
          onChange={(key, value) => props.updatePricedLine(props.onPurchaseLines as any, props.purchaseLines, index, key, value)}
        />
      )}
      form={
        <>
          <Show when={!props.canEditPrice}>
            <div class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">当前角色没有采购改价权限，保存时会按商品默认采购价入单。</div>
          </Show>
          <LabeledField label="供应商">
            <input class="input" value={props.purchaseSupplier} onInput={(e) => props.onPurchaseSupplier(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="备注">
            <input class="input" value={props.purchaseRemark} onInput={(e) => props.onPurchaseRemark(e.currentTarget.value)} />
          </LabeledField>
        </>
      }
      onCreate={props.onCreatePurchaseDraft}
      documents={props.purchaseDocs}
      selectedId={props.selectedPurchaseId}
      selectedDoc={props.selectedPurchase}
      onSelect={props.onSelectPurchase}
      renderDoc={(doc: PurchaseInbound) => {
        const summary = `${doc.supplier_name} · ${formatDate(doc.occurred_at)} · 到期 ${formatDate(doc.due_at)}`
        const lines = (doc.lines || []).map((line: PurchaseInboundLine) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price_cents: line.unit_price_cents,
          note: `税率 ${formatPercentFromBps(line.tax_rate_bps)} · 税额 ${formatMoney(line.line_tax_cents || 0)} · 小计 ${formatMoney(line.line_total_cents || 0)}`,
        }))
        const footer = `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 含税合计 ${formatMoney(doc.amount_total_cents || 0)}`
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            footer={footer}
            printLabel="打印采购单"
            exportLabel="导出采购明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '采购入库单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines: lines.map((line) => ({
                product_name: line.product_name,
                qty: line.qty,
                unit_price: line.unit_price_cents != null ? formatMoney(Number(line.unit_price_cents || 0)) : undefined,
                note: line.note,
              })),
              footer,
            })}
            onExport={() => props.onExportPurchase(doc.id)}
            extraActions={
              doc.status === 'COMPLETED' ? (
                <button class="rounded-xl border border-cyan-400/30 bg-cyan-500/10 px-4 py-2 text-cyan-100" onClick={() => props.onGenerateReturn(doc.id)}>
                  生成采购退货单
                </button>
              ) : null
            }
            onSubmit={() => props.onTakeDocumentAction('purchase', 'submit', doc.id)}
            onApprove={() => props.onTakeDocumentAction('purchase', 'approve', doc.id)}
            onCancel={() => props.onTakeDocumentAction('purchase', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function PurchaseReturnPage(props: {
  purchaseDocs: PurchaseInbound[]
  selectedPurchaseId: string
  onSelectSource: (id: string) => void
  purchaseReturnLines: ReturnLineDraft[]
  onDraftQtyChange: (lineId: string, value: string) => void
  purchaseReturnRemark: string
  onDraftRemarkChange: (value: string) => void
  canCreate: boolean
  canSubmit: boolean
  onCreateDraft: () => void
  purchaseReturnDocs: PurchaseReturn[]
  selectedPurchaseReturnId: string
  selectedPurchaseReturn: PurchaseReturn | null
  onSelectReturn: (id: string) => void
  onExportReturn: (id: string) => void
  onTakeReturnAction: (kind: 'purchase', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <ReturnSection
      title="采购退货"
      subtitle="从已完成的采购单生成退货单，审核后回补供应商应收。"
      sourceTitle="可退原单"
      sourceItems={props.purchaseDocs.filter((item) => item.status === 'COMPLETED')}
      selectedSourceId={props.selectedPurchaseId}
      onSelectSource={props.onSelectSource}
      draftLines={props.purchaseReturnLines}
      onDraftQtyChange={props.onDraftQtyChange}
      draftRemark={props.purchaseReturnRemark}
      onDraftRemarkChange={props.onDraftRemarkChange}
      canCreate={props.canCreate}
      onCreateDraft={props.onCreateDraft}
      returnItems={props.purchaseReturnDocs}
      selectedReturnId={props.selectedPurchaseReturnId}
      onSelectReturn={props.onSelectReturn}
      selectedReturnDoc={props.selectedPurchaseReturn}
      renderReturn={(doc: PurchaseReturn) => {
        const summary = `${doc.supplier_name} · 原单 ${doc.source_doc_no} · ${formatDate(doc.occurred_at)}`
        const lines = (doc.lines || []).map((line: PurchaseReturnLine) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price_cents: line.unit_price_cents,
          note: `税率 ${formatPercentFromBps(line.tax_rate_bps)} · 税额 ${formatMoney(line.line_tax_cents || 0)} · 小计 ${formatMoney(line.line_total_cents || 0)}`,
        }))
        const footer = `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 合计 ${formatMoney(doc.amount_total_cents || 0)} · 到期 ${formatDate(doc.due_at)}`
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            footer={footer}
            printLabel="打印采购退货单"
            exportLabel="导出采购退货明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '采购退货单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines: lines.map((line) => ({
                product_name: line.product_name,
                qty: line.qty,
                unit_price: line.unit_price_cents != null ? formatMoney(Number(line.unit_price_cents || 0)) : undefined,
                note: line.note,
              })),
              footer,
            })}
            onExport={() => props.onExportReturn(doc.id)}
            onSubmit={() => props.onTakeReturnAction('purchase', 'submit', doc.id)}
            onApprove={() => props.onTakeReturnAction('purchase', 'approve', doc.id)}
            onCancel={() => props.onTakeReturnAction('purchase', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function SalesPage(props: {
  salesLines: PricedLineDraft[]
  onSalesLines: (updater: (items: PricedLineDraft[]) => PricedLineDraft[]) => void
  updatePricedLine: (setter: (value: PricedLineDraft[]) => void, items: PricedLineDraft[], index: number, key: keyof PricedLineDraft, value: string) => void
  salesCustomer: string
  onSalesCustomer: (value: string) => void
  salesRemark: string
  onSalesRemark: (value: string) => void
  onCreateSalesDraft: () => void
  canCreate: boolean
  canEditPrice: boolean
  canSubmit: boolean
  salesDocs: SalesOutbound[]
  selectedSalesId: string
  selectedSales: SalesOutbound | null
  onSelectSales: (id: string) => void
  onExportSales: (id: string) => void
  onGenerateReturn: (id: string) => void
  onTakeDocumentAction: (kind: 'sales', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <DocumentSection
      title="销售出库"
      subtitle="销售单审核完成后会真实扣减库存。"
      createLabel="新建销售单"
      canCreate={props.canCreate}
      lines={props.salesLines}
      onAddLine={() => props.onSalesLines((items) => [...items, emptyPricedLine()])}
      onRemoveLine={(index) => props.onSalesLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
      lineEditor={(line, index) => (
        <PricedLineEditor
          line={line}
          unitPriceDisabled={!props.canEditPrice}
          unitPricePlaceholder={props.canEditPrice ? '单价（元）' : '按默认售价'}
          onChange={(key, value) => props.updatePricedLine(props.onSalesLines as any, props.salesLines, index, key, value)}
        />
      )}
      form={
        <>
          <Show when={!props.canEditPrice}>
            <div class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">当前角色没有销售改价权限，保存时会按商品默认售价入单。</div>
          </Show>
          <LabeledField label="客户">
            <input class="input" value={props.salesCustomer} onInput={(e) => props.onSalesCustomer(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="备注">
            <input class="input" value={props.salesRemark} onInput={(e) => props.onSalesRemark(e.currentTarget.value)} />
          </LabeledField>
        </>
      }
      onCreate={props.onCreateSalesDraft}
      documents={props.salesDocs}
      selectedId={props.selectedSalesId}
      selectedDoc={props.selectedSales}
      onSelect={props.onSelectSales}
      renderDoc={(doc: SalesOutbound) => {
        const summary = `${doc.customer_name} · ${formatDate(doc.occurred_at)} · 到期 ${formatDate(doc.due_at)}`
        const lines = (doc.lines || []).map((line: SalesOutboundLine) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price_cents: line.unit_price_cents,
          note: `税率 ${formatPercentFromBps(line.tax_rate_bps)} · 成本 ${formatMoney(line.line_cost_cents || 0)} · 毛利 ${formatMoney(line.line_gross_profit_cents || 0)} · 小计 ${formatMoney(line.line_total_cents || 0)}`,
        }))
        const footer = `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 含税合计 ${formatMoney(doc.amount_total_cents || 0)}`
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            footer={footer}
            printLabel="打印销售单"
            exportLabel="导出销售明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '销售出库单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines: lines.map((line) => ({
                product_name: line.product_name,
                qty: line.qty,
                unit_price: line.unit_price_cents != null ? formatMoney(Number(line.unit_price_cents || 0)) : undefined,
                note: line.note,
              })),
              footer,
            })}
            onExport={() => props.onExportSales(doc.id)}
            extraActions={
              doc.status === 'COMPLETED' ? (
                <button class="rounded-xl border border-cyan-400/30 bg-cyan-500/10 px-4 py-2 text-cyan-100" onClick={() => props.onGenerateReturn(doc.id)}>
                  生成销售退货单
                </button>
              ) : null
            }
            onSubmit={() => props.onTakeDocumentAction('sales', 'submit', doc.id)}
            onApprove={() => props.onTakeDocumentAction('sales', 'approve', doc.id)}
            onCancel={() => props.onTakeDocumentAction('sales', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function SalesReturnPage(props: {
  salesDocs: SalesOutbound[]
  selectedSalesId: string
  onSelectSource: (id: string) => void
  salesReturnLines: ReturnLineDraft[]
  onDraftQtyChange: (lineId: string, value: string) => void
  salesReturnRemark: string
  onDraftRemarkChange: (value: string) => void
  canCreate: boolean
  canSubmit: boolean
  onCreateDraft: () => void
  salesReturnDocs: SalesReturn[]
  selectedSalesReturnId: string
  selectedSalesReturn: SalesReturn | null
  onSelectReturn: (id: string) => void
  onExportReturn: (id: string) => void
  onTakeReturnAction: (kind: 'sales', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <ReturnSection
      title="销售退货"
      subtitle="从已完成的销售单生成退货单，审核后入回库存并形成客户应付。"
      sourceTitle="可退原单"
      sourceItems={props.salesDocs.filter((item) => item.status === 'COMPLETED')}
      selectedSourceId={props.selectedSalesId}
      onSelectSource={props.onSelectSource}
      draftLines={props.salesReturnLines}
      onDraftQtyChange={props.onDraftQtyChange}
      draftRemark={props.salesReturnRemark}
      onDraftRemarkChange={props.onDraftRemarkChange}
      canCreate={props.canCreate}
      onCreateDraft={props.onCreateDraft}
      returnItems={props.salesReturnDocs}
      selectedReturnId={props.selectedSalesReturnId}
      onSelectReturn={props.onSelectReturn}
      selectedReturnDoc={props.selectedSalesReturn}
      renderReturn={(doc: SalesReturn) => {
        const summary = `${doc.customer_name} · 原单 ${doc.source_doc_no} · ${formatDate(doc.occurred_at)}`
        const lines = (doc.lines || []).map((line: SalesReturnLine) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price_cents: line.unit_price_cents,
          note: `税率 ${formatPercentFromBps(line.tax_rate_bps)} · 回补成本 ${formatMoney(line.line_cost_cents || 0)} · 小计 ${formatMoney(line.line_total_cents || 0)}`,
        }))
        const footer = `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 合计 ${formatMoney(doc.amount_total_cents || 0)} · 到期 ${formatDate(doc.due_at)}`
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            footer={footer}
            printLabel="打印销售退货单"
            exportLabel="导出销售退货明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '销售退货单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines: lines.map((line) => ({
                product_name: line.product_name,
                qty: line.qty,
                unit_price: line.unit_price_cents != null ? formatMoney(Number(line.unit_price_cents || 0)) : undefined,
                note: line.note,
              })),
              footer,
            })}
            onExport={() => props.onExportReturn(doc.id)}
            onSubmit={() => props.onTakeReturnAction('sales', 'submit', doc.id)}
            onApprove={() => props.onTakeReturnAction('sales', 'approve', doc.id)}
            onCancel={() => props.onTakeReturnAction('sales', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function CountPage(props: {
  countLines: CountLineDraft[]
  onCountLines: (updater: (items: CountLineDraft[]) => CountLineDraft[]) => void
  updateCountLine: (setter: (value: CountLineDraft[]) => void, items: CountLineDraft[], index: number, value: CountLineDraft) => void
  countRemark: string
  onCountRemark: (value: string) => void
  onCreateCountDraft: () => void
  canCreate: boolean
  canSubmit: boolean
  countDocs: StockCount[]
  selectedCountId: string
  selectedCount: StockCount | null
  onSelectCount: (id: string) => void
  onExportCount: (id: string) => void
  onTakeDocumentAction: (kind: 'count', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <DocumentSection
      title="盘点"
      subtitle="盘点单会把账面库存修正到实际数量。"
      createLabel="新建盘点单"
      canCreate={props.canCreate}
      lines={props.countLines}
      onAddLine={() => props.onCountLines((items) => [...items, emptyCountLine()])}
      onRemoveLine={(index) => props.onCountLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
      lineEditor={(line, index) => (
        <CountLineEditor line={line} onChange={(value) => props.updateCountLine(props.onCountLines as any, props.countLines, index, value)} />
      )}
      form={
        <LabeledField label="备注">
          <input class="input" value={props.countRemark} onInput={(e) => props.onCountRemark(e.currentTarget.value)} />
        </LabeledField>
      }
      onCreate={props.onCreateCountDraft}
      documents={props.countDocs}
      selectedId={props.selectedCountId}
      selectedDoc={props.selectedCount}
      onSelect={props.onSelectCount}
      renderDoc={(doc: StockCount) => {
        const summary = `盘点日期 · ${formatDate(doc.occurred_at)}`
        const lines = (doc.lines || []).map((line: StockCountLine) => ({
          product_name: line.product_name,
          qty: line.count_qty,
          note: `账面 ${line.snapshot_qty ?? 0}，差异 ${line.difference_qty ?? 0}`,
        }))
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            printLabel="打印盘点单"
            exportLabel="导出盘点明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '盘点单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines,
            })}
            onExport={() => props.onExportCount(doc.id)}
            onSubmit={() => props.onTakeDocumentAction('count', 'submit', doc.id)}
            onApprove={() => props.onTakeDocumentAction('count', 'approve', doc.id)}
            onCancel={() => props.onTakeDocumentAction('count', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function AdjustPage(props: {
  adjustLines: AdjustLineDraft[]
  onAdjustLines: (updater: (items: AdjustLineDraft[]) => AdjustLineDraft[]) => void
  updateAdjustLine: (setter: (value: AdjustLineDraft[]) => void, items: AdjustLineDraft[], index: number, value: AdjustLineDraft) => void
  adjustReason: string
  onAdjustReason: (value: string) => void
  adjustRemark: string
  onAdjustRemark: (value: string) => void
  onCreateAdjustDraft: () => void
  canCreate: boolean
  canSubmit: boolean
  adjustDocs: StockAdjust[]
  selectedAdjustId: string
  selectedAdjust: StockAdjust | null
  onSelectAdjust: (id: string) => void
  onExportAdjust: (id: string) => void
  onTakeDocumentAction: (kind: 'adjust', action: 'submit' | 'approve' | 'cancel', id: string) => void
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <DocumentSection
      title="调整"
      subtitle="用于处理报损、报溢和其他库存修正。"
      createLabel="新建调整单"
      canCreate={props.canCreate}
      lines={props.adjustLines}
      onAddLine={() => props.onAdjustLines((items) => [...items, emptyAdjustLine()])}
      onRemoveLine={(index) => props.onAdjustLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
      lineEditor={(line, index) => (
        <AdjustLineEditor line={line} onChange={(value) => props.updateAdjustLine(props.onAdjustLines as any, props.adjustLines, index, value)} />
      )}
      form={
        <>
          <LabeledField label="调整原因">
            <input class="input" value={props.adjustReason} onInput={(e) => props.onAdjustReason(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="备注">
            <input class="input" value={props.adjustRemark} onInput={(e) => props.onAdjustRemark(e.currentTarget.value)} />
          </LabeledField>
        </>
      }
      onCreate={props.onCreateAdjustDraft}
      documents={props.adjustDocs}
      selectedId={props.selectedAdjustId}
      selectedDoc={props.selectedAdjust}
      onSelect={props.onSelectAdjust}
      renderDoc={(doc: StockAdjust) => {
        const summary = `${doc.reason} · ${formatDate(doc.occurred_at)}`
        const lines = (doc.lines || []).map((line: StockAdjustLine) => ({
          product_name: line.product_name,
          qty: line.qty_delta,
        }))
        return (
          <DocumentDetail
            title={doc.no}
            status={doc.status}
            summary={summary}
            lines={lines}
            printLabel="打印调整单"
            exportLabel="导出调整明细"
            onPrint={() => void openDocumentPrintPreview({
              document_type: '调整单',
              document_no: doc.no,
              status_label: statusLabel(doc.status),
              summary,
              lines,
            })}
            onExport={() => props.onExportAdjust(doc.id)}
            onSubmit={() => props.onTakeDocumentAction('adjust', 'submit', doc.id)}
            onApprove={() => props.onTakeDocumentAction('adjust', 'approve', doc.id)}
            onCancel={() => props.onTakeDocumentAction('adjust', 'cancel', doc.id)}
            canSubmit={props.canSubmit}
            canReview={props.canReview}
            canCancel={props.canCancel}
          />
        )
      }}
    />
  )
}

export function SettlementPage(props: {
  receivables: SettlementLedger[]
  payables: SettlementLedger[]
  selectedLedgerId: string
  onSelectLedger: (id: string) => void
  selectedLedger: SettlementLedger | null
  settlementAmount: string
  settlementRemark: string
  settlementAttachments: string
  uploadedSettlementAttachments: Array<{ url: string; name: string; size: number }>
  settlementAttachmentUploading: boolean
  onSettlementAmount: (value: string) => void
  onSettlementRemark: (value: string) => void
  onSettlementAttachments: (value: string) => void
  onUploadSettlementAttachment: (file: File) => void
  onRemoveUploadedSettlementAttachment: (url: string) => void
  onOpenSettlementAttachment: (attachment: string) => void
  canManageSettlement: boolean
  onSaveSettlement: (kind: 'receipt' | 'payment') => void
  onExportReconciliation: (kind: 'customers' | 'suppliers') => void
  ledgerTransactions: SettlementTransaction[]
  customerSummary: CounterpartySummary[]
  supplierSummary: CounterpartySummary[]
}) {
  let settlementUploadInput!: HTMLInputElement
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1.2fr)_420px]">
      <div class="space-y-4">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">应收账款</div>
          <div class="space-y-2">
            <For each={props.receivables}>
              {(item) => (
                <button
                  class={`w-full rounded-xl border px-3 py-3 text-left ${
                    props.selectedLedgerId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                  }`}
                  onClick={() => props.onSelectLedger(item.id)}
                >
                  <div class="flex items-center justify-between">
                    <div class="font-medium">{item.counterparty_name}</div>
                    <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(item.status)}`}>{statusLabel(item.status)}</span>
                  </div>
                  <div class="mt-1 text-sm text-white/60">
                    {item.source_doc_no} · 未结 {formatMoney(item.amount_outstanding_cents)} · 到期 {formatDate(item.due_at)}
                  </div>
                </button>
              )}
            </For>
          </div>
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">应付账款</div>
          <div class="space-y-2">
            <For each={props.payables}>
              {(item) => (
                <button
                  class={`w-full rounded-xl border px-3 py-3 text-left ${
                    props.selectedLedgerId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                  }`}
                  onClick={() => props.onSelectLedger(item.id)}
                >
                  <div class="flex items-center justify-between">
                    <div class="font-medium">{item.counterparty_name}</div>
                    <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(item.status)}`}>{statusLabel(item.status)}</span>
                  </div>
                  <div class="mt-1 text-sm text-white/60">
                    {item.source_doc_no} · 未结 {formatMoney(item.amount_outstanding_cents)} · 到期 {formatDate(item.due_at)}
                  </div>
                </button>
              )}
            </For>
          </div>
        </article>
      </div>

      <div class="space-y-4">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="text-lg font-semibold">账款操作</div>
          <Show
            when={props.selectedLedger}
            fallback={<div class="mt-3 text-sm text-white/50">左侧选择一条应收或应付后，可以查看流水并登记收付款。</div>}
          >
            {(ledger) => (
              <div class="mt-4 space-y-3">
                <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                  <div class="font-medium">{ledger().counterparty_name}</div>
                  <div class="mt-1 text-sm text-white/60">
                    {ledger().source_doc_no} · 未结 {formatMoney(ledger().amount_outstanding_cents)} · 到期 {formatDate(ledger().due_at)}
                  </div>
                </div>
                <LabeledField label="金额（元）">
                  <input class="input" value={props.settlementAmount} onInput={(e) => props.onSettlementAmount(e.currentTarget.value)} />
                </LabeledField>
                <LabeledField label="备注">
                  <input class="input" value={props.settlementRemark} onInput={(e) => props.onSettlementRemark(e.currentTarget.value)} />
                </LabeledField>
                <LabeledField label="凭证附件">
                  <textarea
                    class="input min-h-[96px]"
                    value={props.settlementAttachments}
                    onInput={(e) => props.onSettlementAttachments(e.currentTarget.value)}
                    placeholder="每行一条，可填回单号、文件名或链接"
                  />
                </LabeledField>
                <input
                  ref={settlementUploadInput}
                  class="hidden"
                  type="file"
                  accept=".pdf,.jpg,.jpeg,.png,.webp"
                  aria-label="上传凭证文件"
                  onChange={(e) => {
                    const file = e.currentTarget.files?.[0]
                    if (!file) return
                    props.onUploadSettlementAttachment(file)
                    e.currentTarget.value = ''
                  }}
                />
                <div class="flex flex-wrap items-center gap-2">
                  <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.canManageSettlement || props.settlementAttachmentUploading} onClick={() => settlementUploadInput.click()}>
                    {props.settlementAttachmentUploading ? '上传中...' : '上传图片 / PDF'}
                  </button>
                  <div class="text-xs text-white/45">支持 JPG、PNG、WEBP 和 PDF，单文件不超过 10 MB。</div>
                </div>
                <Show when={props.uploadedSettlementAttachments.length}>
                  <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                    <div class="mb-2 text-sm font-medium">待提交凭证</div>
                    <div class="flex flex-wrap gap-2">
                      <For each={props.uploadedSettlementAttachments}>
                        {(attachment) => (
                          <div class="flex items-center gap-2 rounded-full border border-cyan-400/20 bg-cyan-500/10 px-3 py-1 text-xs text-cyan-50">
                            <button class="hover:underline" onClick={() => props.onOpenSettlementAttachment(attachment.url)}>
                              {attachment.name}
                            </button>
                            <button class="text-cyan-100/70 hover:text-cyan-50" aria-label={`移除 ${attachment.name}`} onClick={() => props.onRemoveUploadedSettlementAttachment(attachment.url)}>
                              移除
                            </button>
                          </div>
                        )}
                      </For>
                    </div>
                  </div>
                </Show>
                <div class="text-xs leading-5 text-white/45">示例：微信回单 20260323 或 https://example.com/receipt</div>
                <div class="flex gap-2">
                  <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canManageSettlement || ledger().direction !== 'RECEIVABLE'} onClick={() => props.onSaveSettlement('receipt')}>
                    登记收款
                  </button>
                  <button class="rounded-xl bg-amber-400 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canManageSettlement || ledger().direction !== 'PAYABLE'} onClick={() => props.onSaveSettlement('payment')}>
                    登记付款
                  </button>
                </div>
                <div class="space-y-2">
                  <div class="text-sm font-medium">流水记录</div>
                  <For each={props.ledgerTransactions}>
                    {(item) => (
                      <div class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                        <div>{item.direction === 'RECEIPT' ? '收款' : '付款'} · {formatMoney(item.amount_cents)}</div>
                        <div class="mt-1 text-white/60">{formatDate(item.occurred_at)} · {item.remark || '无备注'}</div>
                        <Show when={(item.attachments || []).length}>
                          <div class="mt-2 flex flex-wrap gap-2">
                            <For each={item.attachments || []}>
                              {(attachment) => (
                                <Show
                                  when={isInternalSettlementAttachment(attachment)}
                                  fallback={
                                    <Show
                                      when={/^https?:\/\//i.test(attachment)}
                                      fallback={<span class="rounded-full border border-white/10 bg-white/5 px-2 py-1 text-xs text-white/75">{attachment}</span>}
                                    >
                                      <a class="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-1 text-xs text-cyan-100 hover:bg-cyan-500/20" href={attachment} target="_blank" rel="noreferrer">
                                        打开凭证
                                      </a>
                                    </Show>
                                  }
                                >
                                  <button class="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-1 text-xs text-cyan-100 hover:bg-cyan-500/20" onClick={() => props.onOpenSettlementAttachment(attachment)}>
                                    {settlementAttachmentLabel(attachment)}
                                  </button>
                                </Show>
                              )}
                            </For>
                          </div>
                        </Show>
                      </div>
                    )}
                  </For>
                </div>
              </div>
            )}
          </Show>
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-lg font-semibold">对账摘要</div>
            <div class="flex flex-wrap gap-2">
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => props.onExportReconciliation('customers')}>
                导出客户对账单
              </button>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => props.onExportReconciliation('suppliers')}>
                导出供应商对账单
              </button>
            </div>
          </div>
          <div class="mt-3 grid gap-4">
            <SummaryList title="客户" items={props.customerSummary} />
            <SummaryList title="供应商" items={props.supplierSummary} />
          </div>
        </article>
      </div>
    </section>
  )
}

export function AdminConsolePage(props: {
  draft: AdminConsoleSettings
  onTogglePermission: (
    role: keyof AdminConsoleSettings['permissions'],
    key: keyof AdminConsoleSettings['permissions']['owner'],
    value: boolean,
  ) => void
  onAlertToggle: (key: keyof AdminConsoleSettings['alerts'], value: boolean | number) => void
  onSave: () => void
  onReset: () => void
}) {
  return (
    <section class="space-y-4">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="text-lg font-semibold">高级管理控制台</div>
            <div class="text-sm text-white/60">集中管理角色能力边界和预警策略，控制台配置会即时影响工作台权限与 Dashboard 预警。</div>
          </div>
          <div class="flex gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onReset}>
              重置草稿
            </button>
            <button class="rounded-lg bg-emerald-500 px-3 py-2 text-sm font-medium text-slate-950" onClick={props.onSave}>
              保存控制台
            </button>
          </div>
        </div>
        <div class="mt-3 text-xs text-white/45">
          最近更新：{props.draft.updated_at ? `${formatDate(props.draft.updated_at)} · ${props.draft.updated_by || '系统'}` : '尚未保存过'}
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 text-lg font-semibold">角色权限矩阵</div>
        <div class="overflow-x-auto">
          <table class="min-w-full border-separate border-spacing-y-2 text-sm">
            <thead>
              <tr class="text-left text-white/50">
                <th class="px-3 py-2">角色</th>
                <For each={consolePermissionColumns}>
                  {(column) => <th class="px-3 py-2 text-center">{column.label}</th>}
                </For>
              </tr>
            </thead>
            <tbody>
              <For each={roleOptions}>
                {(role) => (
                  <tr class="rounded-xl border border-white/10 bg-black/20">
                    <td class="px-3 py-3 font-medium">{role.label}</td>
                    <For each={consolePermissionColumns}>
                      {(column) => (
                        <td class="px-3 py-3 text-center">
                          <input
                            aria-label={`${role.value}-${column.key}`}
                            type="checkbox"
                            checked={props.draft.permissions[role.value as keyof AdminConsoleSettings['permissions']][column.key]}
                            onChange={(e) => props.onTogglePermission(role.value as keyof AdminConsoleSettings['permissions'], column.key, e.currentTarget.checked)}
                          />
                        </td>
                      )}
                    </For>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 text-lg font-semibold">预警策略</div>
        <div class="grid gap-4 xl:grid-cols-2">
          <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
            <div class="flex items-center justify-between gap-2">
              <span>低库存预警</span>
              <input
                aria-label="low_stock_enabled"
                type="checkbox"
                checked={props.draft.alerts.low_stock_enabled}
                onChange={(e) => props.onAlertToggle('low_stock_enabled', e.currentTarget.checked)}
              />
            </div>
            <div class="mt-2 text-xs text-white/50">关闭后，总览页不再展示低库存预警卡片。</div>
          </label>
          <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
            <div class="flex items-center justify-between gap-2">
              <span>待审核提醒</span>
              <input
                aria-label="pending_review_enabled"
                type="checkbox"
                checked={props.draft.alerts.pending_review_enabled}
                onChange={(e) => props.onAlertToggle('pending_review_enabled', e.currentTarget.checked)}
              />
            </div>
            <div class="mt-2 text-xs text-white/50">关闭后，总览页不再提示待审核单据。</div>
          </label>
          <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
            <div class="flex items-center justify-between gap-2">
              <span>超期未结算提醒</span>
              <input
                aria-label="settlement_overdue_enabled"
                type="checkbox"
                checked={props.draft.alerts.settlement_overdue_enabled}
                onChange={(e) => props.onAlertToggle('settlement_overdue_enabled', e.currentTarget.checked)}
              />
            </div>
            <div class="mt-2 text-xs text-white/50">关闭后，总览页不再提示逾期账款。</div>
          </label>
          <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
            <div class="mb-2">超期宽限天数</div>
            <input
              aria-label="settlement_overdue_grace_days"
              class="input"
              value={String(props.draft.alerts.settlement_overdue_grace_days)}
              onInput={(e) => props.onAlertToggle('settlement_overdue_grace_days', Number(e.currentTarget.value || '0'))}
            />
            <div class="mt-2 text-xs text-white/50">设置为 0 表示到期当天起提醒，设置为 5 表示超期 5 天后才提醒。</div>
          </label>
        </div>
      </article>
    </section>
  )
}

export function InventoryPage(props: {
  inventory: InventoryItem[]
  movements: StockMovement[]
  onRefresh: () => void
  onExportInventory: () => void
  onExportMovements: () => void
  movementLabel: (type: string) => string
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div>
            <div class="text-lg font-semibold">库存汇总</div>
            <div class="text-sm text-white/60">按商品查看当前账面库存。</div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onExportInventory}>
              导出库存汇总
            </button>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onRefresh}>
              刷新
            </button>
          </div>
        </div>
        <div class="space-y-2">
          <For each={props.inventory}>
            {(item) => (
              <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                <div class="font-medium">{item.product_name}</div>
                <div class="mt-1 text-sm text-white/60">库存数量：{item.on_hand_qty}</div>
              </div>
            )}
          </For>
          <Show when={props.inventory.length === 0}>
            <div class="text-sm text-white/50">还没有库存记录。</div>
          </Show>
        </div>
      </article>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div>
            <div class="text-lg font-semibold">库存流水</div>
            <div class="text-sm text-white/60">所有库存变化都以流水为准。</div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onExportMovements}>
              导出库存流水
            </button>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onRefresh}>
              刷新
            </button>
          </div>
        </div>
        <div class="space-y-2">
          <For each={props.movements}>
            {(item) => (
              <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                <div class="flex items-center justify-between gap-2">
                  <div class="font-medium">{props.movementLabel(item.movement_type)}</div>
                  <div class="text-sm">{item.qty_delta > 0 ? `+${item.qty_delta}` : item.qty_delta}</div>
                </div>
                <div class="mt-1 text-xs text-white/60">
                  单据 {item.doc_no} · {item.product_id} · {formatDate(item.occurred_at)}
                </div>
              </div>
            )}
          </For>
          <Show when={props.movements.length === 0}>
            <div class="text-sm text-white/50">还没有库存流水。</div>
          </Show>
        </div>
      </article>
    </section>
  )
}

export function MasterDataPage(props: {
  masterTab: MasterTabKey
  onMasterTab: (value: MasterTabKey) => void
  warehouses: WarehouseRecord[]
  products: ProductRecord[]
  suppliers: PartyRecord[]
  customers: PartyRecord[]
  latestImportReport: LatestImportReport | null
  onDownloadImportFailures: () => void
  canManageMasterData: boolean
  productForm: ProductForm
  onProductForm: (updater: (value: ProductForm) => ProductForm) => void
  onSaveProduct: () => void
  onImportProducts: (file: File, source?: ImportTriggerSource) => void
  onDownloadProductTemplate: () => void
  onResetProduct: () => void
  onEditProduct: (item: ProductRecord) => void
  supplierForm: PartyForm
  onSupplierForm: (value: PartyForm) => void
  onSaveSupplier: () => void
  onImportSuppliers: (file: File, source?: ImportTriggerSource) => void
  onDownloadSupplierTemplate: () => void
  onResetSupplier: () => void
  onEditSupplier: (item: PartyRecord) => void
  customerForm: PartyForm
  onCustomerForm: (value: PartyForm) => void
  onSaveCustomer: () => void
  onImportCustomers: (file: File, source?: ImportTriggerSource) => void
  onDownloadCustomerTemplate: () => void
  onResetCustomer: () => void
  onEditCustomer: (item: PartyRecord) => void
}) {
  let productImportInput!: HTMLInputElement
  let supplierImportInput!: HTMLInputElement
  let customerImportInput!: HTMLInputElement
  let repairImportInput!: HTMLInputElement
  const visibleImportReport = () => (props.latestImportReport?.kind === props.masterTab ? props.latestImportReport : null)

  return (
    <section class="space-y-4">
      <div class="flex flex-wrap gap-2">
        <For each={[
          { key: 'products' as MasterTabKey, label: '商品' },
          { key: 'suppliers' as MasterTabKey, label: '供应商' },
          { key: 'customers' as MasterTabKey, label: '客户' },
        ]}>
          {(item) => (
            <button
              class={`rounded-xl px-4 py-2 text-sm ${
                props.masterTab === item.key
                  ? 'bg-white text-slate-950'
                  : 'border border-white/10 bg-white/5 text-white/75 hover:bg-white/10'
              }`}
              onClick={() => props.onMasterTab(item.key)}
            >
              {item.label}
            </button>
          )}
        </For>
      </div>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="grid gap-3 text-sm text-white/60 xl:grid-cols-3">
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">仓库：{props.warehouses.map((item) => item.name).join('，') || '默认仓'}</div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">商品：{props.products.length} 个</div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">客户 / 供应商：{props.customers.length} / {props.suppliers.length}</div>
        </div>
      </article>

      <Show when={visibleImportReport()}>
        {(report) => (
          <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
            <Show when={report().mode === 'repair'}>
              <div class="mb-3 rounded-xl border border-cyan-400/20 bg-cyan-500/10 p-3 text-sm text-cyan-50">
                <div class="font-medium">修复导入助手</div>
                <div class="mt-1">第 {report().repairRound} 轮修复导入 · 来源 {report().sourceFileName || '修复模板'}</div>
                <Show when={report().previousFailedCount > 0}>
                  <div class="mt-1 text-xs text-cyan-100/75">上一轮失败 {report().previousFailedCount} 条，本轮仍失败 {report().summary.failed_count} 条。</div>
                </Show>
              </div>
            </Show>
            <Show when={report().mode === 'initial' && report().summary.failed_count > 0}>
              <div class="mb-3 rounded-xl border border-amber-400/20 bg-amber-500/10 p-3 text-sm text-amber-100">
                下载修复模板后，可直接从这里继续导入，系统会自动识别修复轮次。
              </div>
            </Show>
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
              <div>
                <div class="text-lg font-semibold">最近导入结果</div>
                <div class="text-sm text-white/60">
                  新增 {report().summary.created_count} 条 · 更新 {report().summary.updated_count} 条 · 失败 {report().summary.failed_count} 条 · 跳过 {report().summary.skipped_count} 条
                </div>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <Show when={report().summary.failed_count > 0}>
                  <>
                    <input
                      ref={repairImportInput}
                      class="hidden"
                      type="file"
                      accept=".csv,.xlsx"
                      aria-label="重新导入修复文件"
                      onChange={(e) => {
                        const file = e.currentTarget.files?.[0]
                        if (!file) return
                        if (report().kind === 'products') {
                          props.onImportProducts(file, 'repair-input')
                        } else if (report().kind === 'suppliers') {
                          props.onImportSuppliers(file, 'repair-input')
                        } else {
                          props.onImportCustomers(file, 'repair-input')
                        }
                        e.currentTarget.value = ''
                      }}
                    />
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onDownloadImportFailures}>
                      下载修复模板
                    </button>
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => repairImportInput.click()}>
                      重新导入修复文件
                    </button>
                  </>
                </Show>
                <div class="text-sm text-white/50">共 {report().summary.total_rows} 行</div>
              </div>
            </div>
            <div class="space-y-2">
              <For each={report().summary.items}>
                {(item) => (
                  <div class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                    <div class="font-medium">
                      第 {item.row_no} 行 · {item.action === 'CREATED' ? '新增' : item.action === 'UPDATED' ? '更新' : item.action === 'FAILED' ? '失败' : '跳过'}
                      <Show when={item.name}>
                        <> · {item.name}</>
                      </Show>
                    </div>
                    <div class="mt-1 text-white/60">{item.message}</div>
                  </div>
                )}
              </For>
            </div>
          </article>
        )}
      </Show>

      <Show when={props.masterTab === 'products'}>
        <MasterDataPanel
          title="商品主数据"
          description="维护商品编码、价格、税率和低库存阈值，支持 .csv / .xlsx 导入。"
          canManage={props.canManageMasterData}
          form={
            <div class="grid gap-3 xl:grid-cols-2">
              <LabeledField label="商品名称">
                <input class="input" value={props.productForm.name} onInput={(e) => props.onProductForm((item) => ({ ...item, name: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="SKU 编码">
                <input class="input" value={props.productForm.sku_code} onInput={(e) => props.onProductForm((item) => ({ ...item, sku_code: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="条码">
                <input class="input" value={props.productForm.barcode} onInput={(e) => props.onProductForm((item) => ({ ...item, barcode: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="分类">
                <input class="input" value={props.productForm.category_name} onInput={(e) => props.onProductForm((item) => ({ ...item, category_name: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="单位">
                <input class="input" value={props.productForm.unit_name} onInput={(e) => props.onProductForm((item) => ({ ...item, unit_name: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="低库存阈值">
                <input class="input" value={props.productForm.low_stock_threshold} onInput={(e) => props.onProductForm((item) => ({ ...item, low_stock_threshold: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="默认采购价（元）">
                <input class="input" value={props.productForm.default_purchase_price} onInput={(e) => props.onProductForm((item) => ({ ...item, default_purchase_price: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="默认销售价（元）">
                <input class="input" value={props.productForm.default_sale_price} onInput={(e) => props.onProductForm((item) => ({ ...item, default_sale_price: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="默认税率（%）">
                <input class="input" value={props.productForm.default_tax_rate} onInput={(e) => props.onProductForm((item) => ({ ...item, default_tax_rate: e.currentTarget.value }))} />
              </LabeledField>
              <LabeledField label="状态">
                <select class="input" value={props.productForm.status} onChange={(e) => props.onProductForm((item) => ({ ...item, status: e.currentTarget.value }))}>
                  <option value="active">active</option>
                  <option value="inactive">inactive</option>
                </select>
              </LabeledField>
            </div>
          }
          onSave={props.onSaveProduct}
          extraActions={
            <>
              <input
                ref={productImportInput}
                class="hidden"
                type="file"
                accept=".csv,.xlsx"
                aria-label="导入商品文件"
                onChange={(e) => {
                  const file = e.currentTarget.files?.[0]
                  if (file) {
                    props.onImportProducts(file, 'standard')
                    e.currentTarget.value = ''
                  }
                }}
              />
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.canManageMasterData} onClick={() => productImportInput.click()}>
                导入商品
              </button>
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onDownloadProductTemplate}>
                下载商品模板
              </button>
            </>
          }
          onReset={props.onResetProduct}
          items={props.products.map((item) => ({
            id: item.id,
            title: item.name,
            subtitle: `${item.sku_code || '未设编码'} · ${item.category_name || '未分类'} · 阈值 ${item.low_stock_threshold || 0}`,
            meta: `采购 ${formatMoney(item.default_purchase_price_cents)} · 销售 ${formatMoney(item.default_sale_price_cents)}`,
            onEdit: () => props.onEditProduct(item),
          }))}
        />
      </Show>

      <Show when={props.masterTab === 'suppliers'}>
        <MasterDataPanel
          title="供应商主数据"
          description="维护联系人、账期和基础开票信息，支持 `.csv` / `.xlsx` 导入。"
          canManage={props.canManageMasterData}
          form={<PartyFormFields value={props.supplierForm} onChange={props.onSupplierForm} />}
          onSave={props.onSaveSupplier}
          extraActions={
            <>
              <input
                ref={supplierImportInput}
                class="hidden"
                type="file"
                accept=".csv,.xlsx"
                aria-label="导入供应商文件"
                onChange={(e) => {
                  const file = e.currentTarget.files?.[0]
                  if (file) {
                    props.onImportSuppliers(file, 'standard')
                    e.currentTarget.value = ''
                  }
                }}
              />
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.canManageMasterData} onClick={() => supplierImportInput.click()}>
                导入供应商
              </button>
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onDownloadSupplierTemplate}>
                下载供应商模板
              </button>
            </>
          }
          onReset={props.onResetSupplier}
          items={props.suppliers.map((item) => ({
            id: item.id,
            title: item.name,
            subtitle: `${item.contact_name || '未设置联系人'} · ${item.phone || '未设置电话'}`,
            meta: `账期 ${item.payment_term_days || 0} 天 · ${item.tax_no || '未设置税号'}`,
            onEdit: () => props.onEditSupplier(item),
          }))}
        />
      </Show>

      <Show when={props.masterTab === 'customers'}>
        <MasterDataPanel
          title="客户主数据"
          description="维护结算账期、联系人和基础对账信息，支持 `.csv` / `.xlsx` 导入。"
          canManage={props.canManageMasterData}
          form={<PartyFormFields value={props.customerForm} onChange={props.onCustomerForm} />}
          onSave={props.onSaveCustomer}
          extraActions={
            <>
              <input
                ref={customerImportInput}
                class="hidden"
                type="file"
                accept=".csv,.xlsx"
                aria-label="导入客户文件"
                onChange={(e) => {
                  const file = e.currentTarget.files?.[0]
                  if (file) {
                    props.onImportCustomers(file, 'standard')
                    e.currentTarget.value = ''
                  }
                }}
              />
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.canManageMasterData} onClick={() => customerImportInput.click()}>
                导入客户
              </button>
              <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onDownloadCustomerTemplate}>
                下载客户模板
              </button>
            </>
          }
          onReset={props.onResetCustomer}
          items={props.customers.map((item) => ({
            id: item.id,
            title: item.name,
            subtitle: `${item.contact_name || '未设置联系人'} · ${item.phone || '未设置电话'}`,
            meta: `账期 ${item.payment_term_days || 0} 天 · ${item.tax_no || '未设置税号'}`,
            onEdit: () => props.onEditCustomer(item),
          }))}
        />
      </Show>
    </section>
  )
}

export function TeamPage(props: {
  users: User[]
  currentUserId: string
  canManageUsers: boolean
  inviteEmail: string
  inviteNickname: string
  invitePassword: string
  inviteRole: string
  onInviteEmail: (value: string) => void
  onInviteNickname: (value: string) => void
  onInvitePassword: (value: string) => void
  onInviteRole: (value: string) => void
  onInviteUser: () => void
  passwordDrafts: Record<string, string>
  onPasswordDraft: (userId: string, value: string) => void
  onRefresh: () => void
  onSaveUserRole: (userId: string, role: string) => void
  onSaveUserStatus: (userId: string, status: string) => void
  onResetUserPassword: (userId: string) => void
}) {
  return (
    <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="text-lg font-semibold">成员与权限</div>
          <div class="text-sm text-white/60">当前版本支持创建成员、调整角色，以及启用或停用账号。</div>
        </div>
        <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onRefresh}>
          刷新
        </button>
      </div>
      <div class="mb-4 rounded-2xl border border-white/10 bg-black/20 p-4">
        <div class="mb-3 text-sm font-medium text-white/70">邀请成员</div>
        <div class="grid gap-3 xl:grid-cols-4">
          <LabeledField label="邮箱">
            <input class="input" value={props.inviteEmail} onInput={(e) => props.onInviteEmail(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="昵称">
            <input class="input" value={props.inviteNickname} onInput={(e) => props.onInviteNickname(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="临时密码">
            <input class="input" type="password" value={props.invitePassword} onInput={(e) => props.onInvitePassword(e.currentTarget.value)} />
          </LabeledField>
          <LabeledField label="角色">
            <select aria-label="邀请角色" class="input" value={props.inviteRole} onChange={(e) => props.onInviteRole(e.currentTarget.value)}>
              <For each={roleOptions}>
                {(option) => <option value={option.value}>{option.label}</option>}
              </For>
            </select>
          </LabeledField>
        </div>
        <div class="mt-3">
          <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canManageUsers} onClick={props.onInviteUser}>
            邀请成员
          </button>
        </div>
      </div>
      <div class="space-y-2">
        <For each={props.users}>
          {(user) => (
            <div class="flex flex-col gap-3 rounded-xl border border-white/10 bg-black/20 p-4 xl:flex-row xl:items-center">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <div class="font-medium">{user.nickname}</div>
                  <span class={`rounded-full border px-2 py-1 text-xs ${accountStatusBadgeColor(user.status)}`}>{accountStatusLabel(user.status)}</span>
                </div>
                <div class="text-sm text-white/60">{user.email}</div>
              </div>
              <div class="text-sm text-white/60">{formatDate(user.created_at)}</div>
              <div class="flex flex-wrap items-center gap-2">
                <input
                  class="rounded-xl border border-white/10 bg-[#0b1220] px-3 py-2 text-sm"
                  aria-label={`${user.email} 新密码`}
                  type="password"
                  value={props.passwordDrafts[user.id] || ''}
                  onInput={(e) => props.onPasswordDraft(user.id, e.currentTarget.value)}
                />
                <select
                  class="rounded-xl border border-white/10 bg-[#0b1220] px-3 py-2"
                  aria-label={`${user.email} 角色`}
                  value={user.role}
                  disabled={!props.canManageUsers}
                  onChange={(e) => props.onSaveUserRole(user.id, e.currentTarget.value)}
                >
                  <For each={roleOptions}>
                    {(option) => <option value={option.value}>{option.label}</option>}
                  </For>
                </select>
                <button
                  class="rounded-xl border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50"
                  aria-label={`${user.email} 重置密码`}
                  disabled={!props.canManageUsers}
                  onClick={() => props.onResetUserPassword(user.id)}
                >
                  重置密码
                </button>
                <button
                  class="rounded-xl border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50"
                  aria-label={`${user.email} ${user.status === 'inactive' ? '启用账号' : '停用账号'}`}
                  disabled={!props.canManageUsers || props.currentUserId === user.id}
                  onClick={() => props.onSaveUserStatus(user.id, user.status === 'inactive' ? 'active' : 'inactive')}
                >
                  {user.status === 'inactive' ? '启用账号' : '停用账号'}
                </button>
              </div>
            </div>
          )}
        </For>
      </div>
    </section>
  )
}

export function AuditPage(props: { auditLogs: AuditLog[]; onRefresh: () => void }) {
  return (
    <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="text-lg font-semibold">操作记录</div>
          <div class="text-sm text-white/60">查看创建、提交、审核、作废和收付款等关键动作。</div>
        </div>
        <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={props.onRefresh}>
          刷新
        </button>
      </div>
      <div class="space-y-2">
        <For each={props.auditLogs}>
          {(log) => (
            <div class="rounded-xl border border-white/10 bg-black/20 p-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="font-medium">{auditActionLabel(log.action)}</div>
                <div class="text-sm text-white/60">{formatDate(log.created_at)}</div>
              </div>
              <div class="mt-1 text-sm text-white/60">
                {auditTargetLabel(log)}
              </div>
              <div class="mt-2 text-sm text-white/45">
                {auditSummary(log)}
              </div>
            </div>
          )}
        </For>
      </div>
    </section>
  )
}
