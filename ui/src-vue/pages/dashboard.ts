// @ts-nocheck
import { ElAlert, ElButton, ElCard, ElEmpty, ElTable, ElTableColumn, ElTag } from 'element-plus'
import 'element-plus/es/components/table/style/css'
import 'element-plus/es/components/table-column/style/css'
import { defineComponent } from 'vue'

import { badgeColor, formatDate, formatMoney, movementLabel, statusLabel } from '../../src/workspace/helpers'

function dashboardDocLabel(docType) {
  switch ((docType || '').trim()) {
    case 'PurchaseInbound':
      return '采购入库'
    case 'PurchaseReturn':
      return '采购退货'
    case 'SalesOutbound':
      return '销售出库'
    case 'SalesReturn':
      return '销售退货'
    case 'StockCount':
      return '盘点'
    case 'StockAdjust':
      return '调整'
    default:
      return docType || '单据'
  }
}

function topInventoryItem(items) {
  return [...(items || [])].sort((left, right) => Number(right.on_hand_qty || 0) - Number(left.on_hand_qty || 0))[0] || null
}

function latestMovement(movements) {
  return [...(movements || [])].sort((left, right) => new Date(right.occurred_at || 0).getTime() - new Date(left.occurred_at || 0).getTime())[0] || null
}

function movementDirectionLabel(item) {
  return Number(item?.qty_delta || 0) >= 0 ? '入库增加' : '出库减少'
}

