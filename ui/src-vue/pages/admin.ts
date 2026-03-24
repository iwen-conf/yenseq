// @ts-nocheck
import { defineComponent } from 'vue'

import { formatMoney, roleOptions } from '../../src/workspace/helpers'
import { consolePermissionColumns } from '../page-constants'

export const MasterDataPage = defineComponent({
  name: 'MasterDataPage',
  props: { app: { type: Object, required: true } },
  methods: {
    onProductImport(event) {
      const file = event?.target?.files?.[0]
      if (!file) return
      this.app.importProductsFile(file, 'standard')
      event.target.value = ''
    },
    onSupplierImport(event) {
      const file = event?.target?.files?.[0]
      if (!file) return
      this.app.importPartyFile('supplier', file, 'standard')
      event.target.value = ''
    },
    onCustomerImport(event) {
      const file = event?.target?.files?.[0]
      if (!file) return
      this.app.importPartyFile('customer', file, 'standard')
      event.target.value = ''
    },
    onRepairImport(event) {
      const file = event?.target?.files?.[0]
      if (!file || !this.app.latestImportReport) return
      if (this.app.latestImportReport.kind === 'products') {
        this.app.importProductsFile(file, 'repair-input')
      } else if (this.app.latestImportReport.kind === 'suppliers') {
        this.app.importPartyFile('supplier', file, 'repair-input')
      } else {
        this.app.importPartyFile('customer', file, 'repair-input')
      }
      event.target.value = ''
    },
  },
  template: `
    <section class="space-y-4">
      <div class="flex flex-wrap gap-2">
        <button v-for="item in [{ key: 'products', label: '商品' }, { key: 'suppliers', label: '供应商' }, { key: 'customers', label: '客户' }]" :key="item.key" class="rounded-xl px-4 py-2 text-sm" :class="app.masterTab === item.key ? 'bg-white text-slate-950' : 'border border-white/10 bg-white/5 text-white/75 hover:bg-white/10'" @click="app.masterTab = item.key">
          {{ item.label }}
        </button>
      </div>
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="grid gap-3 text-sm text-white/60 xl:grid-cols-3">
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">仓库：{{ app.warehouses.map((item) => item.name).join('，') || '默认仓' }}</div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">商品：{{ app.products.length }} 个</div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">客户 / 供应商：{{ app.customers.length }} / {{ app.suppliers.length }}</div>
        </div>
      </article>
      <article v-if="app.latestImportReport" class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div v-if="app.latestImportReport.mode === 'repair'" class="mb-3 rounded-xl border border-cyan-400/20 bg-cyan-500/10 p-3 text-sm text-cyan-50">
          <div class="font-medium">修复导入助手</div>
          <div class="mt-1">第 {{ app.latestImportReport.repairRound }} 轮修复导入 · 来源 {{ app.latestImportReport.sourceFileName || '修复模板' }}</div>
          <div v-if="app.latestImportReport.previousFailedCount > 0" class="mt-1 text-xs text-cyan-100/75">上一轮失败 {{ app.latestImportReport.previousFailedCount }} 条，本轮仍失败 {{ app.latestImportReport.summary.failed_count }} 条。</div>
        </div>
        <div v-if="app.latestImportReport.mode === 'initial' && app.latestImportReport.summary.failed_count > 0" class="mb-3 rounded-xl border border-amber-400/20 bg-amber-500/10 p-3 text-sm text-amber-100">
          下载修复模板后，可直接从这里继续导入，系统会自动识别修复轮次。
        </div>
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="text-lg font-semibold">最近导入结果</div>
            <div class="text-sm text-white/60">
              新增 {{ app.latestImportReport.summary.created_count }} 条 · 更新 {{ app.latestImportReport.summary.updated_count }} 条 · 失败 {{ app.latestImportReport.summary.failed_count }} 条 · 跳过 {{ app.latestImportReport.summary.skipped_count }} 条
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <input v-if="app.latestImportReport.summary.failed_count > 0" class="hidden" ref="repairImportInput" type="file" accept=".csv,.xlsx" aria-label="重新导入修复文件" @change="onRepairImport" />
            <button v-if="app.latestImportReport.summary.failed_count > 0" class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.downloadFailedImportRows">下载修复模板</button>
            <button v-if="app.latestImportReport.summary.failed_count > 0" class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="$refs.repairImportInput.click()">重新导入修复文件</button>
            <div class="text-sm text-white/50">共 {{ app.latestImportReport.summary.total_rows }} 行</div>
          </div>
        </div>
        <div class="space-y-2">
          <div v-for="item in app.latestImportReport.summary.items" :key="item.row_no + item.action + (item.name || '')" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
            <div class="font-medium">
              第 {{ item.row_no }} 行 · {{ item.action === 'CREATED' ? '新增' : item.action === 'UPDATED' ? '更新' : item.action === 'FAILED' ? '失败' : '跳过' }}<template v-if="item.name"> · {{ item.name }}</template>
            </div>
            <div class="mt-1 text-white/60">{{ item.message }}</div>
          </div>
        </div>
      </article>
      <section v-if="app.masterTab === 'products'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">商品主数据</div>
          <div class="grid gap-3 xl:grid-cols-2">
            <label class="block text-sm text-white/70"><div class="mb-1">名称</div><input class="input" :value="app.productForm.name" @input="app.productForm = { ...app.productForm, name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">SKU</div><input class="input" :value="app.productForm.sku_code" @input="app.productForm = { ...app.productForm, sku_code: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">条码</div><input class="input" :value="app.productForm.barcode" @input="app.productForm = { ...app.productForm, barcode: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">分类</div><input class="input" :value="app.productForm.category_name" @input="app.productForm = { ...app.productForm, category_name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">单位</div><input class="input" :value="app.productForm.unit_name" @input="app.productForm = { ...app.productForm, unit_name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">采购价</div><input class="input" :value="app.productForm.default_purchase_price" @input="app.productForm = { ...app.productForm, default_purchase_price: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">销售价</div><input class="input" :value="app.productForm.default_sale_price" @input="app.productForm = { ...app.productForm, default_sale_price: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">税率</div><input class="input" :value="app.productForm.default_tax_rate" @input="app.productForm = { ...app.productForm, default_tax_rate: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">低库存阈值</div><input class="input" :value="app.productForm.low_stock_threshold" @input="app.productForm = { ...app.productForm, low_stock_threshold: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">状态</div><select class="input" :value="app.productForm.status" @change="app.productForm = { ...app.productForm, status: $event.target.value }"><option value="active">active</option><option value="inactive">inactive</option></select></label>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.saveProduct">保存</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.productForm = { id: '', name: '', sku_code: '', barcode: '', category_name: '', unit_name: '件', default_purchase_price: '', default_sale_price: '', default_tax_rate: '0', low_stock_threshold: '', status: 'active' }">清空表单</button>
            <input class="hidden" ref="productImportInput" type="file" accept=".csv,.xlsx" aria-label="导入商品文件" @change="onProductImport" />
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="$refs.productImportInput.click()">导入商品</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.downloadMasterDataTemplate('product')">下载商品模板</button>
          </div>
        </article>
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">当前数据</div>
          <div class="space-y-2">
            <div v-for="item in app.products" :key="item.id" class="rounded-xl border border-white/10 bg-black/20 p-3">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="font-medium">{{ item.name }}</div>
                  <div class="mt-1 text-sm text-white/60">{{ item.sku_code || '未设编码' }} · {{ item.category_name || '未分类' }} · 阈值 {{ item.low_stock_threshold || 0 }}</div>
                  <div class="mt-1 text-xs text-white/40">采购 {{ formatMoney(item.default_purchase_price_cents) }} · 销售 {{ formatMoney(item.default_sale_price_cents) }}</div>
                </div>
                <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.editProduct(item)">编辑</button>
              </div>
            </div>
          </div>
        </article>
      </section>
      <section v-if="app.masterTab === 'suppliers'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">供应商主数据</div>
          <div class="grid gap-3 xl:grid-cols-2">
            <label class="block text-sm text-white/70"><div class="mb-1">名称</div><input class="input" :value="app.supplierForm.name" @input="app.supplierForm = { ...app.supplierForm, name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">联系人</div><input class="input" :value="app.supplierForm.contact_name" @input="app.supplierForm = { ...app.supplierForm, contact_name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">电话</div><input class="input" :value="app.supplierForm.phone" @input="app.supplierForm = { ...app.supplierForm, phone: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">邮箱</div><input class="input" :value="app.supplierForm.email" @input="app.supplierForm = { ...app.supplierForm, email: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">税号</div><input class="input" :value="app.supplierForm.tax_no" @input="app.supplierForm = { ...app.supplierForm, tax_no: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">账期（天）</div><input class="input" :value="app.supplierForm.payment_term_days" @input="app.supplierForm = { ...app.supplierForm, payment_term_days: $event.target.value }" /></label>
            <label class="block text-sm text-white/70 xl:col-span-2"><div class="mb-1">地址</div><input class="input" :value="app.supplierForm.address" @input="app.supplierForm = { ...app.supplierForm, address: $event.target.value }" /></label>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.saveParty('supplier')">保存</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.supplierForm = { id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }">清空表单</button>
            <input class="hidden" ref="supplierImportInput" type="file" accept=".csv,.xlsx" aria-label="导入供应商文件" @change="onSupplierImport" />
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="$refs.supplierImportInput.click()">导入供应商</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.downloadMasterDataTemplate('supplier')">下载供应商模板</button>
          </div>
        </article>
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">当前数据</div>
          <div class="space-y-2">
            <div v-for="item in app.suppliers" :key="item.id" class="rounded-xl border border-white/10 bg-black/20 p-3">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="font-medium">{{ item.name }}</div>
                  <div class="mt-1 text-sm text-white/60">{{ item.contact_name || '未设置联系人' }} · {{ item.phone || '未设置电话' }}</div>
                  <div class="mt-1 text-xs text-white/40">账期 {{ item.payment_term_days || 0 }} 天 · {{ item.tax_no || '未设置税号' }}</div>
                </div>
                <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.editParty('supplier', item)">编辑</button>
              </div>
            </div>
          </div>
        </article>
      </section>
      <section v-if="app.masterTab === 'customers'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">客户主数据</div>
          <div class="grid gap-3 xl:grid-cols-2">
            <label class="block text-sm text-white/70"><div class="mb-1">名称</div><input class="input" :value="app.customerForm.name" @input="app.customerForm = { ...app.customerForm, name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">联系人</div><input class="input" :value="app.customerForm.contact_name" @input="app.customerForm = { ...app.customerForm, contact_name: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">电话</div><input class="input" :value="app.customerForm.phone" @input="app.customerForm = { ...app.customerForm, phone: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">邮箱</div><input class="input" :value="app.customerForm.email" @input="app.customerForm = { ...app.customerForm, email: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">税号</div><input class="input" :value="app.customerForm.tax_no" @input="app.customerForm = { ...app.customerForm, tax_no: $event.target.value }" /></label>
            <label class="block text-sm text-white/70"><div class="mb-1">账期（天）</div><input class="input" :value="app.customerForm.payment_term_days" @input="app.customerForm = { ...app.customerForm, payment_term_days: $event.target.value }" /></label>
            <label class="block text-sm text-white/70 xl:col-span-2"><div class="mb-1">地址</div><input class="input" :value="app.customerForm.address" @input="app.customerForm = { ...app.customerForm, address: $event.target.value }" /></label>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" @click="app.saveParty('customer')">保存</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.customerForm = { id: '', name: '', contact_name: '', phone: '', email: '', address: '', tax_no: '', payment_term_days: '0', status: 'active' }">清空表单</button>
            <input class="hidden" ref="customerImportInput" type="file" accept=".csv,.xlsx" aria-label="导入客户文件" @change="onCustomerImport" />
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="$refs.customerImportInput.click()">导入客户</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.downloadMasterDataTemplate('customer')">下载客户模板</button>
          </div>
        </article>
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">当前数据</div>
          <div class="space-y-2">
            <div v-for="item in app.customers" :key="item.id" class="rounded-xl border border-white/10 bg-black/20 p-3">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="font-medium">{{ item.name }}</div>
                  <div class="mt-1 text-sm text-white/60">{{ item.contact_name || '未设置联系人' }} · {{ item.phone || '未设置电话' }}</div>
                  <div class="mt-1 text-xs text-white/40">账期 {{ item.payment_term_days || 0 }} 天 · {{ item.tax_no || '未设置税号' }}</div>
                </div>
                <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.editParty('customer', item)">编辑</button>
              </div>
            </div>
          </div>
        </article>
      </section>
    </section>
  `,
  setup() {
    return { formatMoney }
  },
})

