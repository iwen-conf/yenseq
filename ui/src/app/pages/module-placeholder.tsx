import { HammerIcon } from 'lucide-react'
import { PageHeader } from '@/components/layout/page-header'
import { EmptyState } from '@/components/feedback/empty-state'

interface ModulePlaceholderProps {
  title: string
  description?: string
  milestone?: string
}

export function ModulePlaceholder({ title, description, milestone }: ModulePlaceholderProps) {
  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader title={title} description={description} />
      <EmptyState
        icon={<HammerIcon className="size-8" aria-hidden="true" />}
        title={milestone ? `将在 ${milestone} 阶段上线` : '即将上线'}
        description="M0 只搭骨架，模块页面会随着后续里程碑逐个接入。"
      />
    </div>
  )
}

export default ModulePlaceholder
