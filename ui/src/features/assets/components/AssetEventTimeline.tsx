/* eslint-disable @typescript-eslint/no-explicit-any */
import { format } from 'date-fns'
import type { AssetEvent } from '@/lib/api/resources/assets'
import { AssetStatusBadge } from './AssetStatusBadge'

export interface AssetEventTimelineProps {
  events: AssetEvent[]
}

const eventTypeLabels: Record<string, string> = {
  assigned: '领用出库',
  repair_started: '开始维修',
  repair_completed: '维修完成',
  scrapped: '资产报废',
}

export function AssetEventTimeline({ events }: AssetEventTimelineProps) {
  if (!events || events.length === 0) {
    return <div className="text-sm text-muted-foreground py-4 text-center">暂无动态记录</div>
  }

  return (
    <div className="space-y-4">
      {events.map((evt, idx) => (
        <div key={evt.id || idx} className="flex gap-4">
          <div className="flex flex-col items-center">
            <div className="h-2 w-2 mt-2 rounded-full bg-primary" />
            {idx !== events.length - 1 && <div className="flex-1 w-px bg-border my-1" />}
          </div>
          <div className="flex-1 pb-4">
            <div className="flex items-center justify-between">
              <p className="text-sm font-medium">
                {eventTypeLabels[evt.event_type] || evt.event_type}
              </p>
              <span className="text-xs text-muted-foreground">
                {evt.occurred_at ? format(new Date(evt.occurred_at), 'yyyy-MM-dd HH:mm') : ''}
              </span>
            </div>
            <div className="mt-1 text-sm text-muted-foreground">
              操作人: {evt.actor?.name || evt.actor?.user_id || '系统'}
            </div>
            {evt.to_status && (
              <div className="mt-2 flex items-center gap-2 text-sm">
                状态流转:
                {evt.from_status && (
                  <>
                    <AssetStatusBadge status={evt.from_status} />
                    <span>→</span>
                  </>
                )}
                <AssetStatusBadge status={evt.to_status} />
              </div>
            )}
          </div>
        </div>
      ))}
    </div>
  )
}
