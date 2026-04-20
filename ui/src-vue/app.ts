// @ts-nocheck
import { ElNotification } from 'element-plus'
import { computed, defineAsyncComponent, defineComponent, onMounted, watch } from 'vue'

import { tabs } from '../src/workspace/navigation'
import { roleLabel } from '../src/workspace/helpers'
import { useAppStore } from './stores/app'

const pageComponents = {
  DashboardPage: defineAsyncComponent(() => import('./pages/dashboard').then((mod) => mod.DashboardPage)),
  InventoryPage: defineAsyncComponent(() => import('./pages/dashboard').then((mod) => mod.InventoryPage)),
  PurchasePage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.PurchasePage)),
  SalesPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.SalesPage)),
  ChatPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.ChatPage)),
  PurchaseReturnPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.PurchaseReturnPage)),
  SalesReturnPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.SalesReturnPage)),
  CountPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.CountPage)),
  AdjustPage: defineAsyncComponent(() => import('./pages/documents').then((mod) => mod.AdjustPage)),
  SettlementPage: defineAsyncComponent(() => import('./pages/operations').then((mod) => mod.SettlementPage)),
  TeamPage: defineAsyncComponent(() => import('./pages/operations').then((mod) => mod.TeamPage)),
  AuditPage: defineAsyncComponent(() => import('./pages/operations').then((mod) => mod.AuditPage)),
  MasterDataPage: defineAsyncComponent(() => import('./pages/admin').then((mod) => mod.MasterDataPage)),
  ConsolePage: defineAsyncComponent(() => import('./pages/admin').then((mod) => mod.ConsolePage)),
}

const tabMetaByKey = {
  dashboard: {
    eyebrow: 'Workbench',
    summary: '聚合经营概览、趋势、预警和库存动向，用于快速判断当前经营状态。',
    chips: ['经营总览', '实时预警'],
  },
  chat: {
    eyebrow: 'Copilot',
    summary: '通过问答录单和建档，缩短录入路径并保持与单据中心一致的业务结果。',
    chips: ['问答录单', '草稿补全'],
  },
  purchase: {
    eyebrow: 'Documents',
    summary: '聚焦采购草稿、审核和右侧详情区操作，支撑采购入库闭环。',
    chips: ['采购草稿', '审核链路'],
  },
  purchaseReturns: {
    eyebrow: 'Documents',
    summary: '基于已完成原单生成采购退货，联动库存和供应商往来。',
    chips: ['退货原单', '供应商应收'],
  },
  sales: {
    eyebrow: 'Documents',
    summary: '覆盖销售草稿、审核和库存扣减，保证销售出库链路清晰可追踪。',
    chips: ['销售单据', '库存扣减'],
  },
  salesReturns: {
    eyebrow: 'Documents',
    summary: '从销售原单派生退货单，保持客户往来和库存回补一致。',
    chips: ['客户退货', '库存回补'],
  },
  inventory: {
    eyebrow: 'Inventory',
    summary: '查看库存余额和流水台账，用于核对库存变动与异常。',
    chips: ['库存余额', '流水追踪'],
  },
  counts: {
    eyebrow: 'Inventory',
    summary: '把盘点差异转成受控单据并进入审核，减少库存修正歧义。',
    chips: ['盘点修正', '审核闭环'],
  },
  adjusts: {
    eyebrow: 'Inventory',
    summary: '统一承接报损、报溢和手工修正，保持库存台账可解释。',
    chips: ['库存调整', '异常修正'],
  },
  masterdata: {
    eyebrow: 'Master Data',
    summary: '集中维护商品、供应商和客户主数据，并提供批量导入入口。',
    chips: ['批量导入', '主数据治理'],
  },
  settlement: {
    eyebrow: 'Settlement',
    summary: '管理应收应付、凭证上传和往来汇总，支撑往来款处理。',
    chips: ['应收应付', '凭证登记'],
  },
  console: {
    eyebrow: 'Console',
    summary: '集中控制角色权限边界和预警策略，是后台治理的核心入口。',
    chips: ['权限矩阵', '预警策略'],
  },
  team: {
    eyebrow: 'Access',
    summary: '维护成员、角色和账号状态，确保组织权限与实际岗位匹配。',
    chips: ['成员治理', '角色控制'],
  },
  audit: {
    eyebrow: 'Audit',
    summary: '记录创建、审核、作废和收付款等关键动作，方便复核和追溯。',
    chips: ['操作追踪', '审计留痕'],
  },
}

