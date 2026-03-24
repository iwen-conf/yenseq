// @ts-nocheck
import { defineComponent } from 'vue'

import { formatDate, formatMoney, statusLabel } from '../../src/workspace/helpers'
import { openDocumentPrintPreview } from '../../src/workspace/print'

export const PurchasePage = defineComponent({
  name: 'PurchasePage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">采购入库</div>
          <div class="text-sm text-white/60">先录入采购草稿，再提交审核或直接完成。</div>
        </div>
        <div class="space-y-3">
          <label class="block text-sm text-white/70">
            <div class="mb-1">供应商</div>
            <input class="input" :value="app.purchaseSupplier" @input="app.purchaseSupplier = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">备注</div>
            <input class="input" :value="app.purchaseRemark" @input="app.purchaseRemark = $event.target.value" />
          </label>
          <div class="space-y-2">
            <div v-for="(line, index) in app.purchaseLines" :key="index" class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-3">
              <input class="input" placeholder="商品名称" :value="line.product_name" @input="app.updatePurchaseLine(index, 'product_name', $event.target.value)" />
              <input class="input" placeholder="数量" :value="line.qty" @input="app.updatePurchaseLine(index, 'qty', $event.target.value)" />
              <input class="input disabled:cursor-not-allowed disabled:opacity-60" :placeholder="app.canEditPurchasePrice ? '单价（元）' : '按默认采购价'" :disabled="!app.canEditPurchasePrice" :value="line.unit_price" @input="app.updatePurchaseLine(index, 'unit_price', $event.target.value)" />
            </div>
          </div>
          <div v-if="!app.canEditPurchasePrice" class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">当前角色没有采购改价权限，保存时会按商品默认采购价入单。</div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.addPurchaseLine">再加一行</button>
            <button v-if="app.canCreatePurchaseInbound" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createPurchaseDraft">新建采购单</button>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{{ app.purchaseDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button
              v-for="item in app.purchaseDocs"
              :key="item.id"
              class="w-full rounded-xl border px-3 py-3 text-left"
              :class="app.selectedPurchaseId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'"
              @click="app.selectPurchase(item.id)"
            >
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
            <div v-if="app.purchaseDocs.length === 0" class="text-sm text-white/50">还没有单据。</div>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedPurchase">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedPurchase.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedPurchase.status) }}</span>
                    <span>{{ app.selectedPurchase.supplier_name }} · {{ formatDate(app.selectedPurchase.occurred_at) }} · 到期 {{ formatDate(app.selectedPurchase.due_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedPurchase.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                  </div>
                </div>
                <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm text-white/70">
                  未税 {{ formatMoney(app.selectedPurchase.amount_excl_tax_cents || 0) }} · 税额 {{ formatMoney(app.selectedPurchase.amount_tax_cents || 0) }} · 含税合计 {{ formatMoney(app.selectedPurchase.amount_total_cents || 0) }}
                </div>
                <div class="flex flex-wrap gap-2">
                  <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="printPurchase(app.selectedPurchase)">打印采购单</button>
                  <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.exportPurchaseDetail(app.selectedPurchase.id)">导出采购明细</button>
                  <button v-if="app.selectedPurchase.status === 'DRAFT' && app.canSubmitPurchaseInbound" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takePurchaseAction('submit', app.selectedPurchase.id)">提交审核</button>
                  <button v-if="app.selectedPurchase.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewPurchaseInbound" @click="app.takePurchaseAction('approve', app.selectedPurchase.id)">审核通过</button>
                  <button v-if="app.selectedPurchase.status !== 'COMPLETED' && app.selectedPurchase.status !== 'CANCELED' && app.canCancelPurchaseInbound" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takePurchaseAction('cancel', app.selectedPurchase.id)">作废</button>
                  <button v-if="app.selectedPurchase.status === 'COMPLETED'" class="rounded-xl border border-cyan-400/30 bg-cyan-500/10 px-4 py-2 text-cyan-100">生成采购退货单</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    function printPurchase(doc) {
      openDocumentPrintPreview({
        document_type: '采购入库单',
        document_no: doc.no,
        status_label: statusLabel(doc.status),
        summary: `${doc.supplier_name} · ${formatDate(doc.occurred_at)} · 到期 ${formatDate(doc.due_at)}`,
        lines: (doc.lines || []).map((line) => ({
          product_name: line.product_name,
          qty: line.qty,
          unit_price: formatMoney(line.unit_price_cents || 0),
        })),
        footer: `未税 ${formatMoney(doc.amount_excl_tax_cents || 0)} · 税额 ${formatMoney(doc.amount_tax_cents || 0)} · 含税合计 ${formatMoney(doc.amount_total_cents || 0)}`,
      })
    }
    return { formatMoney, formatDate, statusLabel, printPurchase }
  },
})

export const SalesPage = defineComponent({
  name: 'SalesPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">销售出库</div>
          <div class="text-sm text-white/60">销售单审核完成后会真实扣减库存。</div>
        </div>
        <div class="space-y-3">
          <label class="block text-sm text-white/70">
            <div class="mb-1">客户</div>
            <input class="input" :value="app.salesCustomer" @input="app.salesCustomer = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">备注</div>
            <input class="input" :value="app.salesRemark" @input="app.salesRemark = $event.target.value" />
          </label>
          <div class="space-y-2">
            <div v-for="(line, index) in app.salesLines" :key="index" class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-3">
              <input class="input" placeholder="商品名称" :value="line.product_name" @input="app.updateSalesLine(index, 'product_name', $event.target.value)" />
              <input class="input" placeholder="数量" :value="line.qty" @input="app.updateSalesLine(index, 'qty', $event.target.value)" />
              <input class="input disabled:cursor-not-allowed disabled:opacity-60" :placeholder="app.canEditSalesPrice ? '单价（元）' : '按默认售价'" :disabled="!app.canEditSalesPrice" :value="line.unit_price" @input="app.updateSalesLine(index, 'unit_price', $event.target.value)" />
            </div>
          </div>
          <div v-if="!app.canEditSalesPrice" class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">当前角色没有销售改价权限，保存时会按商品默认售价入单。</div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.addSalesLine">再加一行</button>
            <button v-if="app.canCreateSalesOutbound" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createSalesDraft">新建销售单</button>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{{ app.salesDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button
              v-for="item in app.salesDocs"
              :key="item.id"
              class="w-full rounded-xl border px-3 py-3 text-left"
              :class="app.selectedSalesId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'"
              @click="app.selectSales(item.id)"
            >
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
            <div v-if="app.salesDocs.length === 0" class="text-sm text-white/50">还没有单据。</div>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedSales">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedSales.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedSales.status) }}</span>
                    <span>{{ app.selectedSales.customer_name }} · {{ formatDate(app.selectedSales.occurred_at) }} · 到期 {{ formatDate(app.selectedSales.due_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedSales.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                  </div>
                </div>
                <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm text-white/70">
                  未税 {{ formatMoney(app.selectedSales.amount_excl_tax_cents || 0) }} · 税额 {{ formatMoney(app.selectedSales.amount_tax_cents || 0) }} · 含税合计 {{ formatMoney(app.selectedSales.amount_total_cents || 0) }}
                </div>
                <div class="flex flex-wrap gap-2">
                  <button v-if="app.selectedSales.status === 'DRAFT' && app.canSubmitSalesOutbound" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takeSalesAction('submit', app.selectedSales.id)">提交审核</button>
                  <button v-if="app.selectedSales.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewSalesOutbound" @click="app.takeSalesAction('approve', app.selectedSales.id)">审核通过</button>
                  <button v-if="app.selectedSales.status !== 'COMPLETED' && app.selectedSales.status !== 'CANCELED' && app.canCancelSalesOutbound" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takeSalesAction('cancel', app.selectedSales.id)">作废</button>
                  <button v-if="app.selectedSales.status === 'COMPLETED'" class="rounded-xl border border-cyan-400/30 bg-cyan-500/10 px-4 py-2 text-cyan-100">生成销售退货单</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatMoney, formatDate, statusLabel }
  },
})

export const ChatPage = defineComponent({
  name: 'ChatPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1.4fr)_420px]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div>
            <div class="text-lg font-semibold">问答录单</div>
            <div class="text-sm text-white/60">支持录单、退货、查库存、查单据和聊天建档。</div>
          </div>
          <div class="flex gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.ensureConversation">新建会话</button>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" :disabled="!app.conversationId" @click="app.cancelChatConversation">结束会话</button>
          </div>
        </div>
        <div class="min-h-[320px] space-y-3 rounded-2xl border border-white/10 bg-black/20 p-4">
          <div v-for="(item, index) in app.chat" :key="index" :class="item.role === 'user' ? 'text-right' : 'text-left'">
            <div class="inline-block max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-6" :class="item.role === 'user' ? 'bg-sky-500/20 text-sky-50' : 'border border-white/10 bg-white/5 text-white'">
              {{ item.text }}
            </div>
          </div>
          <div v-if="app.chat.length === 0" class="text-sm text-white/50">可以输入“入库 / 出库 / 采购退货 / 销售退货 / 查库存 / 查单据 / 建商品”。</div>
        </div>
        <div class="mt-3 flex gap-2">
          <input class="flex-1 rounded-xl border border-white/10 bg-black/20 px-3 py-3 outline-none" :value="app.chatInput" placeholder="例如：采购退货 PI-20260323-ABCD、查库存 可乐、建商品 燕麦奶" @input="app.chatInput = $event.target.value" @keydown.enter.prevent="app.sendChatMessage" />
          <button class="rounded-xl bg-sky-500 px-4 py-3 font-medium text-slate-950" @click="app.sendChatMessage">发送</button>
          <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm disabled:opacity-50" :disabled="!app.canCommitConversation" @click="app.commitChat">确认提交</button>
        </div>
      </article>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="text-lg font-semibold">当前草稿</div>
        <template v-if="app.draftSummary">
          <div class="mt-4 space-y-4">
            <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="text-white/50">意图</div>
              <div class="mt-1 font-medium">{{ app.draftSummary.intent || '未识别' }}</div>
            </div>
            <div v-if="app.draftSummary.slots.length" class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="mb-2 text-white/50">已补齐字段</div>
              <div v-for="item in app.draftSummary.slots" :key="item[0]" class="flex items-center justify-between border-t border-white/10 py-2 first:border-0 first:pt-0">
                <span class="text-white/60">{{ item[0] }}</span>
                <span>{{ String(item[1]) }}</span>
              </div>
            </div>
            <div v-if="app.draftSummary.lines.length" class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="mb-2 text-white/50">明细行</div>
              <div v-for="(line, index) in app.draftSummary.lines" :key="index" class="mb-2 rounded-lg border border-white/10 bg-white/5 p-3 last:mb-0">
                <div>{{ String(line.product_name || '-') }}</div>
                <div class="mt-1 text-xs text-white/60">
                  数量：{{ String(line.qty ?? line.count_qty ?? line.qty_delta ?? '-') }}
                  <template v-if="line.unit_price_cents != null"> · 单价：{{ formatMoney(Number(line.unit_price_cents || 0)) }}</template>
                </div>
              </div>
            </div>
          </div>
        </template>
        <div v-else class="mt-3 text-sm text-white/50">这里会显示当前会话已经补齐的单据信息。</div>
      </article>
    </section>
  `,
  setup() {
    return { formatMoney }
  },
})

export const PurchaseReturnPage = defineComponent({
  name: 'PurchaseReturnPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">采购退货</div>
          <div class="text-sm text-white/60">从已完成的采购单生成退货单，审核后回补供应商应收。</div>
        </div>
        <div class="mb-3 text-sm font-medium text-white/70">可退原单</div>
        <div class="space-y-2">
          <button v-for="item in app.purchaseDocs.filter((doc) => doc.status === 'COMPLETED')" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedPurchaseId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectPurchaseReturnSource(item.id)">
            <div class="font-medium">{{ item.no }}</div>
            <div class="mt-1 text-sm text-white/60">{{ item.supplier_name || '原始单据' }} · {{ formatDate(item.occurred_at) }}</div>
          </button>
          <div v-if="app.purchaseDocs.filter((doc) => doc.status === 'COMPLETED').length === 0" class="text-sm text-white/50">当前没有可退原单。</div>
        </div>
        <div v-if="app.purchaseReturnLines.length > 0" class="mt-4 rounded-xl border border-white/10 bg-black/20 p-4">
          <div class="mb-3 text-sm font-medium text-white/70">退货明细</div>
          <div class="space-y-2">
            <div v-for="line in app.purchaseReturnLines" :key="line.source_line_id" class="grid gap-2 xl:grid-cols-[minmax(0,1fr)_120px]">
              <div class="rounded-xl border border-white/10 bg-white/5 px-3 py-3 text-sm">
                {{ line.product_name }}
                <div class="mt-1 text-xs text-white/45">最多可退 {{ line.max_qty }}</div>
              </div>
              <input class="input" :value="line.qty" @input="line.qty = $event.target.value" />
            </div>
          </div>
          <div class="mt-3">
            <label class="block text-sm text-white/70">
              <div class="mb-1">备注</div>
              <input class="input" :value="app.purchaseReturnRemark" @input="app.purchaseReturnRemark = $event.target.value" />
            </label>
          </div>
          <div class="mt-3">
            <button v-if="app.canCreatePurchaseReturn" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createPurchaseReturnDraft">生成退货单</button>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">退货单列表</div>
          <div class="text-sm text-white/60">{{ app.purchaseReturnDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button v-for="item in app.purchaseReturnDocs" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedPurchaseReturnId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectPurchaseReturn(item.id)">
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedPurchaseReturn">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedPurchaseReturn.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedPurchaseReturn.status) }}</span>
                    <span>{{ app.selectedPurchaseReturn.supplier_name }} · 原单 {{ app.selectedPurchaseReturn.source_doc_no }} · {{ formatDate(app.selectedPurchaseReturn.occurred_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedPurchaseReturn.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm text-white/70">合计 {{ formatMoney(app.selectedPurchaseReturn.amount_total_cents || 0) }}</div>
                  <button v-if="app.selectedPurchaseReturn.status === 'DRAFT' && app.canSubmitPurchaseReturn" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takePurchaseReturnAction('submit', app.selectedPurchaseReturn.id)">提交审核</button>
                  <button v-if="app.selectedPurchaseReturn.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewPurchaseReturn" @click="app.takePurchaseReturnAction('approve', app.selectedPurchaseReturn.id)">审核通过</button>
                  <button v-if="app.selectedPurchaseReturn.status !== 'COMPLETED' && app.selectedPurchaseReturn.status !== 'CANCELED' && app.canCancelPurchaseReturn" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takePurchaseReturnAction('cancel', app.selectedPurchaseReturn.id)">作废</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张退货单后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatDate, formatMoney, statusLabel }
  },
})

export const SalesReturnPage = defineComponent({
  name: 'SalesReturnPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">销售退货</div>
          <div class="text-sm text-white/60">从已完成的销售单生成退货单，审核后入回库存并形成客户应付。</div>
        </div>
        <div class="mb-3 text-sm font-medium text-white/70">可退原单</div>
        <div class="space-y-2">
          <button v-for="item in app.salesDocs.filter((doc) => doc.status === 'COMPLETED')" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedSalesId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectSalesReturnSource(item.id)">
            <div class="font-medium">{{ item.no }}</div>
            <div class="mt-1 text-sm text-white/60">{{ item.customer_name || '原始单据' }} · {{ formatDate(item.occurred_at) }}</div>
          </button>
          <div v-if="app.salesDocs.filter((doc) => doc.status === 'COMPLETED').length === 0" class="text-sm text-white/50">当前没有可退原单。</div>
        </div>
        <div v-if="app.salesReturnLines.length > 0" class="mt-4 rounded-xl border border-white/10 bg-black/20 p-4">
          <div class="mb-3 text-sm font-medium text-white/70">退货明细</div>
          <div class="space-y-2">
            <div v-for="line in app.salesReturnLines" :key="line.source_line_id" class="grid gap-2 xl:grid-cols-[minmax(0,1fr)_120px]">
              <div class="rounded-xl border border-white/10 bg-white/5 px-3 py-3 text-sm">
                {{ line.product_name }}
                <div class="mt-1 text-xs text-white/45">最多可退 {{ line.max_qty }}</div>
              </div>
              <input class="input" :value="line.qty" @input="line.qty = $event.target.value" />
            </div>
          </div>
          <div class="mt-3">
            <label class="block text-sm text-white/70">
              <div class="mb-1">备注</div>
              <input class="input" :value="app.salesReturnRemark" @input="app.salesReturnRemark = $event.target.value" />
            </label>
          </div>
          <div class="mt-3">
            <button v-if="app.canCreateSalesReturn" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createSalesReturnDraft">生成退货单</button>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">退货单列表</div>
          <div class="text-sm text-white/60">{{ app.salesReturnDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button v-for="item in app.salesReturnDocs" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedSalesReturnId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectSalesReturn(item.id)">
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedSalesReturn">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedSalesReturn.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedSalesReturn.status) }}</span>
                    <span>{{ app.selectedSalesReturn.customer_name }} · 原单 {{ app.selectedSalesReturn.source_doc_no }} · {{ formatDate(app.selectedSalesReturn.occurred_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedSalesReturn.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">数量：{{ line.qty }} · 单价：{{ formatMoney(line.unit_price_cents || 0) }}</div>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <button v-if="app.selectedSalesReturn.status === 'DRAFT' && app.canSubmitSalesReturn" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takeSalesReturnAction('submit', app.selectedSalesReturn.id)">提交审核</button>
                  <button v-if="app.selectedSalesReturn.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewSalesReturn" @click="app.takeSalesReturnAction('approve', app.selectedSalesReturn.id)">审核通过</button>
                  <button v-if="app.selectedSalesReturn.status !== 'COMPLETED' && app.selectedSalesReturn.status !== 'CANCELED' && app.canCancelSalesReturn" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takeSalesReturnAction('cancel', app.selectedSalesReturn.id)">作废</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张退货单后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatDate, formatMoney, statusLabel }
  },
})

export const CountPage = defineComponent({
  name: 'CountPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">盘点</div>
          <div class="text-sm text-white/60">盘点单会把账面库存修正到实际数量。</div>
        </div>
        <div class="space-y-3">
          <label class="block text-sm text-white/70">
            <div class="mb-1">备注</div>
            <input class="input" :value="app.countRemark" @input="app.countRemark = $event.target.value" />
          </label>
          <div class="space-y-2">
            <div v-for="(line, index) in app.countLines" :key="index" class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
              <input class="input" placeholder="商品名称" :value="line.product_name" @input="app.updateCountLine(index, 'product_name', $event.target.value)" />
              <input class="input" placeholder="实盘数量" :value="line.count_qty" @input="app.updateCountLine(index, 'count_qty', $event.target.value)" />
            </div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.addCountLine">再加一行</button>
            <button v-if="app.canCreateStockCount" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createCountDraft">新建盘点单</button>
          </div>
        </div>
      </article>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{{ app.countDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button v-for="item in app.countDocs" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedCountId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectCount(item.id)">
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedCount">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedCount.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedCount.status) }}</span>
                    <span>盘点日期 · {{ formatDate(app.selectedCount.occurred_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedCount.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">实盘 {{ line.count_qty }} · 账面 {{ line.snapshot_qty ?? 0 }} · 差异 {{ line.difference_qty ?? 0 }}</div>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <button v-if="app.selectedCount.status === 'DRAFT' && app.canSubmitStockCount" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takeCountAction('submit', app.selectedCount.id)">提交审核</button>
                  <button v-if="app.selectedCount.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewStockCount" @click="app.takeCountAction('approve', app.selectedCount.id)">审核通过</button>
                  <button v-if="app.selectedCount.status !== 'COMPLETED' && app.selectedCount.status !== 'CANCELED' && app.canCancelStockCount" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takeCountAction('cancel', app.selectedCount.id)">作废</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatDate, statusLabel }
  },
})

export const AdjustPage = defineComponent({
  name: 'AdjustPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">调整</div>
          <div class="text-sm text-white/60">用于处理报损、报溢和其他库存修正。</div>
        </div>
        <div class="space-y-3">
          <label class="block text-sm text-white/70">
            <div class="mb-1">调整原因</div>
            <input class="input" :value="app.adjustReason" @input="app.adjustReason = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">备注</div>
            <input class="input" :value="app.adjustRemark" @input="app.adjustRemark = $event.target.value" />
          </label>
          <div class="space-y-2">
            <div v-for="(line, index) in app.adjustLines" :key="index" class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
              <input class="input" placeholder="商品名称" :value="line.product_name" @input="app.updateAdjustLine(index, 'product_name', $event.target.value)" />
              <input class="input" placeholder="调整数量（可正可负）" :value="line.qty_delta" @input="app.updateAdjustLine(index, 'qty_delta', $event.target.value)" />
            </div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.addAdjustLine">再加一行</button>
            <button v-if="app.canCreateStockAdjust" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.createAdjustDraft">新建调整单</button>
          </div>
        </div>
      </article>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{{ app.adjustDocs.length }} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <button v-for="item in app.adjustDocs" :key="item.id" class="w-full rounded-xl border px-3 py-3 text-left" :class="app.selectedAdjustId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'" @click="app.selectAdjust(item.id)">
              <div class="font-medium">{{ item.no }}</div>
              <div class="mt-1 text-sm text-white/60">{{ statusLabel(item.status) }}</div>
            </button>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <template v-if="app.selectedAdjust">
              <div class="space-y-4">
                <div>
                  <div class="text-lg font-semibold">{{ app.selectedAdjust.no }}</div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
                    <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(app.selectedAdjust.status) }}</span>
                    <span>{{ app.selectedAdjust.reason }} · {{ formatDate(app.selectedAdjust.occurred_at) }}</span>
                  </div>
                </div>
                <div class="space-y-2">
                  <div v-for="line in app.selectedAdjust.lines || []" :key="line.id" class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
                    <div class="font-medium">{{ line.product_name }}</div>
                    <div class="mt-1 text-white/60">调整数量 {{ line.qty_delta }}</div>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <button v-if="app.selectedAdjust.status === 'DRAFT' && app.canSubmitStockAdjust" class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" @click="app.takeAdjustAction('submit', app.selectedAdjust.id)">提交审核</button>
                  <button v-if="app.selectedAdjust.status === 'PENDING_REVIEW'" class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canReviewStockAdjust" @click="app.takeAdjustAction('approve', app.selectedAdjust.id)">审核通过</button>
                  <button v-if="app.selectedAdjust.status !== 'COMPLETED' && app.selectedAdjust.status !== 'CANCELED' && app.canCancelStockAdjust" class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" @click="app.takeAdjustAction('cancel', app.selectedAdjust.id)">作废</button>
                </div>
              </div>
            </template>
            <div v-else class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>
          </div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatDate, statusLabel }
  },
})
