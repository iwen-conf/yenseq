import { cn } from '@/lib/utils'
import type { HTMLAttributes, ReactNode } from 'react'

interface PageHeaderProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title'> {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
}

export function PageHeader({ title, description, actions, children, className, ...rest }: PageHeaderProps) {
  const renderedActions = actions ?? children

  return (
    <header
      className={cn(
        'flex flex-col gap-4 border-b border-border pb-6 md:flex-row md:items-center md:justify-between',
        className,
      )}
      {...rest}
    >
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        {description ? (
          <p className="text-sm text-muted-foreground">{description}</p>
        ) : null}
      </div>
      {renderedActions ? <div className="flex shrink-0 items-center gap-2">{renderedActions}</div> : null}
    </header>
  )
}
