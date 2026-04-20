// @ts-nocheck
import { defineComponent } from 'vue'

import { badgeColor, formatDate, formatMoney, shouldDisplayDocumentDueAt, statusLabel } from '../../src/workspace/helpers'
import { openDocumentPrintPreview } from '../../src/workspace/print'

const detailButtonClass = '!ml-0 !h-auto !justify-start w-full !rounded-2xl !border-slate-700/50 !bg-slate-950/40 !px-4 !py-3 text-left'
const chatQuickCommands = ['入库', '出库', '采购退货', '销售退货', '查库存 可乐', '建商品 燕麦奶']

function documentCountByStatus(items, status) {
  return (items || []).filter((item) => item.status === status).length
}

function filledLineCount(lines) {
  return (lines || []).filter((line) => String(line.product_name || '').trim()).length
}

function documentMetaSummary(counterpartyName, occurredAt, dueAt, status) {
  const parts = [counterpartyName, formatDate(occurredAt)]
  if (shouldDisplayDocumentDueAt(status)) {
    parts.push(`到期 ${formatDate(dueAt)}`)
  }
  return parts.join(' · ')
}

export const PurchasePage = defineComponent({
  name: 'PurchasePage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">草稿行数</div>
          <div class="cp-mini-value">{{ filledLineCount(app.purchaseLines) }}</div>
          <div class="cp-mini-copy">当前采购草稿里已经录入商品名称的行数。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">采购单数</div>
          <div class="cp-mini-value">{{ app.purchaseDocs.length }}</div>
          <div class="cp-mini-copy">当前列表里已加载的采购入库单数量。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">待审核</div>
          <div class="cp-mini-value">{{ documentCountByStatus(app.purchaseDocs, 'PENDING_REVIEW') }}</div>
          <div class="cp-mini-copy">等待审核通过后才会形成库存和应付台账。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">已完成</div>
          <div class="cp-mini-value">{{ documentCountByStatus(app.purchaseDocs, 'COMPLETED') }}</div>
          <div class="cp-mini-copy">已完成单据可直接用于生成采购退货单。</div>
        </div>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">采购入库</div>
            <div class="text-sm text-slate-400">先录入采购草稿，再提交审核或直接完成。</div>
          </div>
          <div class="space-y-3">
            <el-input v-model="app.purchaseSupplier" aria-label="供应商" placeholder="供应商" />
            <el-input v-model="app.purchaseRemark" aria-label="备注" placeholder="备注" />
            <div class="space-y-2">
              <div v-for="(line, index) in app.purchaseLines" :key="index" class="cp-surface-card grid gap-2 rounded-2xl p-3 xl:grid-cols-3">
                <el-input :model-value="line.product_name" placeholder="商品名称" @input="app.updatePurchaseLine(index, 'product_name', $event)" />
                <el-input :model-value="line.qty" placeholder="数量" @input="app.updatePurchaseLine(index, 'qty', $event)" />
                <el-input :model-value="line.unit_price" :placeholder="app.canEditPurchasePrice ? '单价（元）' : '按默认采购价'" :disabled="!app.canEditPurchasePrice" @input="app.updatePurchaseLine(index, 'unit_price', $event)" />
              </div>
            </div>
            <el-alert v-if="!app.canEditPurchasePrice" type="warning" :closable="false" show-icon title="当前角色没有采购改价权限，保存时会按商品默认采购价入单。" />
            <div class="flex flex-wrap gap-2">
              <el-button plain @click="app.addPurchaseLine">再加一行</el-button>
              <el-button v-if="app.canCreatePurchaseInbound" type="primary" @click="app.createPurchaseDraft">新建采购单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">单据列表</div>
            <div class="text-sm text-slate-400">{{ app.purchaseDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.purchaseDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedPurchaseId === item.id ? 'primary' : 'default'"
                :plain="app.selectedPurchaseId !== item.id"
                @click="app.selectPurchase(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
              <el-empty v-if="app.purchaseDocs.length === 0" description="还没有单据。" />
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedPurchase">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedPurchase.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedPurchase.status)">{{ statusLabel(app.selectedPurchase.status) }}</el-tag>
                      <span>{{ documentMetaSummary(app.selectedPurchase.supplier_name, app.selectedPurchase.occurred_at, app.selectedPurchase.due_at, app.selectedPurchase.status) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedPurchase.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                    </div>
                  </div>
                  <div class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm text-slate-300">
                    未税 {{ formatMoney(app.selectedPurchase.amount_excl_tax_cents || 0) }} · 税额 {{ formatMoney(app.selectedPurchase.amount_tax_cents || 0) }} · 含税合计 {{ formatMoney(app.selectedPurchase.amount_total_cents || 0) }}
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <el-button plain @click="printPurchase(app.selectedPurchase)">打印采购单</el-button>
                    <el-button plain @click="app.exportPurchaseDetail(app.selectedPurchase.id)">导出采购明细</el-button>
                    <el-button v-if="app.selectedPurchase.status === 'DRAFT' && app.canSubmitPurchaseInbound" type="primary" @click="app.takePurchaseAction('submit', app.selectedPurchase.id)">提交审核</el-button>
                    <el-button v-if="app.selectedPurchase.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewPurchaseInbound" @click="app.takePurchaseAction('approve', app.selectedPurchase.id)">审核通过</el-button>
                    <el-button v-if="app.selectedPurchase.status !== 'COMPLETED' && app.selectedPurchase.status !== 'CANCELED' && app.canCancelPurchaseInbound" type="danger" plain @click="app.takePurchaseAction('cancel', app.selectedPurchase.id)">作废</el-button>
                    <el-button v-if="app.selectedPurchase.status === 'COMPLETED'" type="info" plain @click="app.openPurchaseReturnFromPurchase(app.selectedPurchase.id)">生成采购退货单</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张单据后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
      </div>
    </section>
  `,
  setup() {
    function printPurchase(doc) {
      openDocumentPrintPreview({
        document_type: '采购入库单',
        document_no: doc.no,
        status_label: statusLabel(doc.status),
        summary: documentMetaSummary(doc.supplier_name, doc.occurred_at, doc.due_at, doc.status),
        lines: (doc.lines || []).map((line) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price: formatMoney(line.unit_price_cents || 0),
        })),
        footer: `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 含税合计 ${formatMoney(doc.amount_total_cents || 0)}`,
      })
    }
    return { badgeColor, detailButtonClass, documentCountByStatus, documentMetaSummary, filledLineCount, formatMoney, formatDate, statusLabel, printPurchase }
  },
})

export const SalesPage = defineComponent({
  name: 'SalesPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">草稿行数</div>
          <div class="cp-mini-value">{{ filledLineCount(app.salesLines) }}</div>
          <div class="cp-mini-copy">当前销售草稿里已经录入商品名称的行数。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">销售单数</div>
          <div class="cp-mini-value">{{ app.salesDocs.length }}</div>
          <div class="cp-mini-copy">当前列表里已加载的销售出库单数量。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">待审核</div>
          <div class="cp-mini-value">{{ documentCountByStatus(app.salesDocs, 'PENDING_REVIEW') }}</div>
          <div class="cp-mini-copy">待审核销售单还未真实扣减库存。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">已完成</div>
          <div class="cp-mini-value">{{ documentCountByStatus(app.salesDocs, 'COMPLETED') }}</div>
          <div class="cp-mini-copy">已完成单据可直接进入销售退货链路。</div>
        </div>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">销售出库</div>
            <div class="text-sm text-slate-400">销售单审核完成后会真实扣减库存。</div>
          </div>
          <div class="space-y-3">
            <el-input v-model="app.salesCustomer" aria-label="客户" placeholder="客户" />
            <el-input v-model="app.salesRemark" aria-label="备注" placeholder="备注" />
            <div class="space-y-2">
              <div v-for="(line, index) in app.salesLines" :key="index" class="cp-surface-card grid gap-2 rounded-2xl p-3 xl:grid-cols-3">
                <el-input :model-value="line.product_name" placeholder="商品名称" @input="app.updateSalesLine(index, 'product_name', $event)" />
                <el-input :model-value="line.qty" placeholder="数量" @input="app.updateSalesLine(index, 'qty', $event)" />
                <el-input :model-value="line.unit_price" :placeholder="app.canEditSalesPrice ? '单价（元）' : '按默认售价'" :disabled="!app.canEditSalesPrice" @input="app.updateSalesLine(index, 'unit_price', $event)" />
              </div>
            </div>
            <el-alert v-if="!app.canEditSalesPrice" type="warning" :closable="false" show-icon title="当前角色没有销售改价权限，保存时会按商品默认售价入单。" />
            <div class="flex flex-wrap gap-2">
              <el-button plain @click="app.addSalesLine">再加一行</el-button>
              <el-button v-if="app.canCreateSalesOutbound" type="primary" @click="app.createSalesDraft">新建销售单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">单据列表</div>
            <div class="text-sm text-slate-400">{{ app.salesDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.salesDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedSalesId === item.id ? 'primary' : 'default'"
                :plain="app.selectedSalesId !== item.id"
                @click="app.selectSales(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
              <el-empty v-if="app.salesDocs.length === 0" description="还没有单据。" />
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedSales">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedSales.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedSales.status)">{{ statusLabel(app.selectedSales.status) }}</el-tag>
                      <span>{{ documentMetaSummary(app.selectedSales.customer_name, app.selectedSales.occurred_at, app.selectedSales.due_at, app.selectedSales.status) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedSales.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                    </div>
                  </div>
                  <div class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm text-slate-300">
                    未税 {{ formatMoney(app.selectedSales.amount_excl_tax_cents || 0) }} · 税额 {{ formatMoney(app.selectedSales.amount_tax_cents || 0) }} · 含税合计 {{ formatMoney(app.selectedSales.amount_total_cents || 0) }}
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <el-button v-if="app.selectedSales.status === 'DRAFT' && app.canSubmitSalesOutbound" type="primary" @click="app.takeSalesAction('submit', app.selectedSales.id)">提交审核</el-button>
                    <el-button v-if="app.selectedSales.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewSalesOutbound" @click="app.takeSalesAction('approve', app.selectedSales.id)">审核通过</el-button>
                    <el-button v-if="app.selectedSales.status !== 'COMPLETED' && app.selectedSales.status !== 'CANCELED' && app.canCancelSalesOutbound" type="danger" plain @click="app.takeSalesAction('cancel', app.selectedSales.id)">作废</el-button>
                    <el-button v-if="app.selectedSales.status === 'COMPLETED'" type="info" plain @click="app.openSalesReturnFromSales(app.selectedSales.id)">生成销售退货单</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张单据后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
      </div>
    </section>
  `,
  setup() {
    return { badgeColor, detailButtonClass, documentCountByStatus, documentMetaSummary, filledLineCount, formatMoney, formatDate, statusLabel }
  },
})

export const ChatPage = defineComponent({
  name: 'ChatPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-3">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">会话状态</div>
          <div class="cp-mini-value">{{ app.conversationId ? '进行中' : '未开始' }}</div>
          <div class="cp-mini-copy">创建会话后，问答录单会持续维护当前草稿。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">消息条数</div>
          <div class="cp-mini-value">{{ app.chat.length }}</div>
          <div class="cp-mini-copy">当前会话里已经生成的用户和助手消息条数。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">草稿状态</div>
          <div class="cp-mini-value">{{ app.canCommitConversation ? '可提交' : '待补齐' }}</div>
          <div class="cp-mini-copy">右侧草稿区会实时显示当前已经补齐的槽位与明细行。</div>
        </div>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1.4fr)_420px]">
        <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="cp-section-title">问答录单</div>
              <div class="text-sm text-slate-400">支持录单、退货、查库存、查单据和聊天建档。</div>
            </div>
            <div class="flex gap-2">
              <el-button plain @click="app.ensureConversation">新建会话</el-button>
              <el-button plain :disabled="!app.conversationId" @click="app.cancelChatConversation">结束会话</el-button>
            </div>
          </div>
          <div class="mb-3 flex flex-wrap gap-2">
            <el-tag v-for="item in chatQuickCommands" :key="item" effect="plain" type="primary">{{ item }}</el-tag>
          </div>
          <div class="cp-surface-card min-h-[320px] space-y-3 rounded-2xl p-4">
            <div v-for="(item, index) in app.chat" :key="index" :class="item.role === 'user' ? 'text-right' : 'text-left'">
              <div class="cp-chat-bubble inline-block max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-6" :class="item.role === 'user' ? 'cp-chat-bubble--user' : 'cp-chat-bubble--assistant'">
                {{ item.text }}
              </div>
            </div>
            <div v-if="app.chat.length === 0" class="text-sm text-slate-500">可以输入“入库 / 出库 / 采购退货 / 销售退货 / 查库存 / 查单据 / 建商品”。</div>
          </div>
          <div class="mt-3 flex gap-2">
            <el-input
              :model-value="app.chatInput"
              class="flex-1"
              placeholder="例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶"
              @input="app.chatInput = $event"
              @keydown.enter.prevent="app.sendChatMessage"
            />
            <el-button type="primary" @click="app.sendChatMessage">发送</el-button>
            <el-button plain :disabled="!app.canCommitConversation" @click="app.commitChat">确认提交</el-button>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="cp-section-title">当前草稿</div>
          <template v-if="app.draftSummary">
            <div class="mt-4 space-y-4">
              <div class="cp-surface-card rounded-2xl p-4 text-sm">
                <div class="text-slate-500">意图</div>
                <div class="mt-1 font-medium">{{ app.draftSummary.intent || '未识别' }}</div>
              </div>
              <div v-if="app.draftSummary.slots.length" class="cp-surface-card rounded-2xl p-4 text-sm">
                <div class="mb-2 text-slate-500">已补齐字段</div>
                <div v-for="item in app.draftSummary.slots" :key="item[0]" class="flex items-center justify-between border-t border-slate-700/50 py-2 first:border-0 first:pt-0">
                  <span class="text-slate-400">{{ item[0] }}</span>
                  <span>{{ String(item[1]) }}</span>
                </div>
              </div>
              <div v-if="app.draftSummary.lines.length" class="cp-surface-card rounded-2xl p-4 text-sm">
                <div class="mb-2 text-slate-500">明细行</div>
                <div v-for="(line, index) in app.draftSummary.lines" :key="index" class="cp-surface-card cp-surface-card--deep mb-2 rounded-xl p-3 last:mb-0">
                  <div>{{ String(line.product_name || '-') }}</div>
                  <div class="mt-1 text-xs text-slate-400">
                    数量：{{ String(line.qty ?? line.count_qty ?? line.qty_delta ?? '-') }}
                    <template v-if="line.unit_price_cents != null"> · 单价：{{ formatMoney(Number(line.unit_price_cents || 0)) }}</template>
                  </div>
                </div>
              </div>
            </div>
          </template>
          <el-empty v-else class="mt-3" description="这里会显示当前会话已经补齐的单据信息。" />
        </el-card>
      </article>
      </div>
    </section>
  `,
  setup() {
    return { chatQuickCommands, formatMoney }
  },
})

export const PurchaseReturnPage = defineComponent({
  name: 'PurchaseReturnPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">采购退货</div>
            <div class="text-sm text-slate-400">从已完成的采购单生成退货单，审核后回补供应商应收。</div>
          </div>
          <div class="mb-3 text-sm font-medium text-slate-400">可退原单</div>
          <div class="space-y-2">
            <el-button
              v-for="item in app.purchaseDocs.filter((doc) => doc.status === 'COMPLETED')"
              :key="item.id"
              :class="detailButtonClass"
              :type="app.selectedPurchaseId === item.id ? 'primary' : 'default'"
              :plain="app.selectedPurchaseId !== item.id"
              @click="app.selectPurchaseReturnSource(item.id)"
            >
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-slate-400">{{ item.supplier_name || '原始单据' }} · {{ formatDate(item.occurred_at) }}</div>
            </el-button>
            <el-empty v-if="app.purchaseDocs.filter((doc) => doc.status === 'COMPLETED').length === 0" description="当前没有可退原单。" />
          </div>
          <div v-if="app.purchaseReturnLines.length > 0" class="cp-surface-card mt-4 rounded-2xl p-4">
            <div class="mb-3 text-sm font-medium text-slate-400">退货明细</div>
            <div class="space-y-2">
              <div v-for="line in app.purchaseReturnLines" :key="line.source_line_id" class="grid gap-2 xl:grid-cols-[minmax(0,1fr)_120px]">
                <div class="cp-surface-card cp-surface-card--deep rounded-2xl px-3 py-3 text-sm">
                  {{ line.product_name }}
                  <div class="mt-1 text-xs text-slate-500">最多可退 {{ line.max_qty }}</div>
                </div>
                <el-input :model-value="line.qty" @input="line.qty = $event" />
              </div>
            </div>
            <div class="mt-3">
              <el-input v-model="app.purchaseReturnRemark" placeholder="备注" aria-label="备注" />
            </div>
            <div class="mt-3">
              <el-button v-if="app.canCreatePurchaseReturn" type="primary" @click="app.createPurchaseReturnDraft">生成退货单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">退货单列表</div>
            <div class="text-sm text-slate-400">{{ app.purchaseReturnDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.purchaseReturnDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedPurchaseReturnId === item.id ? 'primary' : 'default'"
                :plain="app.selectedPurchaseReturnId !== item.id"
                @click="app.selectPurchaseReturn(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedPurchaseReturn">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedPurchaseReturn.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedPurchaseReturn.status)">{{ statusLabel(app.selectedPurchaseReturn.status) }}</el-tag>
                      <span>{{ app.selectedPurchaseReturn.supplier_name }} · 原单 {{ app.selectedPurchaseReturn.source_doc_no }} · {{ formatDate(app.selectedPurchaseReturn.occurred_at) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedPurchaseReturn.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                    </div>
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <div class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm text-slate-300">合计 {{ formatMoney(app.selectedPurchaseReturn.amount_total_cents || 0) }}</div>
                    <el-button v-if="app.selectedPurchaseReturn.status === 'DRAFT' && app.canSubmitPurchaseReturn" type="primary" @click="app.takePurchaseReturnAction('submit', app.selectedPurchaseReturn.id)">提交审核</el-button>
                    <el-button v-if="app.selectedPurchaseReturn.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewPurchaseReturn" @click="app.takePurchaseReturnAction('approve', app.selectedPurchaseReturn.id)">审核通过</el-button>
                    <el-button v-if="app.selectedPurchaseReturn.status !== 'COMPLETED' && app.selectedPurchaseReturn.status !== 'CANCELED' && app.canCancelPurchaseReturn" type="danger" plain @click="app.takePurchaseReturnAction('cancel', app.selectedPurchaseReturn.id)">作废</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张退货单后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
    </section>
  `,
  setup() {
    return { badgeColor, detailButtonClass, formatDate, formatMoney, statusLabel }
  },
})

export const SalesReturnPage = defineComponent({
  name: 'SalesReturnPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">销售退货</div>
            <div class="text-sm text-slate-400">从已完成的销售单生成退货单，审核后入回库存并形成客户应付。</div>
          </div>
          <div class="mb-3 text-sm font-medium text-slate-400">可退原单</div>
          <div class="space-y-2">
            <el-button
              v-for="item in app.salesDocs.filter((doc) => doc.status === 'COMPLETED')"
              :key="item.id"
              :class="detailButtonClass"
              :type="app.selectedSalesId === item.id ? 'primary' : 'default'"
              :plain="app.selectedSalesId !== item.id"
              @click="app.selectSalesReturnSource(item.id)"
            >
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-slate-400">{{ item.customer_name || '原始单据' }} · {{ formatDate(item.occurred_at) }}</div>
            </el-button>
            <el-empty v-if="app.salesDocs.filter((doc) => doc.status === 'COMPLETED').length === 0" description="当前没有可退原单。" />
          </div>
          <div v-if="app.salesReturnLines.length > 0" class="cp-surface-card mt-4 rounded-2xl p-4">
            <div class="mb-3 text-sm font-medium text-slate-400">退货明细</div>
            <div class="space-y-2">
              <div v-for="line in app.salesReturnLines" :key="line.source_line_id" class="grid gap-2 xl:grid-cols-[minmax(0,1fr)_120px]">
                <div class="cp-surface-card cp-surface-card--deep rounded-2xl px-3 py-3 text-sm">
                  {{ line.product_name }}
                  <div class="mt-1 text-xs text-slate-500">最多可退 {{ line.max_qty }}</div>
                </div>
                <el-input :model-value="line.qty" @input="line.qty = $event" />
              </div>
            </div>
            <div class="mt-3">
              <el-input v-model="app.salesReturnRemark" placeholder="备注" aria-label="备注" />
            </div>
            <div class="mt-3">
              <el-button v-if="app.canCreateSalesReturn" type="primary" @click="app.createSalesReturnDraft">生成退货单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">退货单列表</div>
            <div class="text-sm text-slate-400">{{ app.salesReturnDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.salesReturnDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedSalesReturnId === item.id ? 'primary' : 'default'"
                :plain="app.selectedSalesReturnId !== item.id"
                @click="app.selectSalesReturn(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedSalesReturn">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedSalesReturn.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedSalesReturn.status)">{{ statusLabel(app.selectedSalesReturn.status) }}</el-tag>
                      <span>{{ app.selectedSalesReturn.customer_name }} · 原单 {{ app.selectedSalesReturn.source_doc_no }} · {{ formatDate(app.selectedSalesReturn.occurred_at) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedSalesReturn.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                    </div>
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <el-button v-if="app.selectedSalesReturn.status === 'DRAFT' && app.canSubmitSalesReturn" type="primary" @click="app.takeSalesReturnAction('submit', app.selectedSalesReturn.id)">提交审核</el-button>
                    <el-button v-if="app.selectedSalesReturn.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewSalesReturn" @click="app.takeSalesReturnAction('approve', app.selectedSalesReturn.id)">审核通过</el-button>
                    <el-button v-if="app.selectedSalesReturn.status !== 'COMPLETED' && app.selectedSalesReturn.status !== 'CANCELED' && app.canCancelSalesReturn" type="danger" plain @click="app.takeSalesReturnAction('cancel', app.selectedSalesReturn.id)">作废</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张退货单后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
    </section>
  `,
  setup() {
    return { badgeColor, detailButtonClass, formatDate, formatMoney, statusLabel }
  },
})

export const CountPage = defineComponent({
  name: 'CountPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">盘点</div>
            <div class="text-sm text-slate-400">盘点单会把账面库存修正到实际数量。</div>
          </div>
          <div class="space-y-3">
            <el-input v-model="app.countRemark" aria-label="备注" placeholder="备注" />
            <div class="space-y-2">
              <div v-for="(line, index) in app.countLines" :key="index" class="cp-surface-card grid gap-2 rounded-2xl p-3 xl:grid-cols-2">
                <el-input :model-value="line.product_name" placeholder="商品名称" @input="app.updateCountLine(index, 'product_name', $event)" />
                <el-input :model-value="line.count_qty" placeholder="实盘数量" @input="app.updateCountLine(index, 'count_qty', $event)" />
              </div>
            </div>
            <div class="flex flex-wrap gap-2">
              <el-button plain @click="app.addCountLine">再加一行</el-button>
              <el-button v-if="app.canCreateStockCount" type="primary" @click="app.createCountDraft">新建盘点单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">单据列表</div>
            <div class="text-sm text-slate-400">{{ app.countDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.countDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedCountId === item.id ? 'primary' : 'default'"
                :plain="app.selectedCountId !== item.id"
                @click="app.selectCount(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedCount">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedCount.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedCount.status)">{{ statusLabel(app.selectedCount.status) }}</el-tag>
                      <span>盘点日期 · {{ formatDate(app.selectedCount.occurred_at) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedCount.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">实盘 {{ line.count_qty }} · 账面 {{ line.snapshot_qty ?? 0 }} · 差异 {{ line.difference_qty ?? 0 }}</div>
                    </div>
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <el-button v-if="app.selectedCount.status === 'DRAFT' && app.canSubmitStockCount" type="primary" @click="app.takeCountAction('submit', app.selectedCount.id)">提交审核</el-button>
                    <el-button v-if="app.selectedCount.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewStockCount" @click="app.takeCountAction('approve', app.selectedCount.id)">审核通过</el-button>
                    <el-button v-if="app.selectedCount.status !== 'COMPLETED' && app.selectedCount.status !== 'CANCELED' && app.canCancelStockCount" type="danger" plain @click="app.takeCountAction('cancel', app.selectedCount.id)">作废</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张单据后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
    </section>
  `,
  setup() {
    return { badgeColor, detailButtonClass, formatDate, statusLabel }
  },
})

export const AdjustPage = defineComponent({
  name: 'AdjustPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article>
        <el-card shadow="never">
          <div class="mb-3">
            <div class="cp-section-title">调整</div>
            <div class="text-sm text-slate-400">用于处理报损、报溢和其他库存修正。</div>
          </div>
          <div class="space-y-3">
            <el-input v-model="app.adjustReason" aria-label="调整原因" placeholder="调整原因" />
            <el-input v-model="app.adjustRemark" aria-label="备注" placeholder="备注" />
            <div class="space-y-2">
              <div v-for="(line, index) in app.adjustLines" :key="index" class="cp-surface-card grid gap-2 rounded-2xl p-3 xl:grid-cols-2">
                <el-input :model-value="line.product_name" placeholder="商品名称" @input="app.updateAdjustLine(index, 'product_name', $event)" />
                <el-input :model-value="line.qty_delta" placeholder="调整数量（可正可负）" @input="app.updateAdjustLine(index, 'qty_delta', $event)" />
              </div>
            </div>
            <div class="flex flex-wrap gap-2">
              <el-button plain @click="app.addAdjustLine">再加一行</el-button>
              <el-button v-if="app.canCreateStockAdjust" type="primary" @click="app.createAdjustDraft">新建调整单</el-button>
            </div>
          </div>
        </el-card>
      </article>

      <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div class="cp-section-title">单据列表</div>
            <div class="text-sm text-slate-400">{{ app.adjustDocs.length }} 条</div>
          </div>
          <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
            <div class="space-y-2">
              <el-button
                v-for="item in app.adjustDocs"
                :key="item.id"
                :class="detailButtonClass"
                :type="app.selectedAdjustId === item.id ? 'primary' : 'default'"
                :plain="app.selectedAdjustId !== item.id"
                @click="app.selectAdjust(item.id)"
              >
                <div class="font-medium">{{ item.no }}</div>
                <div class="mt-1">
                  <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
                </div>
              </el-button>
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <template v-if="app.selectedAdjust">
                <div class="space-y-4">
                  <div>
                    <div class="text-lg font-semibold">{{ app.selectedAdjust.no }}</div>
                    <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-slate-400">
                      <el-tag size="small" :class="badgeColor(app.selectedAdjust.status)">{{ statusLabel(app.selectedAdjust.status) }}</el-tag>
                      <span>{{ app.selectedAdjust.reason }} · {{ formatDate(app.selectedAdjust.occurred_at) }}</span>
                    </div>
                  </div>
                  <div class="space-y-2">
                    <div v-for="line in app.selectedAdjust.lines || []" :key="line.id" class="cp-surface-card cp-surface-card--deep rounded-2xl p-3 text-sm">
                      <div class="font-medium">{{ line.product_name }}</div>
                      <div class="mt-1 text-slate-400">调整数量 {{ line.qty_delta }}</div>
                    </div>
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <el-button v-if="app.selectedAdjust.status === 'DRAFT' && app.canSubmitStockAdjust" type="primary" @click="app.takeAdjustAction('submit', app.selectedAdjust.id)">提交审核</el-button>
                    <el-button v-if="app.selectedAdjust.status === 'PENDING_REVIEW'" type="success" :disabled="!app.canReviewStockAdjust" @click="app.takeAdjustAction('approve', app.selectedAdjust.id)">审核通过</el-button>
                    <el-button v-if="app.selectedAdjust.status !== 'COMPLETED' && app.selectedAdjust.status !== 'CANCELED' && app.canCancelStockAdjust" type="danger" plain @click="app.takeAdjustAction('cancel', app.selectedAdjust.id)">作废</el-button>
                  </div>
                </div>
              </template>
              <el-empty v-else description="选择一张单据后，在这里查看明细和操作。" />
            </div>
          </div>
        </el-card>
      </article>
    </section>
  `,
  setup() {
    return { badgeColor, detailButtonClass, formatDate, statusLabel }
  },
})
