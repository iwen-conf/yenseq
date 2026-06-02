import { format } from 'date-fns'
import { CheckIcon, PackageIcon, TruckIcon, CheckCircle2Icon } from 'lucide-react'
import { cn } from '@/lib/utils/cn'

export interface ShipmentTimelineProps {
  status: string
  allocatedBy?: string | undefined
  allocatedAt?: string | undefined
  shippedBy?: string | undefined
  shippedAt?: string | undefined
  receivedBy?: string | undefined
  receivedAt?: string | undefined
  carrier?: string | undefined
  trackingNo?: string | undefined
  className?: string | undefined
}

export function ShipmentTimeline({
  status,
  allocatedBy,
  allocatedAt,
  shippedBy,
  shippedAt,
  receivedBy,
  receivedAt,
  carrier,
  trackingNo,
  className,
}: ShipmentTimelineProps) {
  if (!status || status === 'submitted' || status === 'rejected') {
    return (
      <div className={cn("rounded-md border border-dashed p-6 text-center text-sm text-muted-foreground", className)}>
        等待审批通过后进入配货
      </div>
    )
  }

  const getStepState = (step: string) => {
    if (status === 'received') return 'completed'
    if (status === 'shipped') {
      if (step === 'allocating') return 'completed'
      if (step === 'shipped') return 'active'
      return 'pending'
    }
    if (status === 'allocating') {
      if (step === 'allocating') return 'active'
      return 'pending'
    }
    return 'pending'
  }

  const steps = [
    {
      id: 'allocating',
      label: '配货中',
      icon: PackageIcon,
      state: getStepState('allocating'),
      actor: allocatedBy,
      time: allocatedAt,
    },
    {
      id: 'shipped',
      label: '已发货',
      icon: TruckIcon,
      state: getStepState('shipped'),
      actor: shippedBy,
      time: shippedAt,
      extra: carrier || trackingNo ? `${carrier || ''} ${trackingNo || ''}` : undefined,
    },
    {
      id: 'received',
      label: '已收货',
      icon: CheckCircle2Icon,
      state: getStepState('received'),
      actor: receivedBy,
      time: receivedAt,
    },
  ]

  return (
    <div className={cn("rounded-md border p-6 bg-card", className)}>
      <h3 className="text-sm font-medium mb-6">物流流转</h3>
      <div className="flex gap-4">
        {steps.map((step, idx) => {
          const Icon = step.icon
          const isActive = step.state === 'active'
          const isCompleted = step.state === 'completed'
          const isPending = step.state === 'pending'
          
          return (
            <div key={step.id} className="relative flex-1 flex flex-col gap-2">
              {/* Connector line */}
              {idx !== steps.length - 1 && (
                <div 
                  className={cn(
                    "absolute top-4 left-[50%] right-[-50%] h-[2px] z-0",
                    isCompleted ? "bg-primary" : "bg-muted"
                  )} 
                />
              )}
              
              <div className="relative z-10 flex flex-col items-center text-center gap-2">
                <div 
                  className={cn(
                    "flex size-8 items-center justify-center rounded-full border-2 bg-background",
                    isActive ? "border-primary text-primary" : 
                    isCompleted ? "border-primary bg-primary text-primary-foreground" : 
                    "border-muted text-muted-foreground"
                  )}
                >
                  {isCompleted ? <CheckIcon className="size-4" /> : <Icon className="size-4" />}
                </div>
                
                <div className="flex flex-col items-center">
                  <span className={cn(
                    "text-sm font-medium",
                    isActive ? "text-primary" : 
                    isPending ? "text-muted-foreground" : ""
                  )}>
                    {step.label}
                  </span>
                  {step.time && (
                    <span className="text-xs text-muted-foreground mt-1">
                      {format(new Date(step.time), 'yyyy-MM-dd HH:mm')}
                    </span>
                  )}
                  {step.actor && (
                    <span className="text-xs text-muted-foreground">
                      操作人: {step.actor}
                    </span>
                  )}
                  {step.extra && (
                    <span className="text-xs text-muted-foreground mt-1 px-2 py-0.5 bg-muted rounded-md max-w-[120px] truncate" title={step.extra}>
                      {step.extra}
                    </span>
                  )}
                </div>
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
