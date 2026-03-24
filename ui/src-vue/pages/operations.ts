// @ts-nocheck
import { defineComponent } from 'vue'

import { accountStatusBadgeColor, accountStatusLabel, auditActionLabel, auditSummary, auditTargetLabel, formatDate, formatMoney, isInternalSettlementAttachment, roleLabel, roleOptions, settlementAttachmentLabel, statusLabel } from '../../src/workspace/helpers'

export const SettlementPage = defineComponent({
  name: 'SettlementPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1.2fr)_420px]">
      <div class="space-y-4">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">应收账款</div>
          <div class="space-y-2">
            <button
              v-for="item in app.receivables"
              :key="item.id"
              class="w-full rounded-xl border px-3 py-3 text-left"
              :class="app.selectedLedgerId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'"
              @click="app.loadLedgerTransactions(item.id)"
            >
              <div class="flex items-center justify-between">
                <div class="font-medium">{{ item.counterparty_name }}</div>
                <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(item.status) }}</span>
              </div>
              <div class="mt-1 text-sm text-white/60">{{ item.source_doc_no }} · 未结 {{ formatMoney(item.amount_outstanding_cents) }} · 到期 {{ formatDate(item.due_at) }}</div>
            </button>
          </div>
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="mb-3 text-lg font-semibold">应付账款</div>
          <div class="space-y-2">
            <button
              v-for="item in app.payables"
              :key="item.id"
              class="w-full rounded-xl border px-3 py-3 text-left"
              :class="app.selectedLedgerId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'"
              @click="app.loadLedgerTransactions(item.id)"
            >
              <div class="flex items-center justify-between">
                <div class="font-medium">{{ item.counterparty_name }}</div>
                <span class="rounded-full border px-2 py-1 text-xs border-white/10 bg-white/10">{{ statusLabel(item.status) }}</span>
              </div>
              <div class="mt-1 text-sm text-white/60">{{ item.source_doc_no }} · 未结 {{ formatMoney(item.amount_outstanding_cents) }} · 到期 {{ formatDate(item.due_at) }}</div>
            </button>
          </div>
        </article>
      </div>

      <div class="space-y-4">
        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="text-lg font-semibold">账款操作</div>
          <template v-if="app.selectedLedger">
            <div class="mt-4 space-y-3">
              <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                <div class="font-medium">{{ app.selectedLedger.counterparty_name }}</div>
                <div class="mt-1 text-sm text-white/60">{{ app.selectedLedger.source_doc_no }} · 未结 {{ formatMoney(app.selectedLedger.amount_outstanding_cents) }} · 到期 {{ formatDate(app.selectedLedger.due_at) }}</div>
              </div>
              <label class="block text-sm text-white/70">
                <div class="mb-1">金额（元）</div>
                <input class="input" :value="app.settlementAmount" @input="app.settlementAmount = $event.target.value" />
              </label>
              <label class="block text-sm text-white/70">
                <div class="mb-1">备注</div>
                <input class="input" :value="app.settlementRemark" @input="app.settlementRemark = $event.target.value" />
              </label>
              <label class="block text-sm text-white/70">
                <div class="mb-1">凭证附件</div>
                <textarea class="input min-h-[96px]" :value="app.settlementAttachments" placeholder="每行一条，可填回单号、文件名或链接" @input="app.settlementAttachments = $event.target.value" />
              </label>
              <input ref="settlementUploadInput" class="hidden" type="file" accept=".pdf,.jpg,.jpeg,.png,.webp" aria-label="上传凭证文件" @change="onUploadFile" />
              <div class="flex flex-wrap items-center gap-2">
                <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" :disabled="!app.canManageSettlement || app.settlementAttachmentUploading" @click="$refs.settlementUploadInput.click()">
                  {{ app.settlementAttachmentUploading ? '上传中...' : '上传图片 / PDF' }}
                </button>
                <div class="text-xs text-white/45">支持 JPG、PNG、WEBP 和 PDF，单文件不超过 10 MB。</div>
              </div>
              <div v-if="app.uploadedSettlementAttachments.length" class="rounded-xl border border-white/10 bg-black/20 p-3">
                <div class="mb-2 text-sm font-medium">待提交凭证</div>
                <div class="flex flex-wrap gap-2">
                  <div v-for="attachment in app.uploadedSettlementAttachments" :key="attachment.url" class="flex items-center gap-2 rounded-full border border-cyan-400/20 bg-cyan-500/10 px-3 py-1 text-xs text-cyan-50">
                    <button class="hover:underline" @click="app.openSettlementVoucher(attachment.url)">{{ attachment.name }}</button>
                    <button class="text-cyan-100/70 hover:text-cyan-50" @click="app.removeUploadedSettlementVoucher(attachment.url)">移除</button>
                  </div>
                </div>
              </div>
              <div class="flex gap-2">
                <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canManageSettlement || app.selectedLedger.direction !== 'RECEIVABLE'" @click="app.saveSettlement('receipt')">登记收款</button>
                <button class="rounded-xl bg-amber-400 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canManageSettlement || app.selectedLedger.direction !== 'PAYABLE'" @click="app.saveSettlement('payment')">登记付款</button>
              </div>
              <div class="space-y-2">
                <div class="text-sm font-medium">流水记录</div>
                <div v-for="item in app.ledgerTransactions" :key="item.id" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                  <div>{{ item.direction === 'RECEIPT' ? '收款' : '付款' }} · {{ formatMoney(item.amount_cents) }}</div>
                  <div class="mt-1 text-white/60">{{ formatDate(item.occurred_at) }} · {{ item.remark || '无备注' }}</div>
                  <div v-if="(item.attachments || []).length" class="mt-2 flex flex-wrap gap-2">
                    <template v-for="attachment in item.attachments || []" :key="attachment">
                      <button v-if="isInternalSettlementAttachment(attachment)" class="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-1 text-xs text-cyan-100 hover:bg-cyan-500/20" @click="app.openSettlementVoucher(attachment)">{{ settlementAttachmentLabel(attachment) }}</button>
                      <a v-else-if="/^https?:\\/\\//i.test(attachment)" class="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-1 text-xs text-cyan-100 hover:bg-cyan-500/20" :href="attachment" target="_blank" rel="noreferrer">打开凭证</a>
                      <span v-else class="rounded-full border border-white/10 bg-white/5 px-2 py-1 text-xs text-white/75">{{ attachment }}</span>
                    </template>
                  </div>
                </div>
              </div>
            </div>
          </template>
          <div v-else class="mt-3 text-sm text-white/50">左侧选择一条应收或应付后，可以查看流水并登记收付款。</div>
        </article>

        <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-lg font-semibold">对账摘要</div>
            <div class="flex flex-wrap gap-2">
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.exportReconciliation('customers')">导出客户对账单</button>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.exportReconciliation('suppliers')">导出供应商对账单</button>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.loadSettlementView">刷新</button>
            </div>
          </div>
          <div class="mt-3 space-y-4">
            <div>
              <div class="mb-2 text-sm font-medium text-white/70">客户</div>
              <div class="space-y-2">
                <div v-for="item in app.customerSummary" :key="item.counterparty_name" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                  <div class="font-medium">{{ item.counterparty_name }}</div>
                  <div class="mt-1 text-white/60">应收未结 {{ formatMoney(item.receivable_outstanding_cents) }} · 应付未结 {{ formatMoney(item.payable_outstanding_cents) }}</div>
                  <div class="mt-1 text-white/45">净未结 {{ formatMoney(item.net_outstanding_cents) }} · 待处理 {{ item.open_ledger_count }} 笔 · 已结 {{ formatMoney(item.amount_settled_cents) }}</div>
                </div>
              </div>
            </div>
            <div>
              <div class="mb-2 text-sm font-medium text-white/70">供应商</div>
              <div class="space-y-2">
                <div v-for="item in app.supplierSummary" :key="item.counterparty_name" class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                  <div class="font-medium">{{ item.counterparty_name }}</div>
                  <div class="mt-1 text-white/60">应收未结 {{ formatMoney(item.receivable_outstanding_cents) }} · 应付未结 {{ formatMoney(item.payable_outstanding_cents) }}</div>
                  <div class="mt-1 text-white/45">净未结 {{ formatMoney(item.net_outstanding_cents) }} · 待处理 {{ item.open_ledger_count }} 笔 · 已结 {{ formatMoney(item.amount_settled_cents) }}</div>
                </div>
              </div>
            </div>
          </div>
        </article>
      </div>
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
    return { formatMoney, formatDate, statusLabel, isInternalSettlementAttachment, settlementAttachmentLabel }
  },
})