export const DashboardPage = defineComponent({
  name: 'DashboardPage',
  components: { ElAlert, ElButton, ElCard, ElEmpty, ElTable, ElTableColumn, ElTag },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid">
        <article v-for="(item, index) in app.dashboardStats" :key="item.label">
          <el-card shadow="never" :class="index === 0 ? 'cp-mini-stat cp-mini-stat--amber' : index === 1 ? 'cp-mini-stat cp-mini-stat--emerald' : index === 2 ? 'cp-mini-stat cp-mini-stat--sky' : index === 8 ? 'cp-mini-stat cp-mini-stat--rose' : 'cp-mini-stat'">
            <div class="text-sm text-slate-400">{{ item.label }}</div>
            <div class="mt-3 text-3xl font-semibold text-slate-50">{{ item.value }}</div>
            <p class="mt-3 text-sm leading-6 text-slate-400">{{ item.copy }}</p>
          </el-card>
        </article>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1.35fr)_420px]">
        <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="cp-section-title">经营趋势</div>
              <div class="text-sm text-slate-400">近 14 天净采购、净销售和毛利变化。</div>
            </div>
            <div class="flex flex-wrap gap-2">
              <el-button v-if="app.canExportReports" plain @click="app.exportDashboardReport">
                导出经营报表
              </el-button>
              <el-button plain @click="app.loadDashboardView">
                刷新
              </el-button>
            </div>
          </div>
          <el-table :data="app.dashboardTrends" empty-text="暂无趋势数据。" stripe>
            <el-table-column prop="date" label="日期" min-width="120" />
            <el-table-column label="采购" min-width="140">
              <template #default="{ row }">{{ formatMoney(row.purchase_amount_cents) }}</template>
            </el-table-column>
            <el-table-column label="销售" min-width="140">
              <template #default="{ row }">{{ formatMoney(row.sales_amount_cents) }}</template>
            </el-table-column>
            <el-table-column label="毛利" min-width="140">
              <template #default="{ row }">{{ formatMoney(row.gross_profit_cents) }}</template>
            </el-table-column>
          </el-table>
        </el-card>
        </article>

        <article>
        <el-card shadow="never">
          <div class="mb-3 cp-section-title">预警与待办</div>
          <div class="space-y-3">
            <el-alert
              v-for="item in app.dashboardAlerts"
              :key="item.entity_id + item.occurred_at"
              class="rounded-xl"
              :title="item.title"
              :description="item.message"
              type="warning"
              :closable="false"
              show-icon
            >
              <template #default>
                <div class="text-sm text-slate-400">{{ item.message }}</div>
                <div class="mt-2 text-xs text-slate-500">{{ formatDate(item.occurred_at) }}</div>
              </template>
            </el-alert>
            <el-empty v-if="app.dashboardAlerts.length === 0" description="当前没有预警。" />
          </div>
        </el-card>
        </article>
      </div>

      <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
        <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="cp-section-title">热销商品</div>
              <div class="text-sm text-slate-400">基于总览快照展示当前阶段销量和毛利表现。</div>
            </div>
            <div class="text-sm text-slate-500">{{ (app.dashboardOverview?.hot_products || []).length }} 项</div>
          </div>
          <div class="space-y-3">
            <div v-for="item in app.dashboardOverview?.hot_products || []" :key="item.product_id" class="cp-surface-card rounded-2xl p-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="font-medium">{{ item.product_name }}</div>
                <el-tag size="small" effect="plain" type="primary">销量 {{ item.sold_qty }}</el-tag>
              </div>
              <div class="mt-2 text-sm text-slate-400">销售额 {{ formatMoney(item.sales_amount_cents) }} · 毛利 {{ formatMoney(item.gross_profit_cents) }}</div>
            </div>
            <el-empty v-if="!(app.dashboardOverview?.hot_products || []).length" description="当前没有热销商品数据。" />
          </div>
        </el-card>
        </article>

        <article>
        <el-card shadow="never">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="cp-section-title">最近单据</div>
              <div class="text-sm text-slate-400">方便 reviewer 直接看到最新业务动作和状态。</div>
            </div>
            <div class="text-sm text-slate-500">{{ (app.dashboardOverview?.recent_documents || []).length }} 条</div>
          </div>
          <div class="space-y-3">
            <div v-for="item in app.dashboardOverview?.recent_documents || []" :key="item.doc_id + item.occurred_at" class="cp-surface-card rounded-2xl p-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="font-medium">{{ item.doc_no }}</div>
                <el-tag size="small" :class="badgeColor(item.status)">{{ statusLabel(item.status) }}</el-tag>
              </div>
              <div class="mt-1 text-sm text-slate-400">{{ dashboardDocLabel(item.doc_type) }} · {{ item.counterparty_name }}</div>
              <div class="mt-1 text-xs text-slate-500">{{ formatDate(item.occurred_at) }}</div>
            </div>
            <el-empty v-if="!(app.dashboardOverview?.recent_documents || []).length" description="当前没有最近单据。" />
          </div>
        </el-card>
        </article>
      </div>
    </section>
  `,
  setup() {
    return { badgeColor, dashboardDocLabel, formatMoney, formatDate, statusLabel }
  },
})

export const InventoryPage = defineComponent({
  name: 'InventoryPage',
  components: { ElButton, ElCard, ElTable, ElTableColumn, ElTag },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">库存商品</div>
          <div class="cp-mini-value">{{ app.inventory.length }}</div>
          <div class="cp-mini-copy">当前库存面板里已加载的商品数量</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">流水条数</div>
          <div class="cp-mini-value">{{ app.movements.length }}</div>
          <div class="cp-mini-copy">当前库存流水列表里的记录条数</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">导出能力</div>
          <div class="cp-mini-value">2</div>
          <div class="cp-mini-copy">支持库存汇总和库存流水两类导出</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">最近流水</div>
          <div class="cp-mini-value text-xl">{{ latestMovement(app.movements)?.doc_no || '暂无' }}</div>
          <div class="cp-mini-copy">{{ latestMovement(app.movements) ? formatDate(latestMovement(app.movements).occurred_at) : '当前没有库存流水' }}</div>
        </div>
      </div>

      <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
      <el-card shadow="never">
        <div class="mb-3 flex items-center justify-between">
          <div class="cp-section-title">库存</div>
          <div class="flex flex-wrap gap-2">
            <el-button plain @click="app.exportInventoryWorkbook">导出库存汇总</el-button>
            <el-button plain @click="app.loadInventoryView">刷新</el-button>
          </div>
        </div>
        <div v-if="topInventoryItem(app.inventory)" class="cp-surface-card mb-3 rounded-2xl p-4">
          <div class="text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300/75">库存焦点</div>
          <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
            <div class="font-medium">{{ topInventoryItem(app.inventory).product_name }}</div>
            <el-tag size="small" effect="plain" type="primary">账面 {{ topInventoryItem(app.inventory).on_hand_qty }}</el-tag>
          </div>
        </div>
        <el-table :data="app.inventory" empty-text="暂无库存数据。" stripe>
          <el-table-column prop="product_name" label="商品" min-width="180" />
          <el-table-column label="账面库存" min-width="120">
            <template #default="{ row }">{{ row.on_hand_qty }}</template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card shadow="never">
        <div class="mb-3 flex items-center justify-between">
          <div class="cp-section-title">库存流水</div>
          <el-button plain @click="app.exportMovementWorkbook">导出库存流水</el-button>
        </div>
        <div v-if="latestMovement(app.movements)" class="cp-surface-card mb-3 rounded-2xl p-4">
          <div class="text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300/75">最新流水</div>
          <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
            <div>
              <div class="font-medium">{{ latestMovement(app.movements).doc_no }}</div>
              <div class="mt-1 text-sm text-slate-400">{{ movementLabel(latestMovement(app.movements).movement_type) }} · {{ formatDate(latestMovement(app.movements).occurred_at) }}</div>
            </div>
            <el-tag size="small" effect="plain" :type="Number(latestMovement(app.movements).qty_delta) >= 0 ? 'success' : 'warning'">
              {{ movementDirectionLabel(latestMovement(app.movements)) }}
            </el-tag>
          </div>
        </div>
        <el-table :data="app.movements" empty-text="暂无流水数据。" stripe>
          <el-table-column prop="doc_no" label="单号" min-width="150" />
          <el-table-column label="类型" min-width="130">
            <template #default="{ row }">{{ movementLabel(row.movement_type) }}</template>
          </el-table-column>
          <el-table-column label="数量" min-width="100">
            <template #default="{ row }">{{ row.qty_delta }}</template>
          </el-table-column>
          <el-table-column label="时间" min-width="180">
            <template #default="{ row }">{{ formatDate(row.occurred_at) }}</template>
          </el-table-column>
        </el-table>
      </el-card>
      </section>
    </section>
  `,
  setup() {
    return { formatDate, latestMovement, movementDirectionLabel, movementLabel, topInventoryItem }
  },
})
