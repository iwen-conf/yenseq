import { cn } from '@/lib/utils'
import type { HTMLAttributes, ReactNode } from 'react'

interface PageSectionProps extends Omit<HTMLAttributes<HTMLElement>, 'title'> {
  title?: ReactNode
  description?: ReactNode
  toolbar?: ReactNode
  children: ReactNode
}

export function PageSection({
  title,
  description,
  toolbar,
  children,
  className,
  ...rest
}: PageSectionProps) {
  return (
    <section
      className={cn(
        'rounded-xl border border-border bg-card p-6 shadow-sm',
        className,
      )}
      {...rest}
    >
      {(title || toolbar || description) && (
        <header className="mb-4 flex flex-col gap-2 md:flex-row md:items-start md:justify-between">
          <div className="space-y-0.5">
            {title ? <h2 className="text-base font-semibold">{title}</h2> : null}
            {description ? (
              <p className="text-sm text-muted-foreground">{description}</p>
            ) : null}
          </div>
          {toolbar ? <div className="flex items-center gap-2">{toolbar}</div> : null}
        </header>
      )}
      {children}
    </section>
  )
}
