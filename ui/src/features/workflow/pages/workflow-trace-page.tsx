import { useNavigate, useParams } from '@/lib/router'
import { ArrowLeftIcon } from 'lucide-react'

import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { WorkflowTraceTimeline } from '../components/workflow-trace-timeline'

export function WorkflowTracePage() {
  const { bizType, bizId } = useParams<{ bizType: string; bizId: string }>()
  const navigate = useNavigate()

  return (
    <div className="flex h-full flex-col">
      <PageHeader 
        title={
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate(-1)}>
              <ArrowLeftIcon className="size-4" />
            </Button>
            流程实例跟踪
          </div>
        } 
      />
      <div className="flex-1 overflow-auto p-4 md:p-6">
        <div className="max-w-2xl mx-auto bg-card rounded-xl border shadow-sm p-6">
          <div className="mb-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 className="text-lg font-semibold">审批时间线</h2>
              <p className="text-sm text-muted-foreground mt-1">业务类型: {bizType} / 单据 ID: {bizId}</p>
            </div>
          </div>
          
          {bizType && bizId ? (
            <WorkflowTraceTimeline bizType={bizType} bizId={bizId} />
          ) : (
            <div className="text-sm text-muted-foreground py-8 text-center">
              无效的参数
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