export const TeamPage = defineComponent({
  name: 'TeamPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="text-lg font-semibold">成员与权限</div>
          <div class="text-sm text-white/60">当前版本支持创建成员、调整角色，以及启用或停用账号。</div>
        </div>
        <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.loadUsers">刷新</button>
      </div>
      <div class="mb-4 rounded-2xl border border-white/10 bg-black/20 p-4">
        <div class="mb-3 text-sm font-medium text-white/70">邀请成员</div>
        <div class="grid gap-3 xl:grid-cols-4">
          <label class="block text-sm text-white/70">
            <div class="mb-1">邮箱</div>
            <input class="input" :value="app.inviteEmail" @input="app.inviteEmail = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">昵称</div>
            <input class="input" :value="app.inviteNickname" @input="app.inviteNickname = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">临时密码</div>
            <input class="input" type="password" :value="app.invitePassword" @input="app.invitePassword = $event.target.value" />
          </label>
          <label class="block text-sm text-white/70">
            <div class="mb-1">角色</div>
            <select aria-label="邀请角色" class="input" :value="app.inviteRole" @change="app.inviteRole = $event.target.value">
              <option v-for="option in roleOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
          </label>
        </div>
        <div class="mt-3">
          <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" :disabled="!app.canManageUsers" @click="app.inviteUser">邀请成员</button>
        </div>
      </div>
      <div class="space-y-2">
        <div v-for="user in app.users" :key="user.id" class="flex flex-col gap-3 rounded-xl border border-white/10 bg-black/20 p-4 xl:flex-row xl:items-center">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <div class="font-medium">{{ user.nickname }}</div>
              <span class="rounded-full border px-2 py-1 text-xs" :class="accountStatusBadgeColor(user.status)">{{ accountStatusLabel(user.status) }}</span>
            </div>
            <div class="text-sm text-white/60">{{ user.email }}</div>
          </div>
          <div class="text-sm text-white/60">{{ formatDate(user.created_at) }}</div>
          <div class="flex flex-wrap items-center gap-2">
            <input class="rounded-xl border border-white/10 bg-[#0b1220] px-3 py-2 text-sm" type="password" :aria-label="user.email + ' 新密码'" :value="app.passwordDrafts[user.id] || ''" @input="app.passwordDrafts = { ...app.passwordDrafts, [user.id]: $event.target.value }" />
            <select class="rounded-xl border border-white/10 bg-[#0b1220] px-3 py-2" :aria-label="user.email + ' 角色'" :value="user.role" :disabled="!app.canManageUsers" @change="app.saveUserRole(user.id, $event.target.value)">
              <option v-for="option in roleOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <button class="rounded-xl border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" :aria-label="user.email + ' 重置密码'" :disabled="!app.canManageUsers" @click="app.resetPassword(user.id)">重置密码</button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" :aria-label="user.email + ' ' + (user.status === 'inactive' ? '启用账号' : '停用账号')" :disabled="!app.canManageUsers || app.currentUser?.id === user.id" @click="app.saveUserStatus(user.id, user.status === 'inactive' ? 'active' : 'inactive')">
              {{ user.status === 'inactive' ? '启用账号' : '停用账号' }}
            </button>
          </div>
        </div>
      </div>
    </section>
  `,
  setup() {
    return { formatDate, roleLabel, roleOptions, accountStatusBadgeColor, accountStatusLabel }
  },
})

export const AuditPage = defineComponent({
  name: 'AuditPage',
  props: { app: { type: Object, required: true } },
  template: `
    <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <div class="text-lg font-semibold">操作记录</div>
          <div class="text-sm text-white/60">查看创建、提交、审核、作废和收付款等关键动作。</div>
        </div>
        <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.loadAuditLogs">刷新</button>
      </div>
      <div class="space-y-2">
        <div v-for="log in app.auditLogs" :key="log.id" class="rounded-xl border border-white/10 bg-black/20 p-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="font-medium">{{ auditActionLabel(log.action) }}</div>
            <div class="text-sm text-white/60">{{ formatDate(log.created_at) }}</div>
          </div>
          <div class="mt-1 text-sm text-white/60">{{ auditTargetLabel(log) }}</div>
          <div class="mt-2 text-sm text-white/45">{{ auditSummary(log) }}</div>
        </div>
        <div v-if="app.auditLogs.length === 0" class="text-sm text-white/50">暂无操作记录。</div>
      </div>
    </section>
  `,
  setup() {
    return { formatDate, auditActionLabel, auditSummary, auditTargetLabel }
  },
})
