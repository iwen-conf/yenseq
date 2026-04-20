// @ts-nocheck
import { ElAlert, ElButton, ElCard, ElEmpty, ElInput, ElOption, ElSelect, ElTag } from 'element-plus'
import { defineComponent } from 'vue'

import { accountStatusBadgeColor, accountStatusLabel, emptyPartyForm, emptyProductForm, formatDate, formatMoney, roleOptions } from '../../src/workspace/helpers'
import { consolePermissionColumns } from '../page-constants'

const masterTabs = [
  { key: 'products', label: '商品' },
  { key: 'suppliers', label: '供应商' },
  { key: 'customers', label: '客户' },
]

const masterStatusOptions = [
  { label: '启用中', value: 'active' },
  { label: '已停用', value: 'inactive' },
]

const consoleAlertItems = [
  { key: 'low_stock_enabled', label: '低库存预警', copy: '库存阈值命中后进入工作台提醒。' },
  { key: 'pending_review_enabled', label: '待审核提醒', copy: '待审批单据会直接进入总览预警区。' },
  { key: 'settlement_overdue_enabled', label: '超期未结算提醒', copy: '逾期账款会按宽限天数进入结算预警。' },
]

export const MasterDataPage = defineComponent({
  name: 'MasterDataPage',
  components: { ElAlert, ElButton, ElCard, ElEmpty, ElInput, ElOption, ElSelect, ElTag },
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
        <el-button
          v-for="item in masterTabs"
          :key="item.key"
          :type="app.masterTab === item.key ? 'primary' : 'default'"
          :plain="app.masterTab !== item.key"
          @click="app.masterTab = item.key"
        >
          {{ item.label }}
        </el-button>
      </div>

      <el-card shadow="never">
        <div class="grid gap-3 text-sm text-slate-400 xl:grid-cols-3">
          <div class="cp-surface-card rounded-2xl p-4">仓库：{{ app.warehouses.map((item) => item.name).join('，') || '默认仓' }}</div>
          <div class="cp-surface-card rounded-2xl p-4">商品：{{ app.products.length }} 个</div>
          <div class="cp-surface-card rounded-2xl p-4">客户 / 供应商：{{ app.customers.length }} / {{ app.suppliers.length }}</div>
        </div>
      </el-card>

      <el-card v-if="app.latestImportReport" shadow="never">
        <el-alert v-if="app.latestImportReport.mode === 'repair'" type="info" :closable="false" show-icon class="mb-3">
          <template #title>修复导入助手</template>
          <div class="text-sm">第 {{ app.latestImportReport.repairRound }} 轮修复导入 · 来源 {{ app.latestImportReport.sourceFileName || '修复模板' }}</div>
          <div v-if="app.latestImportReport.previousFailedCount > 0" class="mt-1 text-xs">上一轮失败 {{ app.latestImportReport.previousFailedCount }} 条，本轮仍失败 {{ app.latestImportReport.summary.failed_count }} 条。</div>
        </el-alert>
        <el-alert v-if="app.latestImportReport.mode === 'initial' && app.latestImportReport.summary.failed_count > 0" type="warning" :closable="false" show-icon class="mb-3">
          下载修复模板后，可直接从这里继续导入，系统会自动识别修复轮次。
        </el-alert>

        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="cp-section-title">最近导入结果</div>
            <div class="text-sm text-slate-400">
              新增 {{ app.latestImportReport.summary.created_count }} 条 · 更新 {{ app.latestImportReport.summary.updated_count }} 条 · 失败 {{ app.latestImportReport.summary.failed_count }} 条 · 跳过 {{ app.latestImportReport.summary.skipped_count }} 条
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <input v-if="app.latestImportReport.summary.failed_count > 0" class="hidden" ref="repairImportInput" type="file" accept=".csv,.xlsx" aria-label="重新导入修复文件" @change="onRepairImport" />
            <el-button v-if="app.latestImportReport.summary.failed_count > 0" plain @click="app.downloadFailedImportRows">下载修复模板</el-button>
            <el-button v-if="app.latestImportReport.summary.failed_count > 0" plain @click="$refs.repairImportInput.click()">重新导入修复文件</el-button>
            <div class="text-sm text-slate-500">共 {{ app.latestImportReport.summary.total_rows }} 行</div>
          </div>
        </div>

        <div class="space-y-2">
          <div v-for="item in app.latestImportReport.summary.items" :key="item.row_no + item.action + (item.name || '')" class="cp-surface-card rounded-2xl p-4 text-sm">
            <div class="font-medium">
              第 {{ item.row_no }} 行 · {{ item.action === 'CREATED' ? '新增' : item.action === 'UPDATED' ? '更新' : item.action === 'FAILED' ? '失败' : '跳过' }}<template v-if="item.name"> · {{ item.name }}</template>
            </div>
            <div class="mt-1 text-slate-400">{{ item.message }}</div>
          </div>
        </div>
      </el-card>

      <section v-if="app.masterTab === 'products'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <el-card shadow="never">
          <template #header><div class="cp-section-title">商品主数据</div></template>
          <div class="grid gap-3 xl:grid-cols-2">
            <el-input v-model="app.productForm.name" aria-label="名称" placeholder="名称" />
            <el-input v-model="app.productForm.sku_code" aria-label="SKU" placeholder="SKU" />
            <el-input v-model="app.productForm.barcode" aria-label="条码" placeholder="条码" />
            <el-input v-model="app.productForm.category_name" aria-label="分类" placeholder="分类" />
            <el-input v-model="app.productForm.unit_name" aria-label="单位" placeholder="单位" />
            <el-input v-model="app.productForm.default_purchase_price" aria-label="采购价" placeholder="采购价" />
            <el-input v-model="app.productForm.default_sale_price" aria-label="销售价" placeholder="销售价" />
            <el-input v-model="app.productForm.default_tax_rate" aria-label="税率" placeholder="税率" />
            <el-input v-model="app.productForm.low_stock_threshold" aria-label="低库存阈值" placeholder="低库存阈值" />
            <el-select aria-label="商品状态" :model-value="app.productForm.status" @change="app.productForm = { ...app.productForm, status: $event }">
              <el-option v-for="option in masterStatusOptions" :key="option.value" :label="option.label" :value="option.value" />
            </el-select>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <el-button type="primary" @click="app.saveProduct">保存</el-button>
            <el-button plain @click="app.productForm = emptyProductForm()">清空表单</el-button>
            <input class="hidden" ref="productImportInput" type="file" accept=".csv,.xlsx" aria-label="导入商品文件" @change="onProductImport" />
            <el-button plain @click="$refs.productImportInput.click()">导入商品</el-button>
            <el-button plain @click="app.downloadMasterDataTemplate('product')">下载商品模板</el-button>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header><div class="cp-section-title">当前数据</div></template>
          <div class="space-y-2">
            <div v-for="item in app.products" :key="item.id" class="cp-surface-card rounded-2xl p-4">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <div class="font-medium">{{ item.name }}</div>
                    <el-tag size="small" :class="accountStatusBadgeColor(item.status)">{{ accountStatusLabel(item.status) }}</el-tag>
                  </div>
                  <div class="mt-1 text-sm text-slate-400">{{ item.sku_code || '未设编码' }} · {{ item.category_name || '未分类' }} · 阈值 {{ item.low_stock_threshold || 0 }}</div>
                  <div class="mt-1 text-xs text-slate-500">采购 {{ formatMoney(item.default_purchase_price_cents) }} · 销售 {{ formatMoney(item.default_sale_price_cents) }} · 单位 {{ item.unit_name || '件' }}</div>
                </div>
                <el-button plain @click="app.editProduct(item)">编辑</el-button>
              </div>
            </div>
            <el-empty v-if="app.products.length === 0" description="暂无商品数据。" />
          </div>
        </el-card>
      </section>

      <section v-if="app.masterTab === 'suppliers'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <el-card shadow="never">
          <template #header><div class="cp-section-title">供应商主数据</div></template>
          <div class="grid gap-3 xl:grid-cols-2">
            <el-input v-model="app.supplierForm.name" aria-label="供应商名称" placeholder="名称" />
            <el-input v-model="app.supplierForm.contact_name" aria-label="供应商联系人" placeholder="联系人" />
            <el-input v-model="app.supplierForm.phone" aria-label="供应商电话" placeholder="电话" />
            <el-input v-model="app.supplierForm.email" aria-label="供应商邮箱" placeholder="邮箱" />
            <el-input v-model="app.supplierForm.tax_no" aria-label="供应商税号" placeholder="税号" />
            <el-input v-model="app.supplierForm.payment_term_days" aria-label="供应商账期" placeholder="账期（天）" />
            <el-input v-model="app.supplierForm.address" aria-label="供应商地址" placeholder="地址" />
            <el-select aria-label="供应商状态" :model-value="app.supplierForm.status" @change="app.supplierForm = { ...app.supplierForm, status: $event }">
              <el-option v-for="option in masterStatusOptions" :key="option.value" :label="option.label" :value="option.value" />
            </el-select>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <el-button type="primary" @click="app.saveParty('supplier')">保存</el-button>
            <el-button plain @click="app.supplierForm = emptyPartyForm()">清空表单</el-button>
            <input class="hidden" ref="supplierImportInput" type="file" accept=".csv,.xlsx" aria-label="导入供应商文件" @change="onSupplierImport" />
            <el-button plain @click="$refs.supplierImportInput.click()">导入供应商</el-button>
            <el-button plain @click="app.downloadMasterDataTemplate('supplier')">下载供应商模板</el-button>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header><div class="cp-section-title">当前数据</div></template>
          <div class="space-y-2">
            <div v-for="item in app.suppliers" :key="item.id" class="cp-surface-card rounded-2xl p-4">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <div class="font-medium">{{ item.name }}</div>
                    <el-tag size="small" :class="accountStatusBadgeColor(item.status)">{{ accountStatusLabel(item.status) }}</el-tag>
                  </div>
                  <div class="mt-1 text-sm text-slate-400">{{ item.contact_name || '未设置联系人' }} · {{ item.phone || '未设置电话' }} · {{ item.email || '未设置邮箱' }}</div>
                  <div class="mt-1 text-xs text-slate-500">账期 {{ item.payment_term_days || 0 }} 天 · {{ item.tax_no || '未设置税号' }} · {{ item.address || '未设置地址' }}</div>
                </div>
                <el-button plain @click="app.editParty('supplier', item)">编辑</el-button>
              </div>
            </div>
            <el-empty v-if="app.suppliers.length === 0" description="暂无供应商数据。" />
          </div>
        </el-card>
      </section>

      <section v-if="app.masterTab === 'customers'" class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <el-card shadow="never">
          <template #header><div class="cp-section-title">客户主数据</div></template>
          <div class="grid gap-3 xl:grid-cols-2">
            <el-input v-model="app.customerForm.name" aria-label="客户名称" placeholder="名称" />
            <el-input v-model="app.customerForm.contact_name" aria-label="客户联系人" placeholder="联系人" />
            <el-input v-model="app.customerForm.phone" aria-label="客户电话" placeholder="电话" />
            <el-input v-model="app.customerForm.email" aria-label="客户邮箱" placeholder="邮箱" />
            <el-input v-model="app.customerForm.tax_no" aria-label="客户税号" placeholder="税号" />
            <el-input v-model="app.customerForm.payment_term_days" aria-label="客户账期" placeholder="账期（天）" />
            <el-input v-model="app.customerForm.address" aria-label="客户地址" placeholder="地址" />
            <el-select aria-label="客户状态" :model-value="app.customerForm.status" @change="app.customerForm = { ...app.customerForm, status: $event }">
              <el-option v-for="option in masterStatusOptions" :key="option.value" :label="option.label" :value="option.value" />
            </el-select>
          </div>
          <div class="mt-3 flex flex-wrap gap-2">
            <el-button type="primary" @click="app.saveParty('customer')">保存</el-button>
            <el-button plain @click="app.customerForm = emptyPartyForm()">清空表单</el-button>
            <input class="hidden" ref="customerImportInput" type="file" accept=".csv,.xlsx" aria-label="导入客户文件" @change="onCustomerImport" />
            <el-button plain @click="$refs.customerImportInput.click()">导入客户</el-button>
            <el-button plain @click="app.downloadMasterDataTemplate('customer')">下载客户模板</el-button>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header><div class="cp-section-title">当前数据</div></template>
          <div class="space-y-2">
            <div v-for="item in app.customers" :key="item.id" class="cp-surface-card rounded-2xl p-4">
              <div class="flex items-center justify-between gap-3">
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <div class="font-medium">{{ item.name }}</div>
                    <el-tag size="small" :class="accountStatusBadgeColor(item.status)">{{ accountStatusLabel(item.status) }}</el-tag>
                  </div>
                  <div class="mt-1 text-sm text-slate-400">{{ item.contact_name || '未设置联系人' }} · {{ item.phone || '未设置电话' }} · {{ item.email || '未设置邮箱' }}</div>
                  <div class="mt-1 text-xs text-slate-500">账期 {{ item.payment_term_days || 0 }} 天 · {{ item.tax_no || '未设置税号' }} · {{ item.address || '未设置地址' }}</div>
                </div>
                <el-button plain @click="app.editParty('customer', item)">编辑</el-button>
              </div>
            </div>
            <el-empty v-if="app.customers.length === 0" description="暂无客户数据。" />
          </div>
        </el-card>
      </section>
    </section>
  `,
  setup() {
    return { accountStatusBadgeColor, accountStatusLabel, emptyPartyForm, emptyProductForm, formatMoney, masterStatusOptions, masterTabs }
  },
})

export const ConsolePage = defineComponent({
  name: 'ConsolePage',
  components: { ElButton, ElCard, ElEmpty, ElInput, ElTag },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div v-if="app.consoleDraft" class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">角色档位</div>
          <div class="cp-mini-value">{{ roleOptions.length }}</div>
          <div class="cp-mini-copy">控制台当前覆盖所有者、管理员、采购、销售、仓库和审计六类角色。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">权限粒度</div>
          <div class="cp-mini-value">{{ consolePermissionColumns.length }}</div>
          <div class="cp-mini-copy">录单、提交、审核、作废、导出、结算、审计和成员治理均已拆到独立开关。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">生效预警</div>
          <div class="cp-mini-value">{{ consoleAlertItems.filter((item) => app.consoleDraft.alerts[item.key]).length }}</div>
          <div class="cp-mini-copy">当前开启的工作台预警策略数，可直接影响总览提醒区。</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">配置状态</div>
          <div class="cp-mini-value">{{ app.consoleDraft.updated_at ? '已保存' : '草稿中' }}</div>
          <div class="cp-mini-copy">{{ app.consoleDraft.updated_by || '尚未记录更新人' }} · {{ formatDate(app.consoleDraft.updated_at) }}</div>
        </div>
      </div>

      <el-card shadow="never">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <div class="cp-section-title">高级管理控制台</div>
            <div class="text-sm text-slate-400">集中管理角色能力边界和预警策略。</div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <el-tag
              v-for="item in app.consoleDraft ? consoleAlertItems.filter((entry) => app.consoleDraft.alerts[entry.key]) : []"
              :key="item.key"
              effect="plain"
              type="primary"
            >
              {{ item.label }}
            </el-tag>
          </div>
          <div class="flex gap-2">
            <el-button plain @click="app.resetAdminConsoleDraft">重置草稿</el-button>
            <el-button type="primary" @click="app.saveAdminConsoleSettings">保存控制台</el-button>
          </div>
        </div>
      </el-card>

      <template v-if="app.consoleDraft">
        <el-card shadow="never">
          <div class="grid gap-4 xl:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]">
            <div class="cp-surface-card rounded-2xl p-4">
              <div class="cp-section-title">配置说明</div>
              <div class="mt-2 text-sm leading-7 text-slate-400">
                当前控制台直接决定工作台按钮、导出能力、结算入口、成员治理和总览预警。保存后会即时影响当前租户下的前端展示与后端权限判断。
              </div>
            </div>
            <div class="cp-surface-card rounded-2xl p-4">
              <div class="cp-section-title">更新记录</div>
              <div class="mt-2 text-sm text-slate-400">最近更新人：{{ app.consoleDraft.updated_by || '未记录' }}</div>
              <div class="mt-1 text-sm text-slate-400">最近更新时间：{{ formatDate(app.consoleDraft.updated_at) }}</div>
              <div class="mt-3 flex flex-wrap gap-2">
                <el-tag v-for="item in consoleAlertItems" :key="item.key" effect="plain" :type="app.consoleDraft.alerts[item.key] ? 'success' : 'info'">
                  {{ item.label }} {{ app.consoleDraft.alerts[item.key] ? '开启' : '关闭' }}
                </el-tag>
              </div>
            </div>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header><div class="cp-section-title">角色权限矩阵</div></template>
          <div class="mb-3 flex flex-wrap items-center justify-between gap-2 text-sm text-slate-400">
            <div>首列为角色，横向列为可独立开关的能力点。所有更改保存后立即生效。</div>
            <div>共 {{ consolePermissionColumns.length }} 个能力列</div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-max border-separate border-spacing-y-2 text-sm">
              <thead>
                <tr class="text-left text-slate-500">
                  <th class="sticky left-0 z-10 rounded-l-xl bg-slate-950/95 px-3 py-2 backdrop-blur">角色</th>
                  <th v-for="column in consolePermissionColumns" :key="column.key" class="whitespace-nowrap px-3 py-2 text-center">{{ column.label }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="role in roleOptions" :key="role.value" class="rounded-xl border border-slate-700/50 bg-slate-950/45">
                  <td class="sticky left-0 z-10 rounded-l-xl bg-slate-950/95 px-3 py-3 font-medium backdrop-blur">{{ role.label }}</td>
                  <td v-for="column in consolePermissionColumns" :key="column.key" class="px-3 py-3 text-center">
                    <input class="cp-native-check" :aria-label="role.value + '-' + column.key" type="checkbox" :checked="app.consoleDraft.permissions[role.value][column.key]" @change="app.updatePermission(role.value, column.key, $event.target.checked)" />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header><div class="cp-section-title">预警策略</div></template>
          <div class="grid gap-4 xl:grid-cols-2">
            <label class="cp-surface-card rounded-2xl p-4 text-sm">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div>低库存预警</div>
                  <div class="mt-1 text-xs text-slate-500">库存阈值触发后进入工作台预警区。</div>
                </div>
                <input class="cp-native-check" aria-label="low_stock_enabled" type="checkbox" :checked="app.consoleDraft.alerts.low_stock_enabled" @change="app.updateAlert('low_stock_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="cp-surface-card rounded-2xl p-4 text-sm">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div>待审核提醒</div>
                  <div class="mt-1 text-xs text-slate-500">采购、销售、退货、盘点和调整待审时进入总览提醒。</div>
                </div>
                <input class="cp-native-check" aria-label="pending_review_enabled" type="checkbox" :checked="app.consoleDraft.alerts.pending_review_enabled" @change="app.updateAlert('pending_review_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="cp-surface-card rounded-2xl p-4 text-sm">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div>超期未结算提醒</div>
                  <div class="mt-1 text-xs text-slate-500">按宽限天数识别应收应付逾期并推送到工作台。</div>
                </div>
                <input class="cp-native-check" aria-label="settlement_overdue_enabled" type="checkbox" :checked="app.consoleDraft.alerts.settlement_overdue_enabled" @change="app.updateAlert('settlement_overdue_enabled', $event.target.checked)" />
              </div>
            </label>
            <label class="cp-surface-card rounded-2xl p-4 text-sm">
              <div class="mb-2">超期宽限天数</div>
              <div class="mb-2 text-xs text-slate-500">填 0 表示到期当天即进入逾期提醒。</div>
              <el-input aria-label="settlement_overdue_grace_days" :model-value="String(app.consoleDraft.alerts.settlement_overdue_grace_days)" @input="app.updateAlert('settlement_overdue_grace_days', Number($event || '0'))" />
            </label>
          </div>
        </el-card>
      </template>

      <el-empty v-else description="正在加载控制台配置..." />
    </section>
  `,
  setup() {
    return { consoleAlertItems, consolePermissionColumns, formatDate, roleOptions }
  },
})
