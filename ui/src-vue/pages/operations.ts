// @ts-nocheck
import { ElButton, ElCard, ElEmpty, ElForm, ElFormItem, ElInput, ElOption, ElSelect, ElTag } from 'element-plus'
import { defineComponent } from 'vue'

import { accountStatusBadgeColor, accountStatusLabel, auditActionLabel, auditSummary, auditTargetLabel, formatDate, formatMoney, isInternalSettlementAttachment, roleLabel, roleOptions, settlementAttachmentLabel, settlementStatusBadgeColor, settlementStatusLabel, statusLabel } from '../../src/workspace/helpers'

export const SettlementPage = defineComponent({
  name: 'SettlementPage',
  components: { ElButton, ElCard, ElEmpty, ElForm, ElFormItem, ElInput, ElTag },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">应收笔数</div>
          <div class="cp-mini-value">{{ app.receivables.length }}</div>
          <div class="cp-mini-copy">当前需要处理的客户往来笔数</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">应付笔数</div>
          <div class="cp-mini-value">{{ app.payables.length }}</div>
          <div class="cp-mini-copy">当前需要处理的供应商往来笔数</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">客户摘要</div>
          <div class="cp-mini-value">{{ app.customerSummary.length }}</div>
          <div class="cp-mini-copy">客户往来汇总已装载到当前页面</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">供应商摘要</div>
          <div class="cp-mini-value">{{ app.supplierSummary.length }}</div>
          <div class="cp-mini-copy">供应商往来汇总已装载到当前页面</div>
        </div>
      </div>

      <section class="grid gap-4 xl:grid-cols-[minmax(0,1.2fr)_420px]">
      <div class="space-y-4">
        <article>
        <el-card shadow="never">
          <div class="mb-3 cp-section-title">应收账款</div>
          <div class="space-y-2">
            <el-button
              v-for="item in app.receivables"
              :key="item.id"
              class="!ml-0 !h-auto !justify-start w-full !rounded-2xl !border-slate-700/50 !bg-slate-950/40 !px-4 !py-3 text-left"
              :type="app.selectedLedgerId === item.id ? 'primary' : 'default'"
              :plain="app.selectedLedgerId !== item.id"
              @click="app.loadLedgerTransactions(item.id)"
            >
              <div class="flex items-center justify-between">
                <div class="font-medium">{{ item.counterparty_name }}</div>
                <el-tag size="small" effect="plain" :class="settlementStatusBadgeColor(item.status)">{{ settlementStatusLabel(item.status) }}</el-tag>
              </div>
              <div class="mt-1 text-sm text-slate-400">{{ item.source_doc_no }} · 未结 {{ formatMoney(item.amount_outstanding_cents) }} · 到期 {{ formatDate(item.due_at) }}</div>
            </el-button>
            <el-empty v-if="app.receivables.length === 0" description="暂无应收账款。" />
          </div>
        </el-card>
        </article>

        <article>
        <el-card shadow="never">
          <div class="mb-3 cp-section-title">应付账款</div>
          <div class="space-y-2">
            <el-button
              v-for="item in app.payables"
              :key="item.id"
              class="!ml-0 !h-auto !justify-start w-full !rounded-2xl !border-slate-700/50 !bg-slate-950/40 !px-4 !py-3 text-left"
              :type="app.selectedLedgerId === item.id ? 'primary' : 'default'"
              :plain="app.selectedLedgerId !== item.id"
              @click="app.loadLedgerTransactions(item.id)"
            >
              <div class="flex items-center justify-between">
                <div class="font-medium">{{ item.counterparty_name }}</div>
                <el-tag size="small" effect="plain" :class="settlementStatusBadgeColor(item.status)">{{ settlementStatusLabel(item.status) }}</el-tag>
              </div>
              <div class="mt-1 text-sm text-slate-400">{{ item.source_doc_no }} · 未结 {{ formatMoney(item.amount_outstanding_cents) }} · 到期 {{ formatDate(item.due_at) }}</div>
            </el-button>
            <el-empty v-if="app.payables.length === 0" description="暂无应付账款。" />
          </div>
        </el-card>
        </article>
      </div>

      <div class="space-y-4">
        <article>
        <el-card shadow="never">
          <div class="cp-section-title">账款操作</div>
          <template v-if="app.selectedLedger">
            <div class="mt-4 space-y-3">
              <div class="cp-surface-card rounded-2xl p-4">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="font-medium">{{ app.selectedLedger.counterparty_name }}</div>
                  <div class="flex flex-wrap gap-2">
                    <el-tag size="small" effect="plain">{{ app.selectedLedger.direction === 'RECEIVABLE' ? '应收' : '应付' }}</el-tag>
                    <el-tag size="small" effect="plain" :class="settlementStatusBadgeColor(app.selectedLedger.status)">{{ settlementStatusLabel(app.selectedLedger.status) }}</el-tag>
                  </div>
                </div>
                <div class="mt-1 text-sm text-slate-400">{{ app.selectedLedger.source_doc_no }} · 未结 {{ formatMoney(app.selectedLedger.amount_outstanding_cents) }} · 到期 {{ formatDate(app.selectedLedger.due_at) }}</div>
              </div>
              <div class="grid gap-3 sm:grid-cols-3">
                <div class="cp-surface-card rounded-2xl p-4">
                  <div class="text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300/75">账款方向</div>
                  <div class="mt-2 text-lg font-semibold text-slate-50">{{ app.selectedLedger.direction === 'RECEIVABLE' ? '客户收款' : '供应商付款' }}</div>
                </div>
                <div class="cp-surface-card rounded-2xl p-4">
                  <div class="text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300/75">流水条数</div>
                  <div class="mt-2 text-lg font-semibold text-slate-50">{{ app.ledgerTransactions.length }}</div>
                </div>
                <div class="cp-surface-card rounded-2xl p-4">
                  <div class="text-xs font-semibold uppercase tracking-[0.18em] text-cyan-300/75">待提交凭证</div>
                  <div class="mt-2 text-lg font-semibold text-slate-50">{{ app.uploadedSettlementAttachments.length }}</div>
                </div>
              </div>
              <div class="cp-surface-card rounded-2xl p-4 text-sm text-slate-400">
                当前账款支持图片或 PDF 凭证。上传后会先进入待提交区，点击登记收款或登记付款后才会写入流水。
              </div>
              <el-form label-position="top">
                <el-form-item label="金额（元）">
                  <el-input v-model="app.settlementAmount" aria-label="金额（元）" />
                </el-form-item>
                <el-form-item label="备注">
                  <el-input v-model="app.settlementRemark" aria-label="备注" />
                </el-form-item>
                <el-form-item label="凭证附件">
                  <el-input v-model="app.settlementAttachments" aria-label="凭证附件" type="textarea" :rows="4" placeholder="每行一条，可填回单号、文件名或链接" />
                </el-form-item>
              </el-form>
              <input ref="settlementUploadInput" class="hidden" type="file" accept=".pdf,.jpg,.jpeg,.png,.webp" aria-label="上传凭证文件" @change="onUploadFile" />
              <div class="flex flex-wrap items-center gap-2">
                <el-button plain :disabled="!app.canManageSettlement || app.settlementAttachmentUploading" @click="$refs.settlementUploadInput.click()">
                  {{ app.settlementAttachmentUploading ? '上传中...' : '上传图片 / PDF' }}
                </el-button>
                <div class="text-xs text-slate-500">支持 JPG、PNG、WEBP 和 PDF，单文件不超过 10 MB。</div>
              </div>
              <div v-if="!app.canManageSettlement" class="rounded-2xl border border-amber-400/20 bg-amber-500/10 p-4 text-sm text-amber-100">
                当前角色只有查看权限，无法提交收付款登记。
              </div>
              <div v-if="app.uploadedSettlementAttachments.length" class="cp-surface-card rounded-2xl p-4">
                <div class="mb-2 text-sm font-medium">待提交凭证</div>
                <div class="flex flex-wrap gap-2">
                  <div v-for="attachment in app.uploadedSettlementAttachments" :key="attachment.url" class="flex items-center gap-2 rounded-full border border-cyan-400/20 bg-cyan-500/10 px-3 py-1 text-xs text-cyan-50">
                    <el-button text type="primary" @click="app.openSettlementVoucher(attachment.url)">{{ attachment.name }}</el-button>
                    <el-button text @click="app.removeUploadedSettlementVoucher(attachment.url)">移除</el-button>
                  </div>
                </div>
              </div>
              <div class="flex gap-2">
                <el-button type="success" :disabled="!app.canManageSettlement || app.selectedLedger.direction !== 'RECEIVABLE'" @click="app.saveSettlement('receipt')">登记收款</el-button>
                <el-button type="warning" :disabled="!app.canManageSettlement || app.selectedLedger.direction !== 'PAYABLE'" @click="app.saveSettlement('payment')">登记付款</el-button>
              </div>
              <div class="space-y-2">
                <div class="text-sm font-medium">流水记录</div>
                <div v-for="item in app.ledgerTransactions" :key="item.id" class="cp-surface-card rounded-2xl p-4 text-sm">
                  <div>{{ item.direction === 'RECEIPT' ? '收款' : '付款' }} · {{ formatMoney(item.amount_cents) }}</div>
                  <div class="mt-1 text-slate-400">{{ formatDate(item.occurred_at) }} · {{ item.remark || '无备注' }}</div>
                  <div v-if="(item.attachments || []).length" class="mt-2 flex flex-wrap gap-2">
                    <template v-for="attachment in item.attachments || []" :key="attachment">
                      <el-button v-if="isInternalSettlementAttachment(attachment)" text type="primary" @click="app.openSettlementVoucher(attachment)">{{ settlementAttachmentLabel(attachment) }}</el-button>
                      <a v-else-if="/^https?:\\/\\//i.test(attachment)" class="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-1 text-xs text-cyan-100 hover:bg-cyan-500/20" :href="attachment" target="_blank" rel="noreferrer">打开凭证</a>
                      <span v-else class="cp-pill-muted rounded-full px-2 py-1 text-xs">{{ attachment }}</span>
                    </template>
                  </div>
                </div>
                <el-empty v-if="app.ledgerTransactions.length === 0" description="暂无流水记录。" />
              </div>
            </div>
          </template>
          <el-empty v-else description="左侧选择一条应收或应付后，可以查看流水并登记收付款。" />
        </el-card>
        </article>

        <article>
        <el-card shadow="never">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="cp-section-title">对账摘要</div>
            <div class="flex flex-wrap gap-2">
              <el-button plain @click="app.exportReconciliation('customers')">导出客户对账单</el-button>
              <el-button plain @click="app.exportReconciliation('suppliers')">导出供应商对账单</el-button>
              <el-button plain @click="app.loadSettlementView">刷新</el-button>
            </div>
          </div>
          <div class="mt-3 space-y-4">
            <div>
              <div class="mb-2 text-sm font-medium text-slate-400">客户</div>
              <div class="space-y-2">
                <div v-for="item in app.customerSummary" :key="item.counterparty_name" class="cp-surface-card rounded-2xl p-4 text-sm">
                  <div class="font-medium">{{ item.counterparty_name }}</div>
                  <div class="mt-1 text-slate-400">应收未结 {{ formatMoney(item.receivable_outstanding_cents) }} · 应付未结 {{ formatMoney(item.payable_outstanding_cents) }}</div>
                  <div class="mt-1 text-slate-500">净未结 {{ formatMoney(item.net_outstanding_cents) }} · 待处理 {{ item.open_ledger_count }} 笔 · 已结 {{ formatMoney(item.amount_settled_cents) }}</div>
                </div>
                <el-empty v-if="app.customerSummary.length === 0" description="暂无客户对账摘要。" />
              </div>
            </div>
            <div>
              <div class="mb-2 text-sm font-medium text-slate-400">供应商</div>
              <div class="space-y-2">
                <div v-for="item in app.supplierSummary" :key="item.counterparty_name" class="cp-surface-card rounded-2xl p-4 text-sm">
                  <div class="font-medium">{{ item.counterparty_name }}</div>
                  <div class="mt-1 text-slate-400">应收未结 {{ formatMoney(item.receivable_outstanding_cents) }} · 应付未结 {{ formatMoney(item.payable_outstanding_cents) }}</div>
                  <div class="mt-1 text-slate-500">净未结 {{ formatMoney(item.net_outstanding_cents) }} · 待处理 {{ item.open_ledger_count }} 笔 · 已结 {{ formatMoney(item.amount_settled_cents) }}</div>
                </div>
                <el-empty v-if="app.supplierSummary.length === 0" description="暂无供应商对账摘要。" />
              </div>
            </div>
          </div>
        </el-card>
        </article>
      </div>
      </section>
    </section>
  `,
  methods: {
    onUploadFile(event) {
      const file = event?.target?.files?.[0]
      if (!file) return
      this.app.uploadSettlementVoucher(file)
      event.target.value = ''
    },
  },
  setup() {
    return { formatMoney, formatDate, isInternalSettlementAttachment, settlementAttachmentLabel, settlementStatusBadgeColor, settlementStatusLabel, statusLabel }
  },
})

export const TeamPage = defineComponent({
  name: 'TeamPage',
  components: { ElButton, ElCard, ElEmpty, ElInput, ElOption, ElSelect, ElTag },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-4">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">成员总数</div>
          <div class="cp-mini-value">{{ app.users.length }}</div>
          <div class="cp-mini-copy">当前租户下的本地成员账号数</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">启用账号</div>
          <div class="cp-mini-value">{{ app.users.filter((user) => user.status === 'active').length }}</div>
          <div class="cp-mini-copy">可登录并参与业务流的账号</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--rose">
          <div class="cp-mini-label">停用账号</div>
          <div class="cp-mini-value">{{ app.users.filter((user) => user.status === 'inactive').length }}</div>
          <div class="cp-mini-copy">已停用但仍保留审计痕迹的账号</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">角色覆盖</div>
          <div class="cp-mini-value">{{ [...new Set(app.users.map((user) => user.role))].length }}</div>
          <div class="cp-mini-copy">当前成员分布涉及的角色种类</div>
        </div>
      </div>

      <section>
      <el-card shadow="never">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="cp-section-title">成员与权限</div>
          <div class="text-sm text-slate-400">当前版本支持创建成员、调整角色，以及启用或停用账号。</div>
        </div>
        <el-button plain @click="app.loadUsers">刷新</el-button>
      </div>
      <div class="cp-surface-card mb-4 rounded-2xl p-4">
        <div class="mb-3 text-sm font-medium text-slate-400">邀请成员</div>
        <div class="grid gap-3 xl:grid-cols-4">
          <el-input v-model="app.inviteEmail" aria-label="邮箱" placeholder="邮箱" />
          <el-input v-model="app.inviteNickname" aria-label="昵称" placeholder="昵称" />
          <el-input v-model="app.invitePassword" aria-label="临时密码" type="password" show-password placeholder="临时密码" />
          <label class="cp-form-label block text-sm">
            <div class="mb-1">角色</div>
            <el-select class="w-full" aria-label="邀请角色" :model-value="app.inviteRole" @change="app.inviteRole = $event">
              <el-option v-for="option in roleOptions" :key="option.value" :label="option.label" :value="option.value" />
            </el-select>
          </label>
        </div>
        <div class="mt-3">
          <el-button type="primary" :disabled="!app.canManageUsers" @click="app.inviteUser">邀请成员</el-button>
        </div>
      </div>
      <div class="space-y-2">
        <div v-for="user in app.users" :key="user.id" class="cp-surface-card flex flex-col gap-3 rounded-xl p-4 xl:flex-row xl:items-center">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <div class="font-medium">{{ user.nickname }}</div>
              <el-tag size="small" :class="accountStatusBadgeColor(user.status)">{{ accountStatusLabel(user.status) }}</el-tag>
            </div>
            <div class="text-sm text-slate-400">{{ user.email }}</div>
          </div>
          <div class="text-sm text-slate-400">{{ formatDate(user.created_at) }}</div>
          <div class="flex flex-wrap items-center gap-2">
            <el-input class="w-[180px]" type="password" show-password :aria-label="user.email + ' 新密码'" :model-value="app.passwordDrafts[user.id] || ''" @input="app.passwordDrafts = { ...app.passwordDrafts, [user.id]: $event }" />
            <el-select class="w-[170px]" :aria-label="user.email + ' 角色'" :model-value="user.role" :disabled="!app.canManageUsers" @change="app.saveUserRole(user.id, $event)">
              <el-option v-for="option in roleOptions" :key="option.value" :label="option.label" :value="option.value" />
            </el-select>
            <el-button plain :aria-label="user.email + ' 重置密码'" :disabled="!app.canManageUsers" @click="app.resetPassword(user.id)">重置密码</el-button>
            <el-button plain :aria-label="user.email + ' ' + (user.status === 'inactive' ? '启用账号' : '停用账号')" :disabled="!app.canManageUsers || app.currentUser?.id === user.id" @click="app.saveUserStatus(user.id, user.status === 'inactive' ? 'active' : 'inactive')">
              {{ user.status === 'inactive' ? '启用账号' : '停用账号' }}
            </el-button>
          </div>
        </div>
        <el-empty v-if="app.users.length === 0" description="暂无成员数据。" />
      </div>
      </el-card>
      </section>
    </section>
  `,
  setup() {
    return { formatDate, roleLabel, roleOptions, accountStatusBadgeColor, accountStatusLabel }
  },
})