export const ConsolePage = defineComponent({
  name: 'ConsolePage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="text-lg font-semibold">高级管理控制台</div>
            <div class="text-sm text-white/60">集中管理角色能力边界和预警策略。</div>
          </div>
          <div class="flex gap-2">
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.resetAdminConsoleDraft">重置草稿</button>
            <button class="rounded-lg bg-emerald-500 px-3 py-2 text-sm font-medium text-slate-950" @click="app.saveAdminConsoleSettings">保存控制台</button>
          </div>
        </div>
      </article>
      <template v-if="app.consoleDraft">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">角色权限矩阵</div>
          <div class="overflow-x-auto">
            <table class="min-w-full border-separate border-spacing-y-2 text-sm">
              <thead>
                <tr class="text-left text-white/50">
                  <th class="px-3 py-2">角色</th>
                  <th v-for="column in consolePermissionColumns" :key="column.key" class="px-3 py-2 text-center">{{ column.label }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="role in roleOptions" :key="role.value" class="rounded-xl border border-white/10 bg-black/20">
                  <td class="px-3 py-3 font-medium">{{ role.label }}</td>
                  <td v-for="column in consolePermissionColumns" :key="column.key" class="px-3 py-3 text-center">
                    <input :aria-label="role.value + '-' + column.key" type="checkbox" :checked="app.consoleDraft.permissions[role.value][column.key]" @change="app.updatePermission(role.value, column.key, $event.target.checked)" />
                  </td>
                </tr>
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
                <input aria-label="low_stock_enabled" type="checkbox" :checked="app.consoleDraft.alerts.low_stock_enabled" @change="app.updateAlert('low_stock_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="flex items-center justify-between gap-2">
                <span>待审核提醒</span>
                <input aria-label="pending_review_enabled" type="checkbox" :checked="app.consoleDraft.alerts.pending_review_enabled" @change="app.updateAlert('pending_review_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="flex items-center justify-between gap-2">
                <span>超期未结算提醒</span>
                <input aria-label="settlement_overdue_enabled" type="checkbox" :checked="app.consoleDraft.alerts.settlement_overdue_enabled" @change="app.updateAlert('settlement_overdue_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
              <div class="mb-2">超期宽限天数</div>
              <input aria-label="settlement_overdue_grace_days" class="input" :value="String(app.consoleDraft.alerts.settlement_overdue_grace_days)" @input="app.updateAlert('settlement_overdue_grace_days', Number($event.target.value || '0'))" />
            </label>
          </div>
        </article>
      </template>
      <div v-else class="rounded-2xl border border-white/10 bg-white/5 p-6 text-sm text-white/60">正在加载控制台配置...</div>
    </section>
  `,
  setup() {
    return { consolePermissionColumns, roleOptions }
  },
})
