import { PageHeader } from '@/components/layout/page-header'
import { PageSection } from '@/components/layout/page-section'
import { EmptyState } from '@/components/feedback/empty-state'
import { useAuthStore } from '@/lib/stores/auth-store'
import { LayoutDashboardIcon } from 'lucide-react'

export function DashboardPlaceholder() {
  const me = useAuthStore((s) => s.me)
  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title={`嗨，${me?.nickname || me?.email || '朋友'}，欢迎回来`}
        description="经营看板的 KPI、趋势、热销与预警会在 M3 阶段上线，这里先给你占一个位。"
      />
      <PageSection
        title="今日概览"
        description="M0 阶段占位，尚未接入 /dashboard/overview。"
      >
        <EmptyState
          icon={<LayoutDashboardIcon className="size-8" aria-hidden="true" />}
          title="看板还在组装中"
          description="当前里程碑是 M0：脚手架 + 登录 + 空看板。M1 后会填入库存和主数据模块。"
        />
      </PageSection>
    </div>
  )
}

export default DashboardPlaceholder