export default defineComponent({
  name: 'CloudPsiVueApp',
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
    const navGroups = computed(() => {
      const pick = (keys) => visibleTabs.value.filter((tab) => keys.includes(tab.key))
      return [
        { title: '工作台', tabs: pick(['dashboard', 'chat', 'inventory']) },
        { title: '单据中心', tabs: pick(['purchase', 'purchaseReturns', 'sales', 'salesReturns', 'counts', 'adjusts']) },
        { title: '管理能力', tabs: pick(['masterdata', 'settlement', 'console', 'team', 'audit']) },
      ].filter((group) => group.tabs.length > 0)
    })
    const activeTabMeta = computed(() => tabs.find((tab) => tab.key === app.activeTab) || tabs[0])
    const activePageMeta = computed(() => tabMetaByKey[app.activeTab] || tabMetaByKey.dashboard)
    const currentPage = computed(() => {
      if (app.activeTab === 'dashboard') return pageComponents.DashboardPage
      if (app.activeTab === 'chat') return pageComponents.ChatPage
      if (app.activeTab === 'purchase') return pageComponents.PurchasePage
      if (app.activeTab === 'purchaseReturns') return pageComponents.PurchaseReturnPage
      if (app.activeTab === 'sales') return pageComponents.SalesPage
      if (app.activeTab === 'salesReturns') return pageComponents.SalesReturnPage
      if (app.activeTab === 'inventory') return pageComponents.InventoryPage
      if (app.activeTab === 'counts') return pageComponents.CountPage
      if (app.activeTab === 'adjusts') return pageComponents.AdjustPage
      if (app.activeTab === 'masterdata') return pageComponents.MasterDataPage
      if (app.activeTab === 'settlement') return pageComponents.SettlementPage
      if (app.activeTab === 'console') return pageComponents.ConsolePage
      if (app.activeTab === 'team') return pageComponents.TeamPage
      if (app.activeTab === 'audit') return pageComponents.AuditPage
      return null
    })

    watch(() => app.pageNotice, (value) => {
      if (!value) return
      ElNotification({
        title: '操作成功',
        message: value,
        type: 'success',
        duration: 2600,
        offset: 24,
      })
      app.clearFeedback('notice')
    })

    watch(() => app.pageError, (value) => {
      if (!value) return
      ElNotification({
        title: '操作失败',
        message: value,
        type: 'error',
        duration: 3400,
        offset: 24,
      })
      app.clearFeedback('error')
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
      navGroups,
      activeTabMeta,
      activePageMeta,
      currentPage,
    }
  },
  template: `
    <div class="app-surface text-slate-100">
      <main v-if="app.shellMode === 'auth'" class="cp-shell">
        <section class="cp-auth-wrap">
          <el-card shadow="never" class="cp-auth-panel">
            <template #header>
              <div class="flex items-center justify-between">
                <div>
                  <div class="cp-brand-kicker">Access</div>
                  <div class="cp-section-title">{{ app.authMode === 'login' ? '登录账号' : '创建账号' }}</div>
                </div>
                <el-tag type="info" effect="dark">CloudPSI</el-tag>
              </div>
            </template>
            <el-form label-position="top" class="space-y-2">
              <el-form-item label="邮箱">
                <el-input v-model="app.email" aria-label="邮箱" placeholder="owner@example.com" />
              </el-form-item>
              <el-form-item label="密码">
                <el-input v-model="app.password" aria-label="密码" type="password" show-password />
              </el-form-item>
              <el-form-item v-if="app.authMode === 'register'" label="昵称">
                <el-input v-model="app.nickname" aria-label="昵称" />
              </el-form-item>
              <div class="flex flex-col gap-3">
                <el-button type="primary" size="large" :loading="app.authBusy" @click="app.handleAuth">
                  {{ app.authMode === 'login' ? '登录' : '注册并进入' }}
                </el-button>
                <el-button plain size="large" @click="app.toggleAuthMode">
                  {{ app.authMode === 'login' ? '没有账号？去注册' : '已有账号？去登录' }}
                </el-button>
                <el-button v-if="app.oidcEnabled" size="large" @click="app.handleOIDCLogin">统一登录</el-button>
                <el-alert v-if="app.authError" :title="app.authError" type="error" :closable="false" show-icon />
              </div>
            </el-form>
          </el-card>

          <section class="cp-hero-panel">
            <div class="cp-brand-kicker">Backoffice</div>
            <h1 class="mt-3 text-4xl font-semibold leading-tight text-slate-50">CloudPSI 管理工作台</h1>
            <p class="mt-4 max-w-3xl text-base leading-7 text-slate-300">
              当前界面已经切到 Vue + Pinia，并继续收敛为 Vue + Element Plus 管理后台。重点覆盖工作台、单据、结算、主数据、控制台和成员治理。
            </p>
            <div class="mt-8 cp-summary-grid">
              <el-card shadow="never">
                <div class="text-sm text-slate-400">实时联动</div>
                <div class="mt-3 text-3xl font-semibold text-slate-50">SSE</div>
                <p class="mt-3 text-sm text-slate-400">右侧详情区、预警区和成员状态支持跨会话刷新。</p>
              </el-card>
              <el-card shadow="never">
                <div class="text-sm text-slate-400">运行栈</div>
                <div class="mt-3 text-3xl font-semibold text-slate-50">Vue 3</div>
                <p class="mt-3 text-sm text-slate-400">前端层已完全切到 Vue + Pinia，当前构建链路运行在 Vite 8。</p>
              </el-card>
              <el-card shadow="never">
                <div class="text-sm text-slate-400">权限控制</div>
                <div class="mt-3 text-3xl font-semibold text-slate-50">RBAC</div>
                <p class="mt-3 text-sm text-slate-400">控制台矩阵、审核流和改价权限已覆盖前后端。</p>
              </el-card>
              <el-card shadow="never">
                <div class="text-sm text-slate-400">交互反馈</div>
                <div class="mt-3 text-3xl font-semibold text-slate-50">Notify</div>
                <p class="mt-3 text-sm text-slate-400">全局成功和失败状态改用 Element Plus Notification。</p>
              </el-card>
            </div>

            <div class="cp-hero-notes mt-8">
              <el-card shadow="never">
                <div class="cp-brand-kicker">当前覆盖</div>
                <div class="mt-3 flex flex-wrap gap-2">
                  <el-tag effect="plain" type="primary">工作台</el-tag>
                  <el-tag effect="plain" type="primary">问答录单</el-tag>
                  <el-tag effect="plain" type="primary">进销退货</el-tag>
                  <el-tag effect="plain" type="primary">库存台账</el-tag>
                  <el-tag effect="plain" type="primary">结算</el-tag>
                  <el-tag effect="plain" type="primary">控制台</el-tag>
                  <el-tag effect="plain" type="primary">成员治理</el-tag>
                  <el-tag effect="plain" type="primary">审计留痕</el-tag>
                </div>
              </el-card>
              <el-card shadow="never">
                <div class="cp-brand-kicker">提审展示</div>
                <div class="mt-3 space-y-3 text-sm text-slate-300">
                  <div class="cp-checkline">
                    <span class="cp-checkdot"></span>
                    <span>登录页和后台 shell 使用同一套品牌方向。</span>
                  </div>
                  <div class="cp-checkline">
                    <span class="cp-checkdot"></span>
                    <span>关键截图覆盖工作台、单据、结算、主数据和治理页。</span>
                  </div>
                  <div class="cp-checkline">
                    <span class="cp-checkdot"></span>
                    <span>实时联动和权限边界都能在管理台里直接展示。</span>
                  </div>
                </div>
              </el-card>
            </div>
          </section>
        </section>
      </main>

      <main v-else class="cp-shell">
        <section class="cp-shell-grid">
          <aside class="cp-sidebar p-5">
            <div class="mb-6">
              <div class="cp-brand-kicker">CloudPSI</div>
              <div class="text-2xl font-semibold text-slate-50">经营管理台</div>
            </div>

            <div class="mb-6 flex flex-wrap gap-2">
              <el-tag effect="dark" type="primary">{{ currentUser?.nickname }}</el-tag>
              <el-tag effect="dark" type="info">{{ roleLabel(currentUser?.role) }}</el-tag>
              <el-tag v-if="app.pageBusy" effect="dark" type="success">同步中</el-tag>
            </div>

            <div class="cp-sidebar-note mb-6">
              <div class="cp-brand-kicker">{{ activePageMeta.eyebrow }}</div>
              <p class="text-sm leading-6 text-slate-400">{{ activePageMeta.summary }}</p>
            </div>

            <div class="space-y-5">
              <section v-for="group in navGroups" :key="group.title">
                <div class="mb-2 text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">{{ group.title }}</div>
                <div class="flex flex-col gap-2">
                  <el-button
                    v-for="tab in group.tabs"
                    :key="tab.key"
                    size="large"
                    :type="app.activeTab === tab.key ? 'primary' : 'default'"
                    :plain="app.activeTab !== tab.key"
                    class="justify-start !ml-0 w-full"
                    @click="app.navigateToTab(tab.key)"
                  >
                    {{ tab.label }}
                  </el-button>
                </div>
              </section>
            </div>

            <div class="cp-sidebar-foot mt-6">
              <div class="cp-brand-kicker">Workspace</div>
              <div class="text-sm text-slate-300">当前视图：{{ activeTabMeta.label }}</div>
              <div class="mt-2 text-xs text-slate-500">适合截图、演示和高频后台操作路径回归。</div>
            </div>
          </aside>

          <section class="cp-shell-main">
            <header class="cp-shell-header">
              <div>
                <div class="cp-brand-kicker">{{ activeTabMeta.label }}</div>
                <div class="text-2xl font-semibold text-slate-50">{{ activeTabMeta.label }}</div>
                <div class="mt-2 text-sm text-slate-400">{{ activePageMeta.summary }}</div>
                <div class="mt-3 flex flex-wrap gap-2">
                  <el-tag v-for="chip in activePageMeta.chips" :key="chip" effect="plain" type="primary">{{ chip }}</el-tag>
                </div>
              </div>
              <div class="flex flex-wrap items-center gap-3">
                <div class="text-sm text-slate-300">{{ currentUser?.nickname }} · {{ roleLabel(currentUser?.role) }}</div>
                <el-button plain @click="app.loadForTab(app.activeTab)">同步当前页</el-button>
                <el-button type="danger" plain @click="app.handleLogout">退出</el-button>
              </div>
            </header>

            <section class="cp-workspace-surface animate-fade-rise">
              <component v-if="currentPage" :is="currentPage" :app="app" />
              <el-empty v-else description="当前页面仍在整理中" />
            </section>
          </section>
        </section>
      </main>
    </div>
  `,
})
