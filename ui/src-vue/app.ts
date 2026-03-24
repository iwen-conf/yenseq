// @ts-nocheck
import { computed, defineComponent, onMounted } from 'vue'

import { tabs } from '../src/workspace/navigation'
import { roleLabel } from '../src/workspace/helpers'
import { DashboardPage, InventoryPage } from './pages/dashboard'
import { ChatPage, CountPage, AdjustPage, PurchasePage, PurchaseReturnPage, SalesPage, SalesReturnPage } from './pages/documents'
import { SettlementPage, TeamPage, AuditPage } from './pages/operations'
import { MasterDataPage, ConsolePage } from './pages/admin'
import { useAppStore } from './stores/app'

export default defineComponent({
  name: 'CloudPsiVueApp',
  components: {
    AuditPage,
    ChatPage,
    ConsolePage,
    CountPage,
    DashboardPage,
    MasterDataPage,
    PurchaseReturnPage,
    SettlementPage,
    SalesReturnPage,
    TeamPage,
    AdjustPage,
    SalesPage,
    InventoryPage,
    PurchasePage,
  },
  setup() {
    const app = useAppStore()
    const currentUser = computed(() => app.currentUser)
    const visibleTabs = computed(() => tabs.filter((tab) => {
      if (tab.key === 'settlement') return app.canViewSettlement
      if (tab.key === 'console') return app.canAccessConsole
      if (tab.key === 'team') return app.canManageUsers
      if (tab.key === 'audit') return app.canViewAudit
      return true
    }))
    const currentPage = computed(() => {
      if (app.activeTab === 'dashboard') return 'DashboardPage'
      if (app.activeTab === 'chat') return 'ChatPage'
      if (app.activeTab === 'purchase') return 'PurchasePage'
      if (app.activeTab === 'purchaseReturns') return 'PurchaseReturnPage'
      if (app.activeTab === 'sales') return 'SalesPage'
      if (app.activeTab === 'salesReturns') return 'SalesReturnPage'
      if (app.activeTab === 'inventory') return 'InventoryPage'
      if (app.activeTab === 'counts') return 'CountPage'
      if (app.activeTab === 'adjusts') return 'AdjustPage'
      if (app.activeTab === 'masterdata') return 'MasterDataPage'
      if (app.activeTab === 'settlement') return 'SettlementPage'
      if (app.activeTab === 'console') return 'ConsolePage'
      if (app.activeTab === 'team') return 'TeamPage'
      if (app.activeTab === 'audit') return 'AuditPage'
      return null
    })

    onMounted(() => {
      if (typeof window !== 'undefined') {
        window.__cloudpsiStore = app
      }
      app.initialize()
    })

    return {
      app,
      currentUser,
      roleLabel,
      visibleTabs,
      currentPage,
    }
  },
  template: `
    <div class="app-surface min-h-full bg-[#0b1220] text-slate-100">
      <header class="border-b border-white/10 bg-white/5 px-5 py-4 backdrop-blur">
        <div class="flex items-center gap-3">
          <div>
            <div class="text-lg font-semibold">CloudPSI</div>
            <div class="text-xs text-white/50">Vue + Pinia Workspace</div>
          </div>
          <div v-if="app.shellMode === 'workspace' && currentUser" class="ml-auto flex items-center gap-3">
            <div class="rounded-full border border-white/10 bg-white/5 px-3 py-1 text-sm">
              {{ currentUser.nickname }} · {{ roleLabel(currentUser.role) }}
            </div>
            <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" @click="app.handleLogout">
              退出
            </button>
          </div>
        </div>
      </header>

      <main class="mx-auto flex max-w-[1600px] flex-col gap-4 p-4">
        <section v-if="app.shellMode === 'auth'" class="grid gap-4 lg:grid-cols-[360px_minmax(0,1fr)]">
          <div class="rounded-2xl border border-white/10 bg-white/5 p-5">
            <div class="mb-4 text-lg font-semibold">{{ app.authMode === 'login' ? '登录账号' : '创建账号' }}</div>
            <div class="space-y-3">
              <label class="block text-sm text-white/70">
                <div class="mb-1">邮箱</div>
                <input class="input" :value="app.email" @input="app.email = $event.target.value" />
              </label>
              <label class="block text-sm text-white/70">
                <div class="mb-1">密码</div>
                <input class="input" type="password" :value="app.password" @input="app.password = $event.target.value" />
              </label>
              <label v-if="app.authMode === 'register'" class="block text-sm text-white/70">
                <div class="mb-1">昵称</div>
                <input class="input" :value="app.nickname" @input="app.nickname = $event.target.value" />
              </label>
              <button class="w-full rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-60" :disabled="app.authBusy" @click="app.handleAuth">
                {{ app.authMode === 'login' ? '登录' : '注册并进入' }}
              </button>
              <button class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" @click="app.toggleAuthMode">
                {{ app.authMode === 'login' ? '没有账号？去注册' : '已有账号？去登录' }}
              </button>
              <div v-if="app.authError" class="rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-sm text-rose-200">{{ app.authError }}</div>
            </div>
          </div>
          <div class="rounded-2xl border border-white/10 bg-gradient-to-br from-cyan-500/15 via-transparent to-emerald-500/10 p-6">
            <div class="text-sm uppercase tracking-[0.22em] text-cyan-200/80">Vue Migration</div>
            <h1 class="mt-4 max-w-3xl text-4xl font-semibold leading-tight">Vue + Pinia 迁移入口已经切换完成。</h1>
            <p class="mt-4 max-w-3xl text-base leading-7 text-white/70">
              当前主入口已经改为 Vue + Pinia，工作区页面和状态链路也已逐步迁入新的运行层。
            </p>
          </div>
        </section>

        <template v-else>
          <div v-if="app.pageError" class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-4 py-3 text-sm text-amber-100">{{ app.pageError }}</div>
          <div v-if="app.pageNotice" class="rounded-xl border border-emerald-400/20 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-100">{{ app.pageNotice }}</div>

          <nav class="flex flex-wrap gap-2">
            <button
              v-for="tab in visibleTabs"
              :key="tab.key"
              class="rounded-xl px-4 py-2 text-sm font-medium transition"
              :class="app.activeTab === tab.key ? 'bg-white text-slate-950' : 'border border-white/10 bg-white/5 text-white/80 hover:bg-white/10'"
              @click="app.navigateToTab(tab.key)"
            >
              {{ tab.label }}
            </button>
          </nav>

          <div v-if="app.pageBusy" class="text-sm text-white/60">正在更新数据...</div>

          <component v-if="currentPage" :is="currentPage" :app="app" />
          <div v-else class="rounded-2xl border border-white/10 bg-white/5 p-6">
            <div class="text-lg font-semibold">当前标签：{{ app.activeTab }}</div>
            <div class="mt-2 text-sm leading-6 text-white/65">
              这个页面会继续完善，但当前运行时已经完全切换到 Vue + Pinia。
            </div>
          </div>
        </template>
      </main>
    </div>
  `,
})
