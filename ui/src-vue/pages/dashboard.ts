// @ts-nocheck
import { defineComponent } from 'vue'

import { formatDate, formatMoney } from '../../src/workspace/helpers'

export const DashboardPage = defineComponent({
  name: 'DashboardPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="grid gap-4 xl:grid-cols-4">
        <article v-for="item in app.dashboardStats" :key="item.label" class="rounded-2xl border border-white/10 bg-white/5 p-5">
          <div class="text-sm text-white/60">{{ item.label }}</div>
          <div class="mt-3 text-3xl font-semibold">{{ item.value }}</div>
          <p class="mt-3 text-sm leading-6 text-white/60">{{ item.copy }}</p>
        </article>
      </div>
      <div class="grid gap-4 xl:grid-cols-[minmax(0,1.35fr)_420px]">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 flex items-center justify-between">
            <div>
              <div class="text-lg font-semibold">经营趋势</div>
              <div class="text-sm text-white/60">近 14 天净采购、净销售和毛利变化。</div>
            </div>
            <div class="flex flex-wrap gap-2">
              <button v-if="app.canExportReports" class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.exportDashboardReport">
                导出经营报表
              </button>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.loadDashboardView">
                刷新
              </button>
            </div>
          </div>
          <div class="space-y-2">
            <div v-for="item in app.dashboardTrends" :key="item.date" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
              <div class="font-medium">{{ item.date }}</div>
              <div class="mt-1 text-white/60">采购 {{ formatMoney(item.purchase_amount_cents) }} · 销售 {{ formatMoney(item.sales_amount_cents) }} · 毛利 {{ formatMoney(item.gross_profit_cents) }}</div>
            </div>
            <div v-if="app.dashboardTrends.length === 0" class="text-sm text-white/50">暂无趋势数据。</div>
          </div>
        </article>
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">预警与待办</div>
          <div class="space-y-2">
            <div v-for="item in app.dashboardAlerts" :key="item.entity_id + item.occurred_at" class="rounded-xl border border-white/10 bg-black/20 p-3">
              <div class="font-medium">{{ item.title }}</div>
              <div class="mt-1 text-sm text-white/60">{{ item.message }}</div>
              <div class="mt-2 text-xs text-white/40">{{ formatDate(item.occurred_at) }}</div>
            </div>
            <div v-if="app.dashboardAlerts.length === 0" class="text-sm text-white/50">当前没有预警。</div>
          </div>
        </article>
      </div>
    </section>
  `,
  setup() {
    return { formatMoney, formatDate }
  },
})

export const InventoryPage = defineComponent({
  name: 'InventoryPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_420px]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">库存</div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.exportInventoryWorkbook">导出库存汇总</button>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.loadInventoryView">刷新</button>
          </div>
        </div>
        <div class="space-y-2">
          <div v-for="item in app.inventory" :key="item.product_id" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
            <div class="font-medium">{{ item.product_name }}</div>
            <div class="mt-1 text-white/60">账面库存 {{ item.on_hand_qty }}</div>
          </div>
          <div v-if="app.inventory.length === 0" class="text-sm text-white/50">暂无库存数据。</div>
        </div>
      </article>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">库存流水</div>
          <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.exportMovementWorkbook">导出库存流水</button>
        </div>
        <div class="space-y-2">
          <div v-for="item in app.movements" :key="item.id" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
            <div class="font-medium">{{ item.doc_no }}</div>
            <div class="mt-1 text-white/60">{{ item.movement_type }} · 数量 {{ item.qty_delta }} · {{ formatDate(item.occurred_at) }}</div>
          </div>
          <div v-if="app.movements.length === 0" class="text-sm text-white/50">暂无流水数据。</div>
        </div>
      </article>
    </section>
  `,
  setup() {
    return { formatDate }
  },
})
