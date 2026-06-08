import { useMemo } from 'react'
import { CheckCircle2Icon, CircleIcon, ClockIcon, XCircleIcon } from 'lucide-react'
import { format } from 'date-fns'

import { useWorkflowInstanceTasksQuery } from '@/lib/queries/supply-chain'
import { Skeleton } from '@/components/ui/skeleton'
import { ErrorState } from '@/components/feedback/error-state'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Badge } from '@/components/ui/badge'
import { formatStatusLabel } from '@/lib/format'
import type { WorkflowTask } from '@/lib/api/resources/supply-chain'

interface WorkflowTraceTimelineProps {
  bizType: string
  bizId: string
}

export function WorkflowTraceTimeline({ bizType, bizId }: WorkflowTraceTimelineProps) {
  const { data, isLoading, error, refetch } = useWorkflowInstanceTasksQuery(bizType, bizId)

  // Group tasks by node
  const nodes = useMemo(() => {
    if (!data?.items) return []
    const taskGroups = new Map<string, WorkflowTask[]>()
    // Tasks are typically sorted chronologically by backend, but let's ensure stable grouping
    const sorted = [...data.items].sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
    
    sorted.forEach(task => {
      const key = task.node
      if (!taskGroups.has(key)) {
        taskGroups.set(key, [])
      }
      taskGroups.get(key)!.push(task)
    })

    return Array.from(taskGroups.values())
  }, [data])

  if (isLoading) {
    return (
      <div className="space-y-4 p-4">
        <Skeleton className="h-16 w-full" />
        <Skeleton className="h-16 w-full" />
      </div>
    )
  }

  if (error) {
    return <ErrorState error={error} onRetry={refetch} />
  }

  if (!nodes.length) {
    return (
      <div className="text-center text-sm text-muted-foreground py-8">
        暂无审批记录
      </div>
    )
  }

  return (
    <div className="relative border-l-2 border-muted ml-3 space-y-8 pb-4">
      {nodes.map((tasks) => {
        if (!tasks.length) return null
        
        // Find the node name from the first task that has it, or fallback to node id
        const headTask = tasks[0]
        if (!headTask) return null

        const nodeName = tasks.find(t => t.node_name)?.node_name || headTask.node

        return (
          <div key={headTask.node} className="relative pl-6">
            <div className="absolute -left-[9px] top-1.5 w-4 h-4 rounded-full bg-background border-2 border-muted-foreground flex items-center justify-center">
            </div>
            
            <div className="mb-2 font-medium text-sm text-foreground">
              {nodeName}
            </div>

            <div className="space-y-3">
              {tasks.map((task) => {
                const isSuperseded = task.status === 'superseded'
                const isPending = task.status === 'pending'
                const isApproved = task.action === 'approve'
                const isRejected = task.action === 'reject'
                
                const actorName = task.acted_by || task.candidate_user_id || task.assignee_ref || '系统'

                const content = (
                  <div 
                    key={task.id} 
                    className={`p-3 rounded-lg border text-sm transition-colors ${isSuperseded ? 'bg-muted/30 opacity-60' : 'bg-card'} ${isPending ? 'border-primary/50 shadow-sm' : ''}`}
                  >
                    <div className="flex items-center justify-between mb-1.5">
                      <div className="flex items-center gap-2">
                        {isPending && <span className="relative flex h-2 w-2 mr-1">
                          <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
                          <span className="relative inline-flex rounded-full h-2 w-2 bg-primary"></span>
                        </span>}
                        {isApproved && <CheckCircle2Icon className="h-4 w-4 text-green-500" />}
                        {isRejected && <XCircleIcon className="h-4 w-4 text-destructive" />}
                        {isSuperseded && <CircleIcon className="h-4 w-4 text-muted-foreground" />}
                        <span className="font-medium">{actorName}</span>
                      </div>
                      
                      <div className="text-xs text-muted-foreground flex items-center gap-1">
                        {task.acted_at && (
                          <>
                            <ClockIcon className="h-3 w-3" />
                            {format(new Date(task.acted_at), 'yyyy-MM-dd HH:mm')}
                          </>
                        )}
                        {!task.acted_at && isPending && '处理中'}
                      </div>
                    </div>
                    
                    <div className="flex items-center gap-2 mt-2">
                      <Badge variant={isPending ? 'outline' : (isApproved ? 'default' : (isRejected ? 'destructive' : 'secondary'))}>
                        {isPending ? '待处理' : (isApproved ? '已同意' : (isRejected ? '已驳回' : (isSuperseded ? '已失效' : formatStatusLabel(task.status))))}
                      </Badge>
                      {task.comment && (
                        <span className="text-muted-foreground text-xs line-clamp-2">
                          "{task.comment}"
                        </span>
                      )}
                    </div>
                  </div>
                )

                if (isSuperseded) {
                  return (
                    <TooltipProvider key={task.id}>
                      <Tooltip>
                        <TooltipTrigger asChild>
                          {content}
                        </TooltipTrigger>
                        <TooltipContent>
                          <p>已被其他审批人完成</p>
                        </TooltipContent>
                      </Tooltip>
                    </TooltipProvider>
                  )
                }

                return content
              })}
            </div>
          </div>
        )
      })}
    </div>
  )
}