export const AuditPage = defineComponent({
  name: 'AuditPage',
  components: { ElButton, ElCard, ElEmpty },
  props: { app: { type: Object, required: true } },
  template: `
    <section class="space-y-4">
      <div class="cp-summary-grid xl:grid-cols-3">
        <div class="cp-mini-stat cp-mini-stat--sky">
          <div class="cp-mini-label">记录总数</div>
          <div class="cp-mini-value">{{ app.auditLogs.length }}</div>
          <div class="cp-mini-copy">已加载到前端的审计记录条目</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--amber">
          <div class="cp-mini-label">最近 24 小时</div>
          <div class="cp-mini-value">{{ app.auditLogs.filter((log) => Date.now() - new Date(log.created_at).getTime() < 24 * 60 * 60 * 1000).length }}</div>
          <div class="cp-mini-copy">近一天内新增的关键操作记录</div>
        </div>
        <div class="cp-mini-stat cp-mini-stat--emerald">
          <div class="cp-mini-label">对象覆盖</div>
          <div class="cp-mini-value">{{ [...new Set(app.auditLogs.map((log) => log.doc_type))].length }}</div>
          <div class="cp-mini-copy">当前记录涉及的业务对象种类</div>
        </div>
      </div>

      <section>
      <el-card shadow="never">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="cp-section-title">操作记录</div>
          <div class="text-sm text-slate-400">查看创建、提交、审核、作废和收付款等关键动作。</div>
        </div>
        <el-button plain @click="app.loadAuditLogs">刷新</el-button>
      </div>
      <div class="space-y-2">
        <div v-for="log in app.auditLogs" :key="log.id" class="cp-surface-card rounded-2xl p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="font-medium">{{ auditActionLabel(log.action) }}</div>
            <div class="text-sm text-slate-400">{{ formatDate(log.created_at) }}</div>
          </div>
          <div class="mt-1 text-sm text-slate-400">{{ auditTargetLabel(log) }}</div>
          <div class="mt-2 text-sm text-slate-500">{{ auditSummary(log) }}</div>
        </div>
        <el-empty v-if="app.auditLogs.length === 0" description="暂无操作记录。" />
      </div>
      </el-card>
      </section>
    </section>
  `,
  setup() {
    return { formatDate, auditActionLabel, auditSummary, auditTargetLabel }
  },
})
