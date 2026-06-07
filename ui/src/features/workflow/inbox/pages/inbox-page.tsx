import { useState } from 'react'
import { CheckIcon, InboxIcon, Loader2Icon, XIcon } from 'lucide-react'

import { PageHeader } from '@/components/layout/page-header'
import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import { useMyTasksQuery, useApproveTask, useRejectTask } from '@/lib/queries/supply-chain'
import type { WorkflowTask } from '@/lib/api/resources/supply-chain'
import { getErrorMessage } from '@/lib/api/envelope'
import { useSearchParams } from '@/lib/router'
import { toast } from 'sonner'

export function InboxPage() {
  const [searchParams] = useSearchParams()
  const taskScope = searchParams.get('scope') === 'hq' ? 'hq' : undefined
  const isHqScope = taskScope === 'hq'
  const { data, isLoading, error, refetch } = useMyTasksQuery(taskScope)
  const approveMutation = useApproveTask()
  const rejectMutation = useRejectTask()

  const [rejectTask, setRejectTask] = useState<WorkflowTask | null>(null)
  const [rejectComment, setRejectComment] = useState('')

  const handleApprove = (task: WorkflowTask) => {
    approveMutation.mutate({ id: task.id }, {
      onSuccess: () => {
        toast.success('审批已通过')
      },
      onError: (err) => {
        toast.error(getErrorMessage(err, '审批失败'))
      }
    })
  }

  const handleRejectConfirm = () => {
    if (!rejectTask || rejectComment.trim().length < 5) return
    rejectMutation.mutate({ id: rejectTask.id, comment: rejectComment.trim() }, {
      onSuccess: () => {
        toast.success('单据已驳回')
        setRejectTask(null)
        setRejectComment('')
      },
      onError: (err) => {
        toast.error(getErrorMessage(err, '驳回失败'))
      }
    })
  }

  return (
    <div className="flex h-full flex-col">
      <PageHeader
        title={isHqScope ? '审批与发货' : '我的待办'}
        description={isHqScope ? '总部审批与供应链执行任务' : '需要您审批的工作流任务'}
      />
      <div className="flex-1 overflow-auto p-4 md:p-6">
        {isLoading ? (
          <div className="flex h-40 items-center justify-center">
            <Loader2Icon className="size-6 animate-spin text-muted-foreground" />
          </div>
        ) : error ? (
          <ErrorState error={error} onRetry={() => { void refetch() }} />
        ) : !data?.items?.length ? (
          <EmptyState
            icon={<InboxIcon />}
            title="暂无待办"
            description={isHqScope ? '总部暂无待处理的审批或发货任务' : '您目前没有需要审批的任务'}
          />
        ) : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {data.items.map((_rawTask) => {
              // Map PascalCase from backend without JSON tags to our WorkflowTask interface
              const rawTask = _rawTask as unknown as Record<string, unknown>
              const task = {
                id: rawTask.ID || rawTask.id,
                instance_id: rawTask.InstanceID || rawTask.instance_id,
                node: rawTask.Node || rawTask.node,
                status: rawTask.Status || rawTask.status,
                assignee_type: rawTask.AssigneeType || rawTask.assignee_type,
                assignee_ref: rawTask.AssigneeRef || rawTask.assignee_ref,
                action: rawTask.Action || rawTask.action || '',
                comment: rawTask.Comment || rawTask.comment || '',
                acted_by: rawTask.ActedBy || rawTask.acted_by || '',
                created_at: rawTask.CreatedAt || rawTask.created_at || '',
              } as WorkflowTask
              const isOrJoin = rawTask.CandidateUserID !== undefined && rawTask.CandidateUserID !== null && rawTask.CandidateUserID !== ''

              return (
              <div key={task.id} className="flex flex-col gap-4 rounded-xl border border-border bg-card p-5 shadow-sm transition-shadow hover:shadow-md">
                <div className="flex items-start justify-between">
                  <div>
                    <h3 className="font-medium">节点: {task.node}</h3>
                    <p className="text-sm text-muted-foreground font-mono mt-1 text-ellipsis overflow-hidden">
                      任务 ID: {task.id?.slice(0, 12) ?? 'unknown'}...
                    </p>
                  </div>
                  {isOrJoin && (
                    <Badge variant="secondary" className="text-[10px] uppercase">
                      或签
                    </Badge>
                  )}
                </div>
                
                <div className="flex items-center gap-2 mt-auto pt-2">
                  <Button
                    variant="outline"
                    className="flex-1 text-danger-600 hover:text-danger-700 hover:bg-danger-50"
                    onClick={() => {
                      setRejectTask(task)
                      setRejectComment('')
                    }}
                    disabled={approveMutation.isPending || rejectMutation.isPending}
                  >
                    <XIcon className="mr-2 size-4" />
                    驳回
                  </Button>
                  <Button
                    className="flex-1"
                    onClick={() => handleApprove(task)}
                    disabled={approveMutation.isPending || rejectMutation.isPending}
                  >
                    <CheckIcon className="mr-2 size-4" />
                    同意
                  </Button>
                </div>
              </div>
              )
            })}
          </div>
        )}
      </div>

      <Dialog open={!!rejectTask} onOpenChange={(open) => !open && setRejectTask(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>驳回任务</DialogTitle>
            <DialogDescription>
              请输入驳回理由，流程将被打回至提单人。
            </DialogDescription>
          </DialogHeader>
          <div className="py-4">
            <Textarea
              placeholder="至少输入 5 个字符..."
              value={rejectComment}
              onChange={(e) => setRejectComment(e.target.value)}
              rows={4}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRejectTask(null)}>取消</Button>
            <Button 
              variant="destructive" 
              onClick={handleRejectConfirm}
              disabled={rejectMutation.isPending || rejectComment.trim().length < 5}
            >
              {rejectMutation.isPending ? <Loader2Icon className="mr-2 size-4 animate-spin" /> : null}
              确认驳回
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
